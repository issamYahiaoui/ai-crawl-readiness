package application

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// fakeFetcher serves canned responses and records what was requested.
type fakeFetcher struct {
	mu        sync.Mutex
	responses map[string]domain.Fetched
	errs      map[string]error
	seen      []string
}

func (f *fakeFetcher) Fetch(_ context.Context, u string) (domain.Fetched, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, u)
	if err := f.errs[u]; err != nil {
		return domain.Fetched{}, err
	}
	if res, ok := f.responses[u]; ok {
		if res.URL == "" {
			res.URL = u
		}
		return res, nil
	}
	return domain.Fetched{URL: u, Status: 404}, nil
}

func (f *fakeFetcher) requested(u string) bool {
	for _, s := range f.seen {
		if s == u {
			return true
		}
	}
	return false
}

func html(body string) domain.Fetched {
	return domain.Fetched{Status: 200, ContentType: "text/html", Body: []byte(body), Header: map[string]string{}}
}

func byID(r domain.Report) map[domain.CheckID]domain.Result {
	out := map[domain.CheckID]domain.Result{}
	for _, c := range r.Checks {
		out[c.ID] = c
	}
	return out
}

func TestAuditRunsEveryCheckInOrder(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"https://ex.com/docs?x=1":   html("<h1>Docs</h1>"),
		"https://ex.com/robots.txt": {Status: 200, Body: []byte("User-agent: *\nDisallow: /docs\nSitemap: https://ex.com/a.xml\nSitemap: https://ex.com/b.xml\n")},
		"https://ex.com/b.xml":      {Status: 200, Body: []byte("<urlset><url><loc>https://ex.com/docs?x=1</loc></url></urlset>")},
	}, errs: map[string]error{"https://ex.com/a.xml": errors.New("boom")}}
	clock := []time.Time{time.Unix(100, 0), time.Unix(100, int64(250*time.Millisecond))}
	a := Auditor{Fetcher: f, Tool: "t/1", Now: func() time.Time { t := clock[0]; clock = clock[1:]; return t }}
	rep, err := a.Audit(context.Background(), "https://ex.com/docs?x=1#frag")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Checks) != len(domain.CheckOrder) {
		t.Fatalf("%d checks", len(rep.Checks))
	}
	for i, id := range domain.CheckOrder {
		if rep.Checks[i].ID != id {
			t.Errorf("check %d is %s, want %s", i, rep.Checks[i].ID, id)
		}
	}
	checks := byID(rep)
	if checks[domain.CheckRobotsAnswer].Status != domain.StatusFail {
		t.Errorf("robots should block /docs: %s", checks[domain.CheckRobotsAnswer].Summary)
	}
	if checks[domain.CheckSitemap].Status != domain.StatusPass {
		t.Errorf("sitemap: %s %v", checks[domain.CheckSitemap].Summary, checks[domain.CheckSitemap].Evidence)
	}
	if rep.URL != "https://ex.com/docs?x=1" || rep.DurationMS != 250 || rep.Tool != "t/1" || rep.SchemaVersion != "1" {
		t.Errorf("report header: %+v", rep)
	}
	if rep.Score != domain.Score(rep.Checks) {
		t.Error("score mismatch")
	}
}

func TestAuditFollowsRedirectOrigin(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"http://ex.com/":                func() domain.Fetched { r := html("<p>hi</p>"); r.URL = "https://www.ex.com/"; return r }(),
		"https://www.ex.com/robots.txt": {Status: 200, Body: []byte("User-agent: *\nDisallow: /\n")},
	}}
	rep, err := Auditor{Fetcher: f}.Audit(context.Background(), "http://ex.com")
	if err != nil {
		t.Fatal(err)
	}
	if !f.requested("https://www.ex.com/robots.txt") || !f.requested("https://www.ex.com/llms.txt") {
		t.Errorf("robots and llms.txt should come from the final origin: %v", f.seen)
	}
	if byID(rep)[domain.CheckRobotsAnswer].Status != domain.StatusFail || rep.FinalURL != "https://www.ex.com/" || rep.URL != "http://ex.com/" {
		t.Errorf("report: %+v", rep)
	}
}

func TestAuditSitemapFallback(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"https://ex.com/":            html("<p>x</p>"),
		"https://ex.com/sitemap.xml": {Status: 200, Body: []byte("<urlset><url><loc>https://ex.com/</loc></url></urlset>")},
	}}
	rep, err := Auditor{Fetcher: f}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	if got := byID(rep)[domain.CheckSitemap]; got.Status != domain.StatusWarn {
		t.Errorf("undeclared sitemap: %s %s", got.Status, got.Summary)
	}
}

func TestAuditErrors(t *testing.T) {
	for _, bad := range []string{"ftp://ex.com", "/relative", "http://", "::"} {
		if _, err := (Auditor{Fetcher: &fakeFetcher{}}).Audit(context.Background(), bad); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	boom := errors.New("refused")
	f := &fakeFetcher{errs: map[string]error{"https://ex.com/": boom}}
	_, err := Auditor{Fetcher: f}.Audit(context.Background(), "https://ex.com/")
	var pe *PageError
	if !errors.As(err, &pe) || !errors.Is(err, boom) || pe.Error() == "" {
		t.Errorf("want PageError wrapping the cause, got %v", err)
	}
}

func TestAuditReportsRobotsFetchError(t *testing.T) {
	f := &fakeFetcher{
		responses: map[string]domain.Fetched{"https://ex.com/": html("<p>x</p>")},
		errs:      map[string]error{"https://ex.com/robots.txt": errors.New("reset"), "https://ex.com/llms.txt": errors.New("reset")},
	}
	rep, err := Auditor{Fetcher: f}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	checks := byID(rep)
	if checks[domain.CheckRobotsAnswer].Status != domain.StatusWarn || checks[domain.CheckLLMsTxt].Status != domain.StatusWarn {
		t.Error("fetch errors should warn")
	}
}

func TestAuditFetchesLLMsTxtLinksUpToTheCap(t *testing.T) {
	body := "# Docs\n"
	for i := range domain.MaxLLMsTxtLinks + 2 {
		body += "- [p](/p" + string(rune('a'+i)) + ".md)\n"
	}
	f := &fakeFetcher{
		responses: map[string]domain.Fetched{
			"https://ex.com/":              html("<p>x</p>"),
			"https://ex.com/llms.txt":      {Status: 200, ContentType: "text/plain", Body: []byte(body)},
			"https://ex.com/llms-full.txt": {Status: 200, ContentType: "text/plain", Body: []byte("# Docs\nall")},
			"https://ex.com/pa.md":         {Status: 200, ContentType: "text/markdown", Body: []byte("# A")},
		},
		errs: map[string]error{"https://ex.com/pb.md": errors.New("refusing to fetch a private or internal address")},
	}
	rep, err := Auditor{Fetcher: f}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	if !f.requested("https://ex.com/llms-full.txt") || !f.requested("https://ex.com/pj.md") || f.requested("https://ex.com/pk.md") {
		t.Errorf("want llms-full.txt and the first %d links fetched, no more: %v", domain.MaxLLMsTxtLinks, f.seen)
	}
	got := byID(rep)[domain.CheckLLMsTxt]
	if got.Status != domain.StatusWarn || !strings.Contains(got.Summary, "9 of 10") {
		t.Errorf("llms.txt: %s %s %v", got.Status, got.Summary, got.Evidence)
	}
}
