package memfetch

import (
	"context"
	"testing"
)

func TestSite(t *testing.T) {
	s := Site{}
	s.Add("https://example.com/robots.txt", "text/plain", "User-agent: *\nAllow: /\n")
	got, err := s.Fetch(context.Background(), "https://example.com/robots.txt")
	if err != nil || !got.OK() || string(got.Body) != "User-agent: *\nAllow: /\n" {
		t.Fatalf("stored document: %+v, %v", got, err)
	}
	missing, err := s.Fetch(context.Background(), "https://example.com/llms.txt")
	if err != nil || missing.Status != 404 || missing.URL != "https://example.com/llms.txt" {
		t.Fatalf("missing document: %+v, %v", missing, err)
	}
}
