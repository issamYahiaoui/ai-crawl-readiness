package cli

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/chrome"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

var coverageLine = regexp.MustCompile(`^rendered page: \d+ words; (\d+)% of them are in the raw HTML$`)

// renderedCoverage audits site with --render and returns the measured coverage in percent.
func renderedCoverage(t *testing.T, site string) (int, domain.Result) {
	t.Helper()
	rep := auditArgs(t, site, "--render")
	for _, c := range rep.Checks {
		if c.ID != domain.CheckTextWithoutJS {
			continue
		}
		for _, e := range c.Evidence {
			if m := coverageLine.FindStringSubmatch(e); m != nil {
				pct, _ := strconv.Atoi(m[1])
				return pct, c
			}
		}
		t.Fatalf("%s: no rendered evidence in %q", site, c.Evidence)
	}
	t.Fatal("no text check")
	return 0, domain.Result{}
}

// TestRenderedComparison checks the rendered comparison end to end: with --render the
// spa-shell fixture reports under 10% and the good fixture over 90%.
func TestRenderedComparison(t *testing.T) {
	if _, err := chrome.Find(""); err != nil {
		t.Skip("no Chrome on this machine")
	}
	if pct, res := renderedCoverage(t, "spa-shell"); pct >= 10 || res.Status != domain.StatusFail {
		t.Errorf("spa-shell: %d%%, %s", pct, res.Status)
	}
	if pct, res := renderedCoverage(t, "good"); pct <= 90 || res.Status != domain.StatusPass {
		t.Errorf("good: %d%%, %s", pct, res.Status)
	}
}

func TestWithoutRenderNoRenderedEvidence(t *testing.T) {
	for _, c := range audit(t, "spa-shell").Checks {
		for _, e := range c.Evidence {
			if strings.HasPrefix(e, "rendered") {
				t.Errorf("%s: unexpected evidence %q", c.ID, e)
			}
		}
	}
}

func TestRenderWithMissingChromeIsAUsageError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-chrome")
	code, _, errOut := run(t, "--allow-private", "--render", "--chrome", missing, serve(t, "good"))
	if code != ExitUsage || !strings.Contains(errOut, "no Chrome or Chromium found") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}
