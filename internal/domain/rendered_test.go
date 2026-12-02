package domain

import (
	"strings"
	"testing"
)

func TestParseRenderedPageSkipsNoscript(t *testing.T) {
	doc := []byte(`<html><body><noscript>Enable scripts</noscript><p>Hello world</p></body></html>`)
	p, err := ParseRenderedPage(doc)
	if err != nil {
		t.Fatal(err)
	}
	if p.Text != "Hello world" {
		t.Errorf("rendered Text = %q", p.Text)
	}
	raw := mustParse(t, string(doc))
	if raw.Text != "Enable scripts Hello world" {
		t.Errorf("raw Text = %q", raw.Text)
	}
}

func TestCoverage(t *testing.T) {
	page := func(text string) Page { return Page{Text: text, Words: len(strings.Fields(text))} }
	cases := []struct {
		raw, rendered string
		share         float64
		words         int
	}{
		{"one two three", "One, two; THREE!", 1, 3},
		{"the cat", "the the cat sat", 0.5, 4}, // multiset: one "the" covered, "sat" missing
		{"", "nothing here at all", 0, 4},
		{"raw only", "", 1, 0},
		{"café 2026", "Café 2026 café", 2.0 / 3, 3},
	}
	for _, c := range cases {
		share, words := Coverage(page(c.raw), page(c.rendered))
		if words != c.words || share < c.share-1e-9 || share > c.share+1e-9 {
			t.Errorf("Coverage(%q, %q) = %.3f, %d; want %.3f, %d", c.raw, c.rendered, share, words, c.share, c.words)
		}
	}
}

func TestTextCheckRendered(t *testing.T) {
	words := func(n int, w string) Page {
		text := strings.TrimSpace(strings.Repeat(w+" ", n))
		return Page{Text: text, Words: n, ScriptBytes: 100000} // a heavy script payload no longer warns
	}
	mixed := func(a, b int) Page {
		text := strings.TrimSpace(strings.Repeat("a ", a) + strings.Repeat("b ", b))
		return Page{Text: text, Words: a + b}
	}
	cases := []struct {
		name          string
		raw, rendered Page
		want          Status
		summary       string
	}{
		{"all present", words(200, "a"), words(200, "a"), StatusPass, "100% of the rendered text"},
		{"most missing", words(10, "a"), words(200, "a"), StatusFail, "5% of the rendered text"},
		{"empty shell but covered", words(20, "a"), words(20, "a"), StatusFail, "only 20 words"},
		{"some missing", words(160, "a"), words(200, "a"), StatusWarn, "80% of the rendered text"},
		{"thin but covered", words(100, "a"), mixed(100, 5), StatusWarn, "100 words without JavaScript"},
	}
	for _, c := range cases {
		got := TextCheckRendered(c.raw, c.rendered)
		if got.Status != c.want || !strings.Contains(got.Summary, c.summary) {
			t.Errorf("%s: %s %q, want %s containing %q", c.name, got.Status, got.Summary, c.want, c.summary)
		}
		if last := got.Evidence[len(got.Evidence)-1]; !strings.HasPrefix(last, "rendered page: ") {
			t.Errorf("%s: last evidence %q", c.name, last)
		}
	}
}

func TestTextCheckRenderFailedKeepsHeuristic(t *testing.T) {
	raw := Page{Text: strings.Repeat("w ", 200), Words: 200}
	got := TextCheckRenderFailed(raw, "chrome exited")
	if got.Status != TextCheck(raw).Status {
		t.Errorf("status %s", got.Status)
	}
	if last := got.Evidence[len(got.Evidence)-1]; last != "rendered comparison unavailable: chrome exited" {
		t.Errorf("evidence %q", last)
	}
}
