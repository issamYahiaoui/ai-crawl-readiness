package httpfetch

import (
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

// GuardProxy is a forward HTTP proxy that applies the address guard to every
// connection it opens. The browser renderer sends all of Chrome's traffic through
// it, so a page cannot make the browser reach a private or internal address.
// It does not use an upstream proxy.
type GuardProxy struct {
	dialer    *net.Dialer
	transport *http.Transport

	mu      sync.Mutex
	refused map[string]error // host name to the guard's error
}

// hopHeaders are connection-scoped and must not be forwarded (RFC 9110, 7.6.1).
var hopHeaders = []string{"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate",
	"Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade"}

// NewGuardProxy builds the proxy; timeout bounds each dial and response header wait.
func NewGuardProxy(timeout time.Duration) *GuardProxy {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	d := &net.Dialer{Timeout: timeout, Control: guardControl}
	return &GuardProxy{
		dialer: d,
		transport: &http.Transport{
			DialContext:           d.DialContext,
			ResponseHeaderTimeout: timeout,
			TLSHandshakeTimeout:   timeout,
		},
	}
}

// Refused returns the guard's error if a connection to host was refused.
func (p *GuardProxy) Refused(host string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.refused[host]
}

func (p *GuardProxy) record(hostport string, err error) {
	if !errors.Is(err, ErrBlockedAddress) {
		return
	}
	host, _, splitErr := net.SplitHostPort(hostport)
	if splitErr != nil {
		host = hostport
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.refused == nil {
		p.refused = map[string]error{}
	}
	p.refused[host] = err
}

// ServeHTTP tunnels CONNECT requests and forwards absolute-form requests.
func (p *GuardProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.tunnel(w, r)
		return
	}
	if !r.URL.IsAbs() || (r.URL.Scheme != "http" && r.URL.Scheme != "https") {
		http.Error(w, "absolute http URL required", http.StatusBadRequest)
		return
	}
	out := r.Clone(r.Context())
	out.RequestURI = ""
	for _, h := range hopHeaders {
		out.Header.Del(h)
	}
	resp, err := p.transport.RoundTrip(out)
	if err != nil {
		p.record(r.URL.Host, err)
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	defer func() { _ = resp.Body.Close() }()
	for _, h := range hopHeaders {
		resp.Header.Del(h)
	}
	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (p *GuardProxy) tunnel(w http.ResponseWriter, r *http.Request) {
	upstream, err := p.dialer.DialContext(r.Context(), "tcp", r.Host)
	if err != nil {
		p.record(r.Host, err)
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		_ = upstream.Close()
		http.Error(w, "tunnelling not supported", http.StatusInternalServerError)
		return
	}
	client, buf, err := hj.Hijack()
	if err != nil {
		_ = upstream.Close()
		return
	}
	if _, err := client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		_ = client.Close()
		_ = upstream.Close()
		return
	}
	done := make(chan struct{}, 2)
	pipe := func(dst io.Writer, src io.Reader) {
		_, _ = io.Copy(dst, src)
		done <- struct{}{}
	}
	go pipe(upstream, buf)
	go pipe(client, upstream)
	<-done
	_ = client.Close()
	_ = upstream.Close()
	<-done
}

func statusFor(err error) int {
	if errors.Is(err, ErrBlockedAddress) {
		return http.StatusForbidden
	}
	return http.StatusBadGateway
}
