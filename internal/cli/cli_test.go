package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/httpfetch"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/application"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/testsite"
)

// direct builds the real HTTP adapter without proxies, so fixture servers on
// loopback are reached directly.
func direct(o httpfetch.Options) application.Fetcher {
	o.Proxy = func(*http.Request) (*url.URL, error) { return nil, nil }
	return httpfetch.New(o)
}

func serve(t *testing.T, site string) string {
	t.Helper()
	srv := httptest.NewServer(testsite.Handler(testsite.Dir(site), 0))
	t.Cleanup(srv.Close)
	return srv.URL + "/"
}

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(context.Background(), args, Env{Stdout: &out, Stderr: &errOut, NewFetcher: direct})
	return code, out.String(), errOut.String()
}

func audit(t *testing.T, site string) domain.Report {
	t.Helper()
	return auditArgs(t, site)
}

func auditArgs(t *testing.T, site string, extra ...string) domain.Report {
	t.Helper()
	code, out, errOut := run(t, append([]string{"--allow-private", "--format", "json", serve(t, site)}, extra...)...)
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var rep domain.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

// TestFixtureSites is the end-to-end happy path and covers every check against a
// fixture site served locally.
func TestFixtureSites(t *testing.T) {
	P, W, F := domain.StatusPass, domain.StatusWarn, domain.StatusFail
	cases := map[string]struct {
		score int
		want  map[domain.CheckID]domain.Status
	}{
		"good": {100, map[domain.CheckID]domain.Status{
			domain.CheckPageAccess: P, domain.CheckRobotsAnswer: P, domain.CheckRobotsTraining: P, domain.CheckSitemap: P,
			domain.CheckCanonical: P, domain.CheckTextWithoutJS: P, domain.CheckJSONLD: P, domain.CheckLLMsTxt: P, domain.CheckQuestionHeadings: P, domain.CheckVisibleDates: P,
		}},
		"spa-shell": {43, map[domain.CheckID]domain.Status{
			domain.CheckPageAccess: P, domain.CheckRobotsAnswer: P, domain.CheckSitemap: F, domain.CheckCanonical: W, domain.CheckTextWithoutJS: F,
			domain.CheckJSONLD: F, domain.CheckLLMsTxt: F, domain.CheckQuestionHeadings: F, domain.CheckVisibleDates: F,
		}},
		"blocked": {30, map[domain.CheckID]domain.Status{
			domain.CheckRobotsAnswer: W, domain.CheckRobotsTraining: W, domain.CheckTextWithoutJS: F, domain.CheckQuestionHeadings: W,
		}},
		"partial": {68, map[domain.CheckID]domain.Status{
			domain.CheckRobotsAnswer: P, domain.CheckRobotsTraining: W, domain.CheckSitemap: W, domain.CheckCanonical: W, domain.CheckTextWithoutJS: W,
			domain.CheckJSONLD: W, domain.CheckLLMsTxt: W, domain.CheckQuestionHeadings: W, domain.CheckVisibleDates: W,
		}},
		"noindex": {0, map[domain.CheckID]domain.Status{domain.CheckPageAccess: F}},
	}
	for site, c := range cases {
		t.Run(site, func(t *testing.T) {
			rep := audit(t, site)
			for _, got := range rep.Checks {
				if want, ok := c.want[got.ID]; ok && got.Status != want {
					t.Errorf("%s: %s, want %s (%s)", got.ID, got.Status, want, got.Summary)
				}
			}
			if c.score > 0 && rep.Score != c.score {
				t.Errorf("score %d, want %d", rep.Score, c.score)
			}
		})
	}
}

// TestCanonicalFixtures covers a self-canonical page with hreflang alternates and
// a page whose canonical points elsewhere.
func TestCanonicalFixtures(t *testing.T) {
	for site, want := range map[string][]string{
		"good":    {"/fr/", "hreflang x-default"},
		"partial": {"points to another page", "/garden/planner/"},
	} {
		rep := audit(t, site)
		for _, c := range rep.Checks {
			if c.ID != domain.CheckCanonical {
				continue
			}
			text := c.Summary + "\n" + strings.Join(c.Evidence, "\n")
			for _, w := range want {
				if !strings.Contains(text, w) {
					t.Errorf("%s: canonical check lacks %q:\n%s", site, w, text)
				}
			}
		}
	}
}

func TestTextAndHTMLReports(t *testing.T) {
	dir := t.TempDir()
	jsonPath, htmlPath := filepath.Join(dir, "r.json"), filepath.Join(dir, "r.html")
	code, out, _ := run(t, serve(t, "good"), "--allow-private", "--json", jsonPath, "--html="+htmlPath)
	if code != ExitOK || !strings.Contains(out, "Score 100/100") || strings.Contains(out, "\033[") {
		t.Fatalf("exit %d, output:\n%s", code, out)
	}
	page, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<!doctype html>", "Open Door report", ">100<", `id="text-without-js"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("HTML report lacks %q", want)
		}
	}
	// Scripts are inline only, and the theme button stays hidden until one runs, so the
	// page loads nothing and reads in full without them.
	if strings.Contains(string(page), "<script src") || strings.Contains(string(page), "http-equiv") ||
		!strings.Contains(string(page), `aria-label="Light theme" hidden>`) {
		t.Error("HTML report must be self-contained and readable without script")
	}
	if raw, err := os.ReadFile(jsonPath); err != nil || !json.Valid(raw) {
		t.Errorf("JSON report invalid: %v", err)
	}
	code, out, _ = run(t, "--allow-private", "--format", "html", serve(t, "good"))
	if code != ExitOK || !strings.HasPrefix(out, "<!doctype html>") {
		t.Errorf("--format html: exit %d", code)
	}
}

func TestMarkdownReport(t *testing.T) {
	mdPath := filepath.Join(t.TempDir(), "r.md")
	code, out, errOut := run(t, "--allow-private", "--format", "markdown", "--markdown", mdPath, serve(t, "good"))
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	file, err := os.ReadFile(mdPath)
	if err != nil || string(file) != out {
		t.Fatalf("the --markdown file must match the --format markdown output: %v", err)
	}
	rep := audit(t, "good")
	if !strings.HasPrefix(out, "## Open Door: 100/100 for ") || len(rep.Checks) == 0 {
		t.Fatalf("markdown report:\n%s", out)
	}
	for _, c := range rep.Checks {
		if !strings.Contains(out, "**"+c.Title+"** (pass)") {
			t.Errorf("markdown report lacks the evidence of %q", c.Title)
		}
	}
}

func TestMinScore(t *testing.T) {
	code, _, errOut := run(t, "--allow-private", "--min-score", "60", serve(t, "spa-shell"))
	if code != ExitBelowScore || !strings.Contains(errOut, "below the minimum of 60") {
		t.Errorf("exit %d: %s", code, errOut)
	}
	if code, _, _ := run(t, "--allow-private", "--min-score", "40", serve(t, "spa-shell")); code != ExitOK {
		t.Errorf("score equal to the minimum should pass, got %d", code)
	}
}

func TestRefusesPrivateAddressByDefault(t *testing.T) {
	code, _, errOut := run(t, serve(t, "good"))
	if code != ExitFetch || !strings.Contains(errOut, "private or internal address") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := [][]string{
		{},
		{"a", "b"},
		{"--format", "xml", "https://ex.com"},
		{"--min-score", "101", "https://ex.com"},
		{"--timeout", "0s", "https://ex.com"},
		{"--nope", "https://ex.com"},
		{"ftp://ex.com"},
	}
	for _, args := range cases {
		if code, _, _ := run(t, args...); code != ExitUsage {
			t.Errorf("%v: exit %d, want %d", args, code, ExitUsage)
		}
	}
	if code, out, _ := run(t, "--version"); code != ExitOK || !strings.HasPrefix(out, "open-door/") {
		t.Errorf("--version: %d %q", code, out)
	}
	if code, _, errOut := run(t, "-h"); code != ExitOK || !strings.Contains(errOut, "Usage:") {
		t.Errorf("-h: %d", code)
	}
	if code, _, _ := run(t, "--json", "/nonexistent-dir/x.json", "--allow-private", serve(t, "good")); code != ExitUsage {
		t.Errorf("unwritable --json: %d", code)
	}
}

func TestReorder(t *testing.T) {
	got := strings.Join(reorder([]string{"u", "--format", "json", "--no-color", "--min-score=5", "--", "-x"}), " ")
	if got != "--format json --no-color --min-score=5 u -x" {
		t.Errorf("reorder = %q", got)
	}
}
