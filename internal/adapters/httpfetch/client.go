// Package httpfetch is the HTTP adapter for the application's Fetcher port. It
// refuses private and internal addresses unless told otherwise.
package httpfetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// Options configures the client. Zero values take the defaults below.
type Options struct {
	UserAgent    string
	Timeout      time.Duration // per request
	MaxBodyBytes int64         // longer bodies are truncated
	MaxRedirects int
	AllowPrivate bool // for local testing only
	// Proxy picks a proxy per request; nil means http.ProxyFromEnvironment.
	Proxy func(*http.Request) (*url.URL, error)
}

// Defaults applied when an Options field is zero.
const (
	DefaultTimeout      = 15 * time.Second
	DefaultMaxBodyBytes = 10 << 20
	DefaultMaxRedirects = 5
)

// Client fetches URLs over HTTP.
type Client struct {
	http      *http.Client
	userAgent string
	maxBody   int64
}

// ErrTooManyRedirects is returned when a redirect chain exceeds MaxRedirects.
var ErrTooManyRedirects = errors.New("too many redirects")

// New builds a client with the address guard installed unless AllowPrivate is set.
func New(opts Options) *Client {
	opts = withDefaults(opts)
	transport := &http.Transport{
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   opts.Timeout,
		ResponseHeaderTimeout: opts.Timeout,
		MaxIdleConnsPerHost:   4,
	}
	if opts.AllowPrivate {
		transport.Proxy = opts.Proxy
		transport.DialContext = (&net.Dialer{Timeout: opts.Timeout}).DialContext
	} else {
		g := &guardedDialer{
			plain:   &net.Dialer{Timeout: opts.Timeout},
			guarded: &net.Dialer{Timeout: opts.Timeout, Control: guardControl},
			proxy:   opts.Proxy,
		}
		transport.Proxy = g.pickProxy
		transport.DialContext = g.DialContext
	}
	return &Client{
		http: &http.Client{
			Transport: transport,
			Timeout:   opts.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) > opts.MaxRedirects {
					return ErrTooManyRedirects
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return fmt.Errorf("redirect to unsupported scheme %q", req.URL.Scheme)
				}
				return nil
			},
		},
		userAgent: opts.UserAgent,
		maxBody:   opts.MaxBodyBytes,
	}
}

func withDefaults(o Options) Options {
	if o.Timeout == 0 {
		o.Timeout = DefaultTimeout
	}
	if o.MaxBodyBytes == 0 {
		o.MaxBodyBytes = DefaultMaxBodyBytes
	}
	if o.MaxRedirects == 0 {
		o.MaxRedirects = DefaultMaxRedirects
	}
	if o.Proxy == nil {
		o.Proxy = http.ProxyFromEnvironment
	}
	return o
}

// Fetch performs a GET and returns the response, whatever its status.
func (c *Client) Fetch(ctx context.Context, rawURL string) (domain.Fetched, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return domain.Fetched{}, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,text/plain;q=0.8,*/*;q=0.5")
	resp, err := c.http.Do(req)
	if err != nil {
		return domain.Fetched{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBody))
	if err != nil {
		return domain.Fetched{}, fmt.Errorf("reading body: %w", err)
	}
	return domain.Fetched{
		URL:         resp.Request.URL.String(),
		Status:      resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		Header: map[string]string{
			"x-robots-tag":  strings.Join(resp.Header.Values("X-Robots-Tag"), ", "),
			"last-modified": resp.Header.Get("Last-Modified"),
			"link":          strings.Join(resp.Header.Values("Link"), ", "),
		},
		Body: body,
	}, nil
}

// guardedDialer checks every connection's address, except connections to a
// configured proxy; for those the target host is checked by name before the
// proxy is used.
type guardedDialer struct {
	plain, guarded *net.Dialer
	proxy          func(*http.Request) (*url.URL, error)
	proxies        sync.Map // "host:port" of proxies in use
}

func (g *guardedDialer) pickProxy(req *http.Request) (*url.URL, error) {
	p, err := g.proxy(req)
	if err != nil || p == nil {
		return p, err
	}
	if err := checkHost(req.Context(), net.DefaultResolver, req.URL.Hostname()); err != nil {
		return nil, err
	}
	g.proxies.Store(hostPort(p), true)
	return p, nil
}

func (g *guardedDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	if _, ok := g.proxies.Load(addr); ok {
		return g.plain.DialContext(ctx, network, addr)
	}
	return g.guarded.DialContext(ctx, network, addr)
}

func hostPort(u *url.URL) string {
	if u.Port() != "" {
		return u.Host
	}
	port := "80"
	if u.Scheme == "https" {
		port = "443"
	}
	return net.JoinHostPort(u.Hostname(), port)
}
