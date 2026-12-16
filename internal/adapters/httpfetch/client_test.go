package httpfetch

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func noProxy(*http.Request) (*url.URL, error) { return nil, nil }

func TestRefusesLoopbackByDefault(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	_, err := New(Options{Proxy: noProxy}).Fetch(context.Background(), srv.URL)
	if !errors.Is(err, ErrBlockedAddress) {
		t.Fatalf("want ErrBlockedAddress, got %v", err)
	}
	if hits.Load() != 0 {
		t.Error("the server must not be contacted")
	}
}

func TestRefusesPrivateTargetBehindProxy(t *testing.T) {
	var hits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer proxy.Close()
	proxyURL, _ := url.Parse(proxy.URL)
	c := New(Options{Proxy: http.ProxyURL(proxyURL)})
	_, err := c.Fetch(context.Background(), "http://10.0.0.1/")
	if !errors.Is(err, ErrBlockedAddress) {
		t.Fatalf("want ErrBlockedAddress, got %v", err)
	}
	if hits.Load() != 0 {
		t.Error("the proxy must not be asked for a private target")
	}
}

func TestProxyIsUsedForPublicTarget(t *testing.T) {
	var gotURL string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		_, _ = w.Write([]byte("via proxy"))
	}))
	defer proxy.Close()
	proxyURL, _ := url.Parse(proxy.URL)
	// The proxy itself is on loopback; only the target is checked.
	res, err := New(Options{Proxy: http.ProxyURL(proxyURL)}).Fetch(context.Background(), "http://1.1.1.1/x")
	if err != nil {
		t.Fatal(err)
	}
	if gotURL != "http://1.1.1.1/x" || string(res.Body) != "via proxy" {
		t.Errorf("proxy saw %q, body %q", gotURL, res.Body)
	}
}

func TestFetchWithAllowPrivate(t *testing.T) {
	var ua string
	mux := http.NewServeMux()
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/page", http.StatusFound) })
	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		ua = r.UserAgent()
		w.Header().Set("Content-Type", "text/html")
		w.Header().Add("X-Robots-Tag", "noai")
		w.Header().Add("X-Robots-Tag", "nosnippet")
		w.Header().Add("Link", `</a>; rel="canonical"`)
		w.Header().Add("Link", `</fr>; rel="alternate"; hreflang="fr"`)
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte(strings.Repeat("x", 100)))
	})
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/loop", http.StatusFound) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := New(Options{AllowPrivate: true, Proxy: noProxy, UserAgent: "test-agent", MaxBodyBytes: 10})
	res, err := c.Fetch(context.Background(), srv.URL+"/start")
	if err != nil {
		t.Fatal(err)
	}
	if res.URL != srv.URL+"/page" || res.Status != http.StatusTeapot || len(res.Body) != 10 {
		t.Errorf("got URL %s, status %d, %d bytes", res.URL, res.Status, len(res.Body))
	}
	if res.Header["x-robots-tag"] != "noai, nosnippet" || ua != "test-agent" {
		t.Errorf("header %q, user agent %q", res.Header["x-robots-tag"], ua)
	}
	if res.Header["link"] != `</a>; rel="canonical", </fr>; rel="alternate"; hreflang="fr"` {
		t.Errorf("link header %q", res.Header["link"])
	}
	if _, err := c.Fetch(context.Background(), srv.URL+"/loop"); !errors.Is(err, ErrTooManyRedirects) {
		t.Errorf("redirect loop: %v", err)
	}
}

func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) }))
	defer srv.Close()
	_, err := New(Options{AllowPrivate: true, Proxy: noProxy, Timeout: 20 * time.Millisecond}).Fetch(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("want a timeout error")
	}
}

func TestRedirectToOtherScheme(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "ftp://example.com/", http.StatusFound)
	}))
	defer srv.Close()
	_, err := New(Options{AllowPrivate: true, Proxy: noProxy}).Fetch(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "unsupported scheme") {
		t.Errorf("got %v", err)
	}
}
