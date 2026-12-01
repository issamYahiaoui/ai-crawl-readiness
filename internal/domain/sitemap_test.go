package domain

import (
	"bytes"
	"compress/gzip"
	"errors"
	"strings"
	"testing"
)

const urlset = `<?xml version="1.0"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
<url><loc> https://ex.com/ </loc></url><url><loc>https://ex.com/a</loc></url></urlset>`

func TestParseSitemap(t *testing.T) {
	sm, err := ParseSitemap([]byte(urlset))
	if err != nil || sm.Index || len(sm.Locs) != 2 || sm.Locs[0] != "https://ex.com/" {
		t.Fatalf("urlset: %+v, %v", sm, err)
	}
	idx, err := ParseSitemap([]byte(`<sitemapindex><sitemap><loc>https://ex.com/s1.xml</loc></sitemap></sitemapindex>`))
	if err != nil || !idx.Index || len(idx.Locs) != 1 {
		t.Fatalf("index: %+v, %v", idx, err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write([]byte(urlset))
	_ = zw.Close()
	gz, err := ParseSitemap(buf.Bytes())
	if err != nil || len(gz.Locs) != 2 {
		t.Fatalf("gzip: %+v, %v", gz, err)
	}
	if _, err := ParseSitemap([]byte(`<rss></rss>`)); !errors.Is(err, ErrNotSitemap) {
		t.Errorf("rss: %v", err)
	}
	if _, err := ParseSitemap([]byte(`<urlset><url>`)); err == nil {
		t.Error("broken XML should fail")
	}
	if _, err := ParseSitemap([]byte{0x1f, 0x8b, 0x00}); err == nil {
		t.Error("broken gzip should fail")
	}
}

func TestSitemapCheck(t *testing.T) {
	ok := Fetched{URL: "https://ex.com/sitemap.xml", Status: 200, Body: []byte(urlset)}
	cases := []struct {
		name      string
		responses []Fetched
		declared  bool
		want      Status
		evidence  string
	}{
		{"declared and readable", []Fetched{ok}, true, StatusPass, "the checked page is listed"},
		{"fallback only", []Fetched{ok}, false, StatusWarn, "2 URLs"},
		{"none", nil, false, StatusFail, ""},
		{"declared but 500", []Fetched{{URL: "u", Status: 500}}, true, StatusFail, "HTTP 500"},
		{"declared but empty", []Fetched{{URL: "u", Status: 200, Body: []byte("<urlset></urlset>")}}, true, StatusFail, "no URLs"},
		{"second one works", []Fetched{{URL: "u", Err: "timeout"}, ok}, true, StatusPass, "timeout"},
		{"fallback broken", []Fetched{{URL: "u", Status: 200, Body: []byte("<html>")}}, false, StatusFail, "u:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := SitemapCheck(c.responses, c.declared, "https://ex.com")
			if r.Status != c.want {
				t.Errorf("status %s, want %s: %s", r.Status, c.want, r.Summary)
			}
			if c.evidence != "" && !strings.Contains(strings.Join(r.Evidence, "|"), c.evidence) {
				t.Errorf("evidence %v lacks %q", r.Evidence, c.evidence)
			}
		})
	}
}
