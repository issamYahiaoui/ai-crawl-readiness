package application

import (
	"context"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func TestAuditFetchesThePageAgainAsTheCrawler(t *testing.T) {
	page := html("<h1>Docs</h1><p>" + strings.Repeat("words for everyone ", 60) + "</p>")
	def := &fakeFetcher{responses: map[string]domain.Fetched{"https://ex.com/": page}}
	blocked := domain.Fetched{Status: 403, ContentType: "text/html", Body: []byte("<p>Access denied</p>")}
	as := &fakeFetcher{responses: map[string]domain.Fetched{"https://ex.com/": blocked}}
	gpt, err := domain.FindCrawler("GPTBot")
	if err != nil {
		t.Fatal(err)
	}

	rep, err := Auditor{Fetcher: def, As: &CrawlerFetch{Crawler: gpt, Fetcher: as}}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	access := byID(rep)[domain.CheckPageAccess]
	if access.Status != domain.StatusWarn || !strings.Contains(strings.Join(access.Evidence, "\n"), "HTTP 403 instead of 200") {
		t.Errorf("page access = %+v", access)
	}
	if len(as.seen) != 1 || as.seen[0] != "https://ex.com/" {
		t.Errorf("the crawler fetcher requested %v, want only the page", as.seen)
	}
}

func TestAuditWithoutCrawlerFetchIsUnchanged(t *testing.T) {
	page := html("<h1>Docs</h1>")
	rep, err := Auditor{Fetcher: &fakeFetcher{responses: map[string]domain.Fetched{"https://ex.com/": page}}}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range byID(rep)[domain.CheckPageAccess].Evidence {
		if strings.Contains(e, " as ") {
			t.Errorf("unexpected crawler evidence %q", e)
		}
	}
}
