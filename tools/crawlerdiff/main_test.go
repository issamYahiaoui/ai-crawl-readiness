package main

import (
	"bytes"
	"slices"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func TestAddedNamesIgnoresCaseAndSorts(t *testing.T) {
	upstream, err := upstreamNames([]byte(`{
		"zeta-bot": {"operator": "Z"},
		"GPTBot": {"operator": "OpenAI"},
		"Meta-ExternalAgent": {"operator": "Meta"},
		"AlphaBot": {"operator": "A"}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	ours := []domain.Crawler{{Token: "GPTBot"}, {Token: "meta-externalagent"}}
	if got, want := addedNames(upstream, ours), []string{"AlphaBot", "zeta-bot"}; !slices.Equal(got, want) {
		t.Errorf("addedNames = %v, want %v", got, want)
	}
}

func TestReport(t *testing.T) {
	var out bytes.Buffer
	report(&out, []string{"AlphaBot", "zeta-bot"}, 4)
	if want := "2 of the 4 names in ai.robots.txt are not in crawlers.json:\n  AlphaBot\n  zeta-bot\n"; out.String() != want {
		t.Errorf("report = %q, want %q", out.String(), want)
	}
	out.Reset()
	report(&out, nil, 3)
	if want := "every one of the 3 names in ai.robots.txt is in crawlers.json\n"; out.String() != want {
		t.Errorf("report = %q, want %q", out.String(), want)
	}
}

func TestUpstreamNamesRejectsAList(t *testing.T) {
	if _, err := upstreamNames([]byte(`["GPTBot"]`)); err == nil {
		t.Error("want an error for a JSON array")
	}
}
