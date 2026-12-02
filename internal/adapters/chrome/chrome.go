// Package chrome is the browser adapter for the application's Renderer port. It
// starts a local headless Chrome, drives it over the DevTools protocol with a
// small built-in WebSocket client, and returns the DOM after scripts have run.
// Unless private addresses are allowed, all of Chrome's traffic goes through a
// loopback proxy that applies the same address guard as the HTTP fetcher.
package chrome

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/httpfetch"
)

// Options configures the renderer. Zero values take the defaults below.
type Options struct {
	Path         string        // Chrome or Chromium executable; required
	Timeout      time.Duration // whole render, from launch to serialised DOM
	IdleWait     time.Duration // after the load event, how long to wait for the network to go idle
	AllowPrivate bool          // skip the guard proxy; for local testing only
}

// Defaults applied when an Options field is zero.
const (
	DefaultTimeout  = 30 * time.Second
	DefaultIdleWait = 5 * time.Second
)

// Renderer renders pages in headless Chrome.
type Renderer struct {
	opts Options
}

// New builds a renderer.
func New(opts Options) *Renderer {
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultTimeout
	}
	if opts.IdleWait <= 0 {
		opts.IdleWait = DefaultIdleWait
	}
	return &Renderer{opts: opts}
}

// Render loads rawURL in a fresh browser profile and returns document.documentElement.outerHTML.
func (r *Renderer) Render(ctx context.Context, rawURL string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, r.opts.Timeout)
	defer cancel()
	profile, err := os.MkdirTemp("", "crawl-ready-chrome-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(profile) }()

	args := launchArgs(profile)
	var guard *httpfetch.GuardProxy
	if !r.opts.AllowPrivate {
		guard = httpfetch.NewGuardProxy(r.opts.Timeout)
		proxyAddr, stop, err := serveProxy(guard, r.opts.Timeout)
		if err != nil {
			return nil, err
		}
		defer stop()
		// "<-loopback>" removes Chrome's implicit bypass, so loopback goes through the guard too.
		args = append(args, "--proxy-server=http://"+proxyAddr, "--proxy-bypass-list=<-loopback>")
	}
	b, err := launch(ctx, r.opts.Path, profile, args)
	if err != nil {
		return nil, err
	}
	defer b.shutdown()
	final, dom, err := b.render(ctx, rawURL, r.opts.IdleWait)
	if err != nil {
		return nil, err
	}
	// The proxy answers a refused request with an error page, which Chrome would
	// render as if it were the site, so check the requested and the final host.
	if guard != nil {
		for _, u := range []string{rawURL, final} {
			if parsed, perr := url.Parse(u); perr == nil {
				if refused := guard.Refused(parsed.Hostname()); refused != nil {
					return nil, refused
				}
			}
		}
	}
	return dom, nil
}

func launchArgs(profile string) []string {
	args := []string{
		"--headless", "--remote-debugging-port=0", "--user-data-dir=" + profile,
		"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync",
		"--disable-background-networking", "--disable-component-update", "--disable-default-apps",
		"--disable-gpu", "--mute-audio", "--hide-scrollbars",
		"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
	}
	// Chrome refuses to start its sandbox as root, as in most containers.
	if os.Geteuid() == 0 {
		args = append(args, "--no-sandbox")
	}
	return append(args, "about:blank")
}

func serveProxy(proxy http.Handler, timeout time.Duration) (addr string, stop func(), err error) {
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: proxy, ReadHeaderTimeout: timeout}
	go func() { _ = srv.Serve(ln) }()
	return ln.Addr().String(), func() { _ = srv.Close() }, nil
}

type browser struct {
	cmd    *exec.Cmd
	exited chan struct{}
	stderr *tailBuffer
	cdp    *cdpConn
	events chan cdpMessage
}

func launch(ctx context.Context, path, profile string, args []string) (*browser, error) {
	cmd := exec.Command(path, args...) //nolint:gosec,noctx // the user chooses the browser; shutdown handles its lifetime
	b := &browser{cmd: cmd, exited: make(chan struct{}), stderr: &tailBuffer{max: 4 << 10}, events: make(chan cdpMessage, 64)}
	cmd.Stderr = b.stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting Chrome: %w", err)
	}
	go func() { _ = cmd.Wait(); close(b.exited) }()
	wsURL, err := b.waitForDevTools(ctx, profile)
	if err == nil {
		var ws *wsConn
		if ws, err = dialWS(ctx, wsURL); err == nil {
			b.cdp = newCDP(ws, b.forward)
			return b, nil
		}
	}
	b.shutdown()
	return nil, err
}

// waitForDevTools polls the DevToolsActivePort file Chrome writes into its profile:
// the port on the first line, the browser target's path on the second.
func (b *browser) waitForDevTools(ctx context.Context, profile string) (string, error) {
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		if raw, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort")); err == nil { //nolint:gosec // our own temporary profile
			lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
			if len(lines) == 2 {
				return "ws://127.0.0.1:" + strings.TrimSpace(lines[0]) + strings.TrimSpace(lines[1]), nil
			}
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("waiting for Chrome to start: %w", ctx.Err())
		case <-b.exited:
			return "", fmt.Errorf("chrome exited before DevTools was ready: %s", b.stderr.lastLine())
		case <-tick.C:
		}
	}
}

// forward passes page lifecycle events to render; it runs on the reader goroutine.
func (b *browser) forward(msg cdpMessage) {
	if msg.Method != "Page.lifecycleEvent" {
		return
	}
	select {
	case b.events <- msg:
	default: // render only needs the latest few
	}
}

// render navigates and returns the document's final URL and serialised DOM.
func (b *browser) render(ctx context.Context, rawURL string, idleWait time.Duration) (finalURL string, dom []byte, err error) {
	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := b.cdp.call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		return "", nil, err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := b.cdp.call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		return "", nil, err
	}
	sid := attached.SessionID
	if err := b.cdp.call(ctx, sid, "Page.enable", nil, nil); err != nil {
		return "", nil, err
	}
	if err := b.cdp.call(ctx, sid, "Page.setLifecycleEventsEnabled", map[string]any{"enabled": true}, nil); err != nil {
		return "", nil, err
	}
	var nav struct {
		LoaderID  string `json:"loaderId"`
		ErrorText string `json:"errorText"`
	}
	if err := b.cdp.call(ctx, sid, "Page.navigate", map[string]any{"url": rawURL}, &nav); err != nil {
		return "", nil, err
	}
	if nav.ErrorText != "" {
		return "", nil, fmt.Errorf("chrome could not load the page: %s", nav.ErrorText)
	}
	if err := b.waitSettled(ctx, sid, nav.LoaderID, idleWait); err != nil {
		return "", nil, err
	}
	var eval struct {
		Result struct {
			Value []string `json:"value"`
		} `json:"result"`
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	}
	err = b.cdp.call(ctx, sid, "Runtime.evaluate", map[string]any{
		"expression": "[location.href, document.documentElement.outerHTML]", "returnByValue": true,
	}, &eval)
	if err != nil {
		return "", nil, err
	}
	if len(eval.ExceptionDetails) > 0 || len(eval.Result.Value) != 2 {
		return "", nil, errors.New("chrome could not serialise the DOM")
	}
	return eval.Result.Value[0], []byte(eval.Result.Value[1]), nil
}

// waitSettled waits for the navigation's networkIdle lifecycle event. Pages that
// keep a connection open never go idle, so after the load event it waits at most
// idleWait more.
func (b *browser) waitSettled(ctx context.Context, sid, loaderID string, idleWait time.Duration) error {
	var afterLoad <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for the page to load: %w", ctx.Err())
		case <-b.exited:
			return fmt.Errorf("chrome exited while loading the page: %s", b.stderr.lastLine())
		case <-afterLoad:
			return nil
		case msg := <-b.events:
			if msg.SessionID != sid {
				continue
			}
			var ev struct {
				LoaderID string `json:"loaderId"`
				Name     string `json:"name"`
			}
			if json.Unmarshal(msg.Params, &ev) != nil || ev.LoaderID != loaderID {
				continue
			}
			switch ev.Name {
			case "networkIdle":
				return nil
			case "load":
				if afterLoad == nil {
					afterLoad = time.After(idleWait)
				}
			}
		}
	}
}

// shutdown closes the browser gracefully, then kills it if it lingers.
func (b *browser) shutdown() {
	if b.cdp != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = b.cdp.call(ctx, "", "Browser.close", nil, nil)
		cancel()
	}
	select {
	case <-b.exited:
	case <-time.After(3 * time.Second):
		_ = b.cmd.Process.Kill()
		<-b.exited
	}
	if b.cdp != nil {
		b.cdp.close()
	}
}

// tailBuffer keeps the last max bytes written, for error messages.
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuffer) lastLine() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := bytes.Split(bytes.TrimSpace(t.buf), []byte("\n"))
	if len(lines) == 0 || len(lines[len(lines)-1]) == 0 {
		return "no output"
	}
	return string(lines[len(lines)-1])
}
