package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestFindCrawler(t *testing.T) {
	c, err := FindCrawler("gptbot")
	if err != nil || c.Token != "GPTBot" || !strings.Contains(c.UserAgent, "GPTBot/") {
		t.Fatalf("FindCrawler(gptbot) = %+v, %v", c, err)
	}
	if _, err := FindCrawler("Google-Extended"); !errors.Is(err, ErrNoUserAgent) {
		t.Errorf("Google-Extended: want ErrNoUserAgent, got %v", err)
	}
	_, err = FindCrawler("NoSuchBot")
	if !errors.Is(err, ErrUnknownCrawler) || !strings.Contains(err.Error(), "ClaudeBot") {
		t.Errorf("NoSuchBot: want ErrUnknownCrawler listing the known tokens, got %v", err)
	}
}

func TestEveryFetchingCrawlerNamesItsTokenInItsUserAgent(t *testing.T) {
	for _, list := range [][]Crawler{AnswerCrawlers, TrainingCrawlers} {
		for _, c := range list {
			if c.UserAgent == "" {
				continue
			}
			if !strings.Contains(strings.ToLower(c.UserAgent), strings.ToLower(c.Token)) {
				t.Errorf("%s: user agent %q does not contain the token", c.Token, c.UserAgent)
			}
		}
	}
	if got := FetchingCrawlers(); slices.Contains(got, "Google-Extended") || !slices.Contains(got, "Googlebot") {
		t.Errorf("FetchingCrawlers() = %v", got)
	}
}

func TestCrawlerAccess(t *testing.T) {
	body := []byte("<html><body><p>" + strings.Repeat("plain words a crawler can read ", 20) + "</p></body></html>")
	html := "text/html; charset=utf-8"
	def := Fetched{URL: "https://example.com/", Status: 200, ContentType: html, Body: body}
	defPage, err := ParsePage(body)
	if err != nil {
		t.Fatal(err)
	}
	base := PageAccessCheck(def, defPage)
	gpt, _ := FindCrawler("GPTBot")

	cases := map[string]struct {
		as         Fetched
		base       Result
		want       Status
		evidence   string
		summaryHas string
	}{
		"same answer": {
			as: def, base: base, want: StatusPass, evidence: "GPTBot gets the same status and text",
		},
		"403 for the crawler": {
			as:   Fetched{URL: def.URL, Status: 403, ContentType: html, Body: []byte("<p>Forbidden</p>")},
			base: base, want: StatusWarn, evidence: "HTTP 403 instead of 200", summaryHas: "GPTBot is answered differently",
		},
		"request fails": {
			as: Fetched{URL: def.URL, Err: "connection reset"}, base: base, want: StatusWarn, evidence: "request failed: connection reset",
		},
		"redirected elsewhere": {
			as:   Fetched{URL: "https://example.com/blocked", Status: 200, ContentType: html, Body: body},
			base: base, want: StatusWarn, evidence: "redirected to https://example.com/blocked",
		},
		"trimmed text": {
			as:   Fetched{URL: def.URL, Status: 200, ContentType: html, Body: []byte("<p>plain words</p>")},
			base: base, want: StatusWarn, evidence: "2 words, 2% of the default fetch's 120",
		},
		"a failing check stays failing": {
			as:   Fetched{URL: def.URL, Status: 403},
			base: newResult(CheckPageAccess, StatusFail, "the page asks not to be indexed (noindex)"),
			want: StatusFail, evidence: "HTTP 403 instead of 200", summaryHas: "noindex",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := CrawlerAccess(tc.base, def, defPage, gpt, tc.as)
			if got.Status != tc.want {
				t.Errorf("status = %s, want %s (%s)", got.Status, tc.want, got.Summary)
			}
			joined := strings.Join(got.Evidence, "\n")
			if !strings.Contains(joined, tc.evidence) {
				t.Errorf("evidence lacks %q:\n%s", tc.evidence, joined)
			}
			if !strings.Contains(joined, "GET as GPTBot (Mozilla/5.0") {
				t.Errorf("evidence lacks the crawler's request line:\n%s", joined)
			}
			if tc.summaryHas != "" && !strings.Contains(got.Summary, tc.summaryHas) {
				t.Errorf("summary %q lacks %q", got.Summary, tc.summaryHas)
			}
			if len(tc.base.Evidence) > 0 && &got.Evidence[0] == &tc.base.Evidence[0] {
				t.Error("the base result's evidence was modified in place")
			}
		})
	}
}
