package domain

import (
	"strings"
	"testing"
)

func mustParse(t *testing.T, html string) Page {
	t.Helper()
	p, err := ParsePage([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParsePageVisibleText(t *testing.T) {
	p := mustParse(t, `<html><head><title>T</title><style>.a{}</style>
<meta name="robots" content="NoIndex"><meta property="article:published_time" content="2026-01-02">
<script>var x = 1;</script><script type="application/ld+json">{"@type":"Thing"}</script></head>
<body><p>Hello <b>world</b></p><div hidden>secret</div><template>tmpl</template>
<noscript>Enable scripts</noscript><svg><text>icon</text></svg><div id="app"></div>
<h2>Why <i>this</i>?</h2><time datetime="2026-01-02">2 Jan 2026</time></body></html>`)
	if p.Text != "Hello world Enable scripts Why this ? 2 Jan 2026" {
		t.Errorf("Text = %q", p.Text)
	}
	if p.Words != 10 {
		t.Errorf("Words = %d", p.Words)
	}
	if p.ScriptBytes != len("var x = 1;") {
		t.Errorf("ScriptBytes = %d", p.ScriptBytes)
	}
	if len(p.JSONLD) != 1 || p.MetaRobots != "noindex" || len(p.MetaDates) != 1 {
		t.Errorf("JSONLD %v, robots %q, dates %v", p.JSONLD, p.MetaRobots, p.MetaDates)
	}
	if len(p.Headings) != 1 || p.Headings[0] != (Heading{Level: 2, Text: "Why this ?"}) {
		t.Errorf("Headings = %+v", p.Headings)
	}
	if len(p.TimeTexts) != 1 || len(p.EmptyRoots) != 1 || p.EmptyRoots[0] != "app" {
		t.Errorf("time %v, roots %v", p.TimeTexts, p.EmptyRoots)
	}
}

func TestPageAccessCheck(t *testing.T) {
	html := Fetched{URL: "u", Status: 200, ContentType: "text/html", Header: map[string]string{}}
	cases := []struct {
		name string
		res  Fetched
		page Page
		want Status
	}{
		{"ok", html, Page{}, StatusPass},
		{"404", Fetched{URL: "u", Status: 404, ContentType: "text/html"}, Page{}, StatusFail},
		{"pdf", Fetched{URL: "u", Status: 200, ContentType: "application/pdf"}, Page{}, StatusFail},
		{"meta noindex", html, Page{MetaRobots: "noindex, follow"}, StatusFail},
		{"meta none", html, Page{MetaRobots: "none"}, StatusFail},
		{"header noindex", Fetched{URL: "u", Status: 200, ContentType: "text/html", Header: map[string]string{"x-robots-tag": "googlebot: noindex"}}, Page{}, StatusFail},
		{"nosnippet", html, Page{MetaRobots: "nosnippet"}, StatusWarn},
		{"noai", html, Page{MetaRobots: "noai,noimageai"}, StatusWarn},
	}
	for _, c := range cases {
		if got := PageAccessCheck(c.res, c.page); got.Status != c.want {
			t.Errorf("%s: %s, want %s (%s)", c.name, got.Status, c.want, got.Summary)
		}
	}
}

func TestTextCheck(t *testing.T) {
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }
	page := func(n, script int) Page {
		text := words(n)
		return Page{Text: text, Words: n, ScriptBytes: script}
	}
	cases := []struct {
		name string
		page Page
		want Status
	}{
		{"shell", page(10, 5000), StatusFail},
		{"thin", page(100, 0), StatusWarn},
		{"script heavy", page(300, 100000), StatusWarn},
		{"good", page(300, 1000), StatusPass},
	}
	for _, c := range cases {
		if got := TextCheck(c.page); got.Status != c.want {
			t.Errorf("%s: %s, want %s (%s)", c.name, got.Status, c.want, got.Summary)
		}
	}
	shell := TextCheck(Page{EmptyRoots: []string{"root"}})
	if !strings.Contains(strings.Join(shell.Evidence, "|"), "#root") {
		t.Errorf("evidence should name the empty root: %v", shell.Evidence)
	}
	if TextShare(Page{}) != 0 {
		t.Error("empty page share should be 0")
	}
}

func TestJSONLDCheck(t *testing.T) {
	cases := []struct {
		name  string
		jsons []string
		want  Status
		types string
	}{
		{"none", nil, StatusFail, ""},
		{"invalid", []string{`{"@type":`}, StatusWarn, ""},
		{"no type", []string{`{"name":"x"}`}, StatusWarn, ""},
		{"graph", []string{`{"@graph":[{"@type":"Article"},{"@type":["Organization","Brand"]}]}`}, StatusPass, "Article, Organization, Brand"},
		{"array and dupes", []string{`[{"@type":"Product"},{"@type":"Product"}]`, `bad`}, StatusPass, "Product"},
	}
	for _, c := range cases {
		got := JSONLDCheck(Page{JSONLD: c.jsons})
		if got.Status != c.want {
			t.Errorf("%s: %s, want %s", c.name, got.Status, c.want)
		}
		if c.types != "" && got.Summary != "JSON-LD types: "+c.types {
			t.Errorf("%s: summary %q", c.name, got.Summary)
		}
	}
}

func TestLLMsTxtCheck(t *testing.T) {
	ok := func(ct, body string) Fetched {
		return Fetched{URL: "u", Status: 200, ContentType: ct, Body: []byte(body)}
	}
	cases := []struct {
		name string
		res  Fetched
		want Status
	}{
		{"missing", Fetched{Status: 404}, StatusFail},
		{"error", Fetched{Err: "reset"}, StatusWarn},
		{"html content type", ok("text/html", "# Title\n[a](/a)"), StatusWarn},
		{"html body", ok("text/plain", "<!doctype html>"), StatusWarn},
		{"no title", ok("text/plain", "Title\n[a](/a)"), StatusWarn},
		{"no links", ok("text/markdown", "# Title\n> summary"), StatusWarn},
		{"good", ok("text/plain", "# Title\n\n> Summary\n\n## Docs\n- [Intro](https://x.com/intro.md): start here\n"), StatusPass},
	}
	for _, c := range cases {
		if got := LLMsTxtCheck(c.res); got.Status != c.want {
			t.Errorf("%s: %s, want %s (%s)", c.name, got.Status, c.want, got.Summary)
		}
	}
}

func TestHeadingsCheck(t *testing.T) {
	if HeadingsCheck(Page{}).Status != StatusFail {
		t.Error("no headings should fail")
	}
	if got := HeadingsCheck(Page{Headings: []Heading{{1, "Pricing"}, {2, "Features"}}}); got.Status != StatusWarn {
		t.Errorf("plain headings: %s", got.Status)
	}
	if got := HeadingsCheck(Page{Headings: []Heading{{1, "Pricing"}, {2, "Is there a free plan?"}}}); got.Status != StatusPass {
		t.Errorf("question heading: %s", got.Status)
	}
	for text, want := range map[string]bool{"How it works": true, "Does it scale": true, "Pricing": false, "Who, us?": true, "Whom to call": false} {
		if IsQuestion(text) != want {
			t.Errorf("IsQuestion(%q) != %v", text, want)
		}
	}
}

func TestDatesCheck(t *testing.T) {
	cases := []struct {
		name string
		page Page
		want Status
	}{
		{"time element", Page{TimeTexts: []string{"yesterday"}}, StatusPass},
		{"iso in text", Page{Text: "Updated 2026-02-30 is not valid but 2026-02-28 is"}, StatusPass},
		{"month name", Page{Text: "Posted Sept. 3, 2025 by Ana"}, StatusPass},
		{"day first", Page{Text: "Posted 3 March 2025"}, StatusPass},
		{"meta only", Page{MetaDates: []string{"article:published_time=2026"}}, StatusWarn},
		{"json-ld only", Page{JSONLD: []string{`{"datePublished": "2026-01-01"}`}}, StatusWarn},
		{"none", Page{Text: "Version 2.0 released in spring"}, StatusFail},
	}
	for _, c := range cases {
		if got := DatesCheck(c.page); got.Status != c.want {
			t.Errorf("%s: %s, want %s", c.name, got.Status, c.want)
		}
	}
}

func TestScore(t *testing.T) {
	all := func(s Status) []Result {
		var out []Result
		for _, id := range CheckOrder {
			out = append(out, newResult(id, s, ""))
		}
		return out
	}
	total := 0
	for _, d := range definitions {
		total += d.weight
	}
	if total != 100 {
		t.Errorf("weights sum to %d, want 100", total)
	}
	if Score(all(StatusPass)) != 100 || Score(all(StatusWarn)) != 50 || Score(all(StatusFail)) != 0 || Score(nil) != 0 {
		t.Error("score bounds are wrong")
	}
	mixed := []Result{newResult(CheckTextWithoutJS, StatusPass, ""), newResult(CheckRobotsAnswer, StatusFail, "")}
	if Score(mixed) != 50 {
		t.Errorf("mixed score %d", Score(mixed))
	}
	if len(CheckOrder) != len(definitions) {
		t.Error("CheckOrder and definitions disagree")
	}
	r := Report{Checks: append(all(StatusPass)[:2], newResult(CheckSitemap, StatusWarn, ""), newResult(CheckJSONLD, StatusFail, ""))}
	if p, w, f := r.Counts(); p != 2 || w != 1 || f != 1 {
		t.Errorf("Counts = %d %d %d", p, w, f)
	}
}
