package domain

import (
	"strings"
	"testing"
)

func canonicalOf(t *testing.T, pageURL, head, linkHeader string) Result {
	t.Helper()
	page := mustParse(t, "<html><head>"+head+"</head><body><p>x</p></body></html>")
	res := Fetched{URL: pageURL, Status: 200, ContentType: "text/html", Header: map[string]string{"link": linkHeader}}
	return CanonicalCheck(res, page)
}

func TestCanonicalCheck(t *testing.T) {
	cases := []struct {
		name, url, head, header string
		want                    Status
		summary                 string
	}{
		{"self", "https://a.example/guide", `<link rel="canonical" href="https://a.example/guide">`, "", StatusPass, "itself"},
		{"self relative", "https://a.example/guide", `<link rel="canonical" href="/guide">`, "", StatusPass, "itself"},
		{"self after normalising", "https://A.example:443/guide#top", `<link rel="Canonical" href="https://a.example/guide">`, "", StatusPass, "itself"},
		{"self with base", "https://a.example/x/guide", `<base href="/x/"><link rel="canonical" href="guide">`, "", StatusPass, "itself"},
		{"cross", "https://a.example/guide?utm=1", `<link rel="canonical" href="https://a.example/guide">`, "", StatusWarn, "crawlers index https://a.example/guide instead"},
		{"trailing slash differs", "https://a.example/guide", `<link rel="canonical" href="https://a.example/guide/">`, "", StatusWarn, "another page"},
		{"missing", "https://a.example/", ``, "", StatusWarn, "no canonical URL declared"},
		{"two different", "https://a.example/", `<link rel="canonical" href="/"><link rel="canonical" href="/b">`, "", StatusWarn, "2 different canonical URLs"},
		{"header and HTML agree", "https://a.example/", `<link rel="canonical" href="/">`, `<https://a.example/>; rel="canonical"`, StatusPass, "itself"},
		{"header disagrees", "https://a.example/", `<link rel="canonical" href="/">`, `<https://b.example/>; rel=canonical`, StatusWarn, "2 different"},
		{"header only, cross", "https://a.example/doc.pdf", ``, `<https://a.example/doc>; rel="canonical"`, StatusWarn, "another page"},
		{"not http", "https://a.example/", `<link rel="canonical" href="javascript:void(0)">`, "", StatusWarn, "not a valid http"},
		{"hreflang with self", "https://a.example/en/", `<link rel="canonical" href="/en/">
			<link rel="alternate" hreflang="en" href="/en/"><link rel="alternate" hreflang="fr-CA" href="/fr/">
			<link rel="alternate" hreflang="x-default" href="/">`, "", StatusPass, "lists 3 hreflang alternates"},
		{"hreflang without self", "https://a.example/en/", `<link rel="canonical" href="/en/">
			<link rel="alternate" hreflang="fr" href="/fr/">`, "", StatusWarn, "none points back to this page"},
		{"hreflang invalid", "https://a.example/en/", `<link rel="canonical" href="/en/">
			<link rel="alternate" hreflang="en" href="/en/"><link rel="alternate" hreflang="en_UK" href="/uk/">`, "", StatusWarn, `invalid hreflang value "en_UK"`},
		{"hreflang from header", "https://a.example/en/", `<link rel="canonical" href="/en/">`,
			`<https://a.example/en/>; rel="alternate"; hreflang="en", <https://a.example/de/>; rel="alternate"; hreflang="de"`, StatusPass, "lists 2"},
		{"alternate without hreflang ignored", "https://a.example/", `<link rel="canonical" href="/">
			<link rel="alternate" type="application/rss+xml" href="/feed">`, "", StatusPass, "itself"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := canonicalOf(t, c.url, c.head, c.header)
			if got.Status != c.want || !strings.Contains(got.Summary, c.summary) {
				t.Errorf("%s: %q, want %s containing %q; evidence %v", got.Status, got.Summary, c.want, c.summary, got.Evidence)
			}
		})
	}
}

func TestCanonicalInBodyIsIgnored(t *testing.T) {
	page := mustParse(t, `<html><head></head><body><link rel="canonical" href="https://b.example/"><p>x</p></body></html>`)
	if len(page.Links) != 0 {
		t.Errorf("a canonical in <body> was read: %+v", page.Links)
	}
}

func TestCanonicalEvidence(t *testing.T) {
	got := canonicalOf(t, "https://a.example/", `<link rel="canonical" href="/">
		<link rel="alternate" hreflang="en" href="/"><link rel="alternate" hreflang="de" href="/de/">`,
		`<https://a.example/>; rel="canonical"`)
	want := []string{
		"canonical (Link header): https://a.example/",
		"canonical (HTML): https://a.example/",
		"hreflang en: https://a.example/",
		"hreflang de: https://a.example/de/",
	}
	if strings.Join(got.Evidence, "\n") != strings.Join(want, "\n") {
		t.Errorf("evidence:\n%s", strings.Join(got.Evidence, "\n"))
	}
}

func TestCanonicalEvidenceCapsAlternates(t *testing.T) {
	head := `<link rel="canonical" href="/"><link rel="alternate" hreflang="x-default" href="/">`
	for _, lang := range []string{"en", "fr", "de", "es", "it", "nl", "pt", "pl", "sv", "da"} {
		head += `<link rel="alternate" hreflang="` + lang + `" href="/` + lang + `/">`
	}
	got := canonicalOf(t, "https://a.example/", head, "")
	if got.Status != StatusPass || got.Evidence[len(got.Evidence)-1] != "and 3 more hreflang alternates" {
		t.Errorf("%s %v", got.Status, got.Evidence)
	}
}

func TestParseLinkHeader(t *testing.T) {
	got := ParseLinkHeader(`<https://a.example/a,b>; rel="preload canonical", <https://a.example/f>; rel=alternate; hreflang=fr, ` +
		`<https://a.example/style.css>; rel=stylesheet, garbage`)
	if len(got) != 2 || got[0].Href != "https://a.example/a,b" || got[0].Rel != RelCanonical ||
		got[1].Hreflang != "fr" || !got[1].Header {
		t.Errorf("ParseLinkHeader = %+v", got)
	}
	if len(ParseLinkHeader("")) != 0 {
		t.Error("empty header gave links")
	}
}
