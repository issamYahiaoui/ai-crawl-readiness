package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func siteReport(t *testing.T, out string) domain.SiteReport {
	t.Helper()
	var site domain.SiteReport
	if err := json.Unmarshal([]byte(out), &site); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return site
}

// TestSitemapAudit is the end-to-end path for several pages: three fixture pages
// read from a sitemap, audited concurrently, with per-page scores and the mean.
func TestSitemapAudit(t *testing.T) {
	origin := strings.TrimSuffix(serve(t, "multi"), "/")
	code, out, errOut := run(t, "--allow-private", "--format", "json", "--sitemap", origin+"/sitemap.xml", "--limit", "3")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	site := siteReport(t, out)
	if len(site.Pages) != 3 || len(site.Errors) != 0 {
		t.Fatalf("%d pages, %d errors; want 3 and 0", len(site.Pages), len(site.Errors))
	}
	wantURLs := []string{origin + "/", origin + "/garden.html", origin + "/app.html"}
	sum := 0
	for i, p := range site.Pages {
		if p.URL != wantURLs[i] || len(p.Checks) != len(domain.CheckOrder) {
			t.Errorf("page %d: %s with %d checks", i, p.URL, len(p.Checks))
		}
		sum += p.Score
	}
	if mean := (sum*2 + 3) / 6; site.Score != mean || site.LowestScore != site.Pages[2].Score {
		t.Errorf("score %d lowest %d; pages %d %d %d", site.Score, site.LowestScore, site.Pages[0].Score, site.Pages[1].Score, site.Pages[2].Score)
	}
	if site.Sitemap != origin+"/sitemap.xml" || site.SchemaVersion != domain.SchemaVersion {
		t.Errorf("sitemap %q, schema %q", site.Sitemap, site.SchemaVersion)
	}
}

func TestSeveralURLsAndReports(t *testing.T) {
	good, spa := serve(t, "good"), serve(t, "spa-shell")
	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "site.html")
	code, out, errOut := run(t, "--allow-private", good, spa, good, "--html", htmlPath, "--concurrency", "1")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, want := range []string{"Open Door 2 pages", "100  " + good, " 40  " + spa, "FAIL  Text present without JavaScript", "Mean score 70/100", "lowest 40"} {
		if !strings.Contains(out, want) {
			t.Errorf("text report lacks %q:\n%s", want, out)
		}
	}
	page, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Site report", `href="#page-2"`, `id="page-1-text-without-js"`, `id="page-2-sitemap"`, ">70<"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("HTML report lacks %q", want)
		}
	}
}

func TestSeveralURLsMarkdown(t *testing.T) {
	good, spa := serve(t, "good"), serve(t, "spa-shell")
	code, out, errOut := run(t, "--allow-private", "--format", "markdown", good, spa)
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, want := range []string{"## Open Door: mean 70/100 over 2 of 2 pages", "| 100 | " + good + " |", "| 40 | " + spa + " |",
		"### 40/100 for " + spa, "| Text present without JavaScript | fail |"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown report lacks %q:\n%s", want, out)
		}
	}
}

func TestSeveralURLsMinScoreUsesTheMean(t *testing.T) {
	good, spa := serve(t, "good"), serve(t, "spa-shell")
	code, _, errOut := run(t, "--allow-private", "--min-score", "71", good, spa)
	if code != ExitBelowScore || !strings.Contains(errOut, "mean score 70 is below the minimum of 71") {
		t.Errorf("exit %d: %s", code, errOut)
	}
	if code, _, _ := run(t, "--allow-private", "--min-score", "70", good, spa); code != ExitOK {
		t.Errorf("mean equal to the minimum should pass, got %d", code)
	}
}

func TestSeveralURLsReportsPagesThatCannotBeFetched(t *testing.T) {
	good, spa := serve(t, "good"), serve(t, "spa-shell")
	code, out, errOut := run(t, "--format", "json", good, spa)
	// Without --allow-private the loopback fixtures are refused; each page is an error,
	// the report is still written, and the exit code says pages were not fetched.
	if code != ExitFetch || !strings.Contains(errOut, "2 of 2 pages could not be fetched") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	site := siteReport(t, out)
	if len(site.Errors) != 2 || site.Errors[0].URL != good || !strings.Contains(site.Errors[0].Error, "private or internal address") {
		t.Errorf("errors: %+v", site.Errors)
	}
}

func TestSitemapErrors(t *testing.T) {
	origin := strings.TrimSuffix(serve(t, "good"), "/")
	if code, _, errOut := run(t, "--allow-private", "--sitemap", origin+"/nope.xml"); code != ExitFetch || !strings.Contains(errOut, "HTTP 404") {
		t.Errorf("missing sitemap: exit %d: %s", code, errOut)
	}
	if code, _, _ := run(t, "--sitemap", "not-a-url"); code != ExitUsage {
		t.Errorf("invalid sitemap URL: exit %d", code)
	}
	if code, _, _ := run(t, "--allow-private", "https://ex.com/", "ftp://ex.com/"); code != ExitUsage {
		t.Errorf("invalid second URL: exit %d", code)
	}
	for _, args := range [][]string{{"--limit", "0", "--sitemap", "https://ex.com/s.xml"}, {"--limit", "501", "https://ex.com"}, {"--concurrency", "0", "https://ex.com"}, {"--concurrency", "17", "https://ex.com"}} {
		if code, _, _ := run(t, args...); code != ExitUsage {
			t.Errorf("%v: exit %d, want %d", args, code, ExitUsage)
		}
	}
}

func TestDedupe(t *testing.T) {
	if got := strings.Join(dedupe([]string{"a", "b", "a", "c", "b"}), " "); got != "a b c" {
		t.Errorf("dedupe = %q", got)
	}
}
