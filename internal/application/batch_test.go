package application

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func xml(body string) domain.Fetched {
	return domain.Fetched{Status: 200, ContentType: "application/xml", Body: []byte(body)}
}

func urlset(locs ...string) string {
	var b strings.Builder
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, l := range locs {
		b.WriteString("<url><loc>" + l + "</loc></url>")
	}
	return b.String() + "</urlset>"
}

func TestAuditManyKeepsOrderAndAggregates(t *testing.T) {
	f := &fakeFetcher{
		responses: map[string]domain.Fetched{
			"https://ex.com/a": html(`<html><head><title>A</title></head><body><h1>What is A?</h1></body></html>`),
			"https://ex.com/b": html(`<html><head><title>B</title></head><body><p>b</p></body></html>`),
		},
		errs: map[string]error{"https://ex.com/c": errors.New("connection refused")},
	}
	site := Auditor{Fetcher: f, Tool: "t"}.AuditMany(context.Background(),
		[]string{"https://ex.com/a", "https://ex.com/c", "https://ex.com/b"}, 2)
	if len(site.Pages) != 2 || site.Pages[0].URL != "https://ex.com/a" || site.Pages[1].URL != "https://ex.com/b" {
		t.Fatalf("pages out of order: %+v", site.Pages)
	}
	if len(site.Errors) != 1 || site.Errors[0].URL != "https://ex.com/c" || !strings.Contains(site.Errors[0].Error, "connection refused") {
		t.Errorf("errors: %+v", site.Errors)
	}
	want := domain.NewSiteReport(site.Pages, nil)
	if site.Score != want.Score || site.LowestScore != want.LowestScore || site.Tool != "t" {
		t.Errorf("aggregate %d/%d, want %d/%d", site.Score, site.LowestScore, want.Score, want.LowestScore)
	}
}

func TestAuditManySharesOriginRequests(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"https://ex.com/a": html("<h1>A</h1>"), "https://ex.com/b": html("<h1>B</h1>"), "https://ex.com/c": html("<h1>C</h1>"),
	}}
	Auditor{Fetcher: f}.AuditMany(context.Background(), []string{"https://ex.com/a", "https://ex.com/b", "https://ex.com/c"}, 3)
	robots := 0
	for _, u := range f.seen {
		if u == "https://ex.com/robots.txt" {
			robots++
		}
	}
	if robots != 1 {
		t.Errorf("robots.txt fetched %d times, want once", robots)
	}
}

// countingFetcher records the highest number of page fetches in flight at once.
type countingFetcher struct {
	inFlight, peak atomic.Int32
}

func (c *countingFetcher) Fetch(_ context.Context, u string) (domain.Fetched, error) {
	if !strings.HasSuffix(u, ".txt") && !strings.HasSuffix(u, ".xml") {
		n := c.inFlight.Add(1)
		defer c.inFlight.Add(-1)
		c.raisePeak(n)
		time.Sleep(20 * time.Millisecond)
		return domain.Fetched{URL: u, Status: 200, ContentType: "text/html", Body: []byte("<h1>x</h1>")}, nil
	}
	return domain.Fetched{URL: u, Status: 404}, nil
}

// raisePeak records n as the peak if it is higher than the current one.
func (c *countingFetcher) raisePeak(n int32) {
	for {
		p := c.peak.Load()
		if n <= p || c.peak.CompareAndSwap(p, n) {
			return
		}
	}
}

func TestAuditManyCapsConcurrency(t *testing.T) {
	c := &countingFetcher{}
	var urls []string
	for _, p := range []string{"a", "b", "c", "d", "e", "f"} {
		urls = append(urls, "https://ex.com/"+p)
	}
	site := Auditor{Fetcher: c}.AuditMany(context.Background(), urls, 2)
	if len(site.Pages) != 6 {
		t.Fatalf("%d pages audited", len(site.Pages))
	}
	if peak := c.peak.Load(); peak > 2 {
		t.Errorf("%d pages fetched at once, cap is 2", peak)
	}
}

func TestAuditManyStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	site := Auditor{Fetcher: &countingFetcher{}}.AuditMany(ctx, []string{"https://ex.com/a", "https://ex.com/b"}, 1)
	if len(site.Pages)+len(site.Errors) != 2 {
		t.Errorf("every URL must be reported: %+v", site)
	}
}

func TestSitemapURLs(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"https://ex.com/sitemap.xml": xml(urlset("https://ex.com/", "https://ex.com/a", "https://ex.com/a#top", "mailto:x@ex.com", "https://ex.com/b")),
	}}
	got, err := Auditor{Fetcher: f}.SitemapURLs(context.Background(), "https://ex.com/sitemap.xml", 10)
	if err != nil || strings.Join(got, " ") != "https://ex.com/ https://ex.com/a https://ex.com/b" {
		t.Errorf("got %v, %v", got, err)
	}
	got, _ = Auditor{Fetcher: f}.SitemapURLs(context.Background(), "https://ex.com/sitemap.xml", 2)
	if len(got) != 2 {
		t.Errorf("limit 2 returned %v", got)
	}
}

func TestSitemapURLsFollowsAnIndex(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"https://ex.com/index.xml": xml(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` +
			`<sitemap><loc>https://ex.com/missing.xml</loc></sitemap>` +
			`<sitemap><loc>https://ex.com/one.xml</loc></sitemap>` +
			`<sitemap><loc>https://ex.com/two.xml</loc></sitemap></sitemapindex>`),
		"https://ex.com/one.xml": xml(urlset("https://ex.com/1", "https://ex.com/2")),
		"https://ex.com/two.xml": xml(urlset("https://ex.com/3", "https://ex.com/4")),
	}}
	got, err := Auditor{Fetcher: f}.SitemapURLs(context.Background(), "https://ex.com/index.xml", 3)
	if err != nil || strings.Join(got, " ") != "https://ex.com/1 https://ex.com/2 https://ex.com/3" {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestSitemapURLsErrors(t *testing.T) {
	f := &fakeFetcher{
		responses: map[string]domain.Fetched{
			"https://ex.com/empty.xml": xml(urlset("ftp://ex.com/file")),
			"https://ex.com/bad.xml":   xml("<html></html>"),
		},
		errs: map[string]error{"https://ex.com/down.xml": errors.New("timeout")},
	}
	a := Auditor{Fetcher: f}
	for _, u := range []string{"https://ex.com/missing.xml", "https://ex.com/empty.xml", "https://ex.com/bad.xml", "https://ex.com/down.xml"} {
		if _, err := a.SitemapURLs(context.Background(), u, 5); !errors.Is(err, ErrSitemap) {
			t.Errorf("%s: %v, want ErrSitemap", u, err)
		}
	}
	if _, err := a.SitemapURLs(context.Background(), "not a url", 5); !errors.Is(err, ErrInvalidURL) {
		t.Errorf("invalid URL: %v", err)
	}
}
