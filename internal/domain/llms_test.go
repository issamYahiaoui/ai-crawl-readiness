package domain

import (
	"slices"
	"strings"
	"testing"
)

func text(u, body string) Fetched {
	return Fetched{URL: u, Status: 200, ContentType: "text/plain", Body: []byte(body)}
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
		if got := LLMsTxtCheck(LLMsTxt{Index: c.res}); got.Status != c.want {
			t.Errorf("%s: %s, want %s (%s)", c.name, got.Status, c.want, got.Summary)
		}
	}
}

func TestLLMsTxtLinks(t *testing.T) {
	res := text("https://ex.com/llms.txt", "# Docs\n\n"+
		"- [Intro](/intro.md): start\n"+
		"- [Intro again](https://ex.com/intro.md#top)\n"+
		"- [API](api.md)\n"+
		"- [Mail](mailto:a@ex.com)\n"+
		"- [Other site](https://other.org/guide)\n")
	want := []string{"https://ex.com/intro.md", "https://ex.com/api.md", "https://other.org/guide"}
	if got := LLMsTxtLinks(res); !slices.Equal(got, want) {
		t.Errorf("links: %v, want %v", got, want)
	}
	for name, bad := range map[string]Fetched{
		"missing":  {URL: "https://ex.com/llms.txt", Status: 404},
		"html":     {URL: "https://ex.com/llms.txt", Status: 200, ContentType: "text/html", Body: []byte("# T\n[a](/a)")},
		"no title": text("https://ex.com/llms.txt", "T\n[a](/a)"),
	} {
		if got := LLMsTxtLinks(bad); got != nil {
			t.Errorf("%s: want no links, got %v", name, got)
		}
	}
}

func TestLLMsTxtCheckBrokenLinks(t *testing.T) {
	index := text("https://ex.com/llms.txt", "# Docs\n- [A](/a.md)\n- [B](/b.md)\n")
	in := LLMsTxt{Index: index, Links: []LinkedDoc{
		{URL: "https://ex.com/a.md", Res: text("https://ex.com/a.md", "# A")},
		{URL: "https://ex.com/b.md", Res: Fetched{URL: "https://ex.com/b.md", Status: 404}},
	}}
	got := LLMsTxtCheck(in)
	if got.Status != StatusWarn || !strings.Contains(got.Summary, "1 of 2") {
		t.Fatalf("%s: %s", got.Status, got.Summary)
	}
	if !slices.Contains(got.Evidence, "broken link: https://ex.com/b.md (HTTP 404)") {
		t.Errorf("the broken link must be named: %v", got.Evidence)
	}
	if slices.ContainsFunc(got.Evidence, func(e string) bool { return strings.Contains(e, "a.md") }) {
		t.Errorf("a working link must not be named: %v", got.Evidence)
	}

	in.Links[1].Res = Fetched{URL: "https://ex.com/b.md", Err: "refusing to fetch a private or internal address"}
	if got := LLMsTxtCheck(in); !slices.Contains(got.Evidence, "broken link: https://ex.com/b.md (refusing to fetch a private or internal address)") {
		t.Errorf("a transport error must be named: %v", got.Evidence)
	}

	in.Links[1].Res = text("https://ex.com/b.md", "# B")
	got = LLMsTxtCheck(in)
	if got.Status != StatusPass || !slices.Contains(got.Evidence, "2 links checked, all resolve") {
		t.Errorf("all links resolve: %s %v", got.Status, got.Evidence)
	}
}

func TestLLMsTxtCheckCapsBrokenEvidence(t *testing.T) {
	var body strings.Builder
	body.WriteString("# Docs\n")
	var docs []LinkedDoc
	for i := range 12 {
		u := "https://ex.com/" + string(rune('a'+i)) + ".md"
		body.WriteString("- [x](" + u + ")\n")
		if len(docs) < MaxLLMsTxtLinks {
			docs = append(docs, LinkedDoc{URL: u, Res: Fetched{URL: u, Status: 410}})
		}
	}
	got := LLMsTxtCheck(LLMsTxt{Index: text("https://ex.com/llms.txt", body.String()), Links: docs})
	if !slices.Contains(got.Evidence, "first 10 of 12 links checked, 10 do not resolve") ||
		!slices.Contains(got.Evidence, "and 5 more broken links") {
		t.Errorf("evidence: %v", got.Evidence)
	}
}

func TestLLMsTxtCheckFull(t *testing.T) {
	index := text("https://ex.com/llms.txt", "# Docs\n- [A](/a.md)\n")
	full := text("https://ex.com/llms-full.txt", "# Docs\n\nEverything.")
	got := LLMsTxtCheck(LLMsTxt{Index: index, Full: full})
	if got.Status != StatusPass || !slices.Contains(got.Evidence, "/llms-full.txt: HTTP 200, text/plain, 19 bytes") {
		t.Errorf("full file: %s %v", got.Status, got.Evidence)
	}
	missing := Fetched{URL: "https://ex.com/llms-full.txt", Status: 404}
	if got := LLMsTxtCheck(LLMsTxt{Index: index, Full: missing}); !slices.Contains(got.Evidence, "no /llms-full.txt (HTTP 404)") {
		t.Errorf("missing full file: %v", got.Evidence)
	}
	soft := Fetched{URL: "https://ex.com/llms-full.txt", Status: 200, ContentType: "text/html", Body: []byte("<html>")}
	if got := LLMsTxtCheck(LLMsTxt{Index: index, Full: soft}); !slices.Contains(got.Evidence, "/llms-full.txt is served as HTML, probably a soft 404") {
		t.Errorf("soft 404 full file: %v", got.Evidence)
	}
	noIndex := Fetched{URL: "https://ex.com/llms.txt", Status: 404}
	if got := LLMsTxtCheck(LLMsTxt{Index: noIndex, Full: full}); got.Status != StatusWarn || !strings.Contains(got.Summary, "llms-full.txt is there") {
		t.Errorf("only the full file: %s %s", got.Status, got.Summary)
	}
	if got := LLMsTxtCheck(LLMsTxt{Index: noIndex, Full: soft}); got.Status != StatusFail {
		t.Errorf("only a soft 404 full file must still fail: %s", got.Status)
	}
}
