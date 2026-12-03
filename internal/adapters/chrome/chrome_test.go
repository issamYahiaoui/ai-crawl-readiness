package chrome

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/httpfetch"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/testsite"
)

// browserPath returns a local Chrome or skips: CI runners ship one, so the
// integration test runs there.
func browserPath(t *testing.T) string {
	t.Helper()
	p, err := Find("")
	if err != nil {
		t.Skip("no Chrome on this machine")
	}
	return p
}

func TestRenderRunsScripts(t *testing.T) {
	path := browserPath(t)
	srv := httptest.NewServer(testsite.Handler(testsite.Dir("spa-shell"), 0))
	defer srv.Close()
	dom, err := New(Options{Path: path, AllowPrivate: true, Timeout: 20 * time.Second}).Render(context.Background(), srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dom), "<h2>What ratio should I use?</h2>") {
		t.Errorf("rendered DOM lacks the script-built content:\n%.500s", dom)
	}
}

func TestRenderGoesThroughTheAddressGuard(t *testing.T) {
	path := browserPath(t)
	srv := httptest.NewServer(testsite.Handler(testsite.Dir("good"), 0))
	defer srv.Close()
	_, err := New(Options{Path: path, Timeout: 20 * time.Second}).Render(context.Background(), srv.URL+"/")
	if !errors.Is(err, httpfetch.ErrBlockedAddress) {
		t.Errorf("err = %v, want the address guard's refusal", err)
	}
}

func TestRenderReportsAMissingBrowser(t *testing.T) {
	_, err := New(Options{Path: filepath.Join(t.TempDir(), "no-chrome")}).Render(context.Background(), "http://example.com/")
	if err == nil || !strings.Contains(err.Error(), "starting Chrome") {
		t.Errorf("err = %v", err)
	}
}

func TestFind(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the fake browser")
	}
	fake := filepath.Join(t.TempDir(), "my-chrome")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := Find(fake); err != nil || got != fake {
		t.Errorf("explicit: %q, %v", got, err)
	}
	t.Setenv("CHROME_PATH", fake)
	if got, err := Find(""); err != nil || got != fake {
		t.Errorf("CHROME_PATH: %q, %v", got, err)
	}
	if _, err := Find(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: %v", err)
	}
}
