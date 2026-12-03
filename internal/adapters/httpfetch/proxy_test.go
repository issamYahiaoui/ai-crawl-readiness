package httpfetch

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// proxyClient sends requests through the proxy at proxyURL, never through the environment's.
func proxyClient(proxyURL string) *http.Client {
	u, _ := url.Parse(proxyURL)
	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u)}, Timeout: 5 * time.Second}
}

func TestGuardProxyRefusesPrivateTargets(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "secret") }))
	defer target.Close()
	proxy := httptest.NewServer(NewGuardProxy(time.Second))
	defer proxy.Close()

	resp, err := proxyClient(proxy.URL).Get(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || strings.Contains(string(body), "secret") {
		t.Errorf("plain request: %d %q", resp.StatusCode, body)
	}

	conn, err := net.Dial("tcp", proxy.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	host := target.Listener.Addr().String()
	_, _ = io.WriteString(conn, "CONNECT "+host+" HTTP/1.1\r\nHost: "+host+"\r\n\r\n")
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("CONNECT: %d", res.StatusCode)
	}
}

func TestGuardProxyRejectsOriginFormRequests(t *testing.T) {
	proxy := httptest.NewServer(NewGuardProxy(time.Second))
	defer proxy.Close()
	resp, err := http.Get(proxy.URL + "/page")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status %d", resp.StatusCode)
	}
}

// TestGuardProxyForwards swaps in an unguarded dialer to exercise forwarding and
// tunnelling against loopback.
func TestGuardProxyForwards(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Connection") != "" {
			t.Error("hop-by-hop header forwarded")
		}
		w.Header().Set("X-Seen", r.URL.Path)
		_, _ = io.WriteString(w, "hello")
	}))
	defer target.Close()
	p := NewGuardProxy(time.Second)
	p.dialer = &net.Dialer{Timeout: time.Second}
	p.transport.DialContext = p.dialer.DialContext
	proxy := httptest.NewServer(p)
	defer proxy.Close()

	resp, err := proxyClient(proxy.URL).Get(target.URL + "/x")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "hello" || resp.Header.Get("X-Seen") != "/x" {
		t.Errorf("forward: %d %q %v", resp.StatusCode, body, resp.Header)
	}

	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "tunnelled") }))
	defer tls.Close()
	client := tls.Client()
	u, _ := url.Parse(proxy.URL)
	client.Transport.(*http.Transport).Proxy = http.ProxyURL(u)
	resp, err = client.Get(tls.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "tunnelled" {
		t.Errorf("CONNECT tunnel: %q", body)
	}
}
