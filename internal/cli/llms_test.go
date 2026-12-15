package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func llmsResult(t *testing.T, rep domain.Report) domain.Result {
	t.Helper()
	for _, c := range rep.Checks {
		if c.ID == domain.CheckLLMsTxt {
			return c
		}
	}
	t.Fatal("no llms.txt check in the report")
	return domain.Result{}
}

// TestLLMsTxtBrokenLink serves an llms.txt with one link that answers 404: the
// check warns and names that link, and only that link.
func TestLLMsTxtBrokenLink(t *testing.T) {
	rep := audit(t, "llms-links")
	got := llmsResult(t, rep)
	if got.Status != domain.StatusWarn {
		t.Fatalf("llms.txt: %s, want warn (%s)", got.Status, got.Summary)
	}
	broken := "broken link: " + strings.TrimSuffix(rep.URL, "/") + "/cold-brew.md (HTTP 404)"
	if !slices.Contains(got.Evidence, broken) || !slices.Contains(got.Evidence, "2 links checked, 1 do not resolve") {
		t.Errorf("evidence must name the broken link: %v", got.Evidence)
	}
	if slices.ContainsFunc(got.Evidence, func(e string) bool { return strings.Contains(e, "index.md") }) {
		t.Errorf("the working link must not be named: %v", got.Evidence)
	}
	if !slices.Contains(got.Evidence, "no /llms-full.txt (HTTP 404)") {
		t.Errorf("a missing llms-full.txt is reported: %v", got.Evidence)
	}
}

// TestLLMsTxtFullFile reports the good fixture's llms-full.txt and its links.
func TestLLMsTxtFullFile(t *testing.T) {
	got := llmsResult(t, audit(t, "good"))
	if got.Status != domain.StatusPass || !slices.Contains(got.Evidence, "2 links checked, all resolve") ||
		!slices.ContainsFunc(got.Evidence, func(e string) bool { return strings.HasPrefix(e, "/llms-full.txt: HTTP 200") }) {
		t.Errorf("llms.txt: %s %v", got.Status, got.Evidence)
	}
}
