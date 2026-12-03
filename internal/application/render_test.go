package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

type fakeRenderer struct {
	body []byte
	err  error
	seen string
}

func (r *fakeRenderer) Render(_ context.Context, u string) ([]byte, error) {
	r.seen = u
	return r.body, r.err
}

func lastEvidence(r domain.Result) string { return r.Evidence[len(r.Evidence)-1] }

func TestAuditComparesWithRenderedPage(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{
		"https://ex.com/": html(`<div id="root"></div><noscript>Enable JavaScript</noscript>`),
	}}
	r := &fakeRenderer{body: []byte(`<html><body><noscript>Enable JavaScript</noscript><div id="root"><p>` +
		strings.Repeat("rendered words ", 50) + `</p></div></body></html>`)}
	rep, err := Auditor{Fetcher: f, Renderer: r}.Audit(context.Background(), "https://ex.com")
	if err != nil {
		t.Fatal(err)
	}
	text := byID(rep)[domain.CheckTextWithoutJS]
	if r.seen != "https://ex.com/" {
		t.Errorf("rendered %q", r.seen)
	}
	if text.Status != domain.StatusFail || lastEvidence(text) != "rendered page: 100 words; 0% of them are in the raw HTML" {
		t.Errorf("text check %s, evidence %q", text.Status, lastEvidence(text))
	}
}

func TestAuditKeepsHeuristicWhenRenderFails(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{"https://ex.com/": html("<p>hi</p>")}}
	rep, err := Auditor{Fetcher: f, Renderer: &fakeRenderer{err: errors.New("chrome exited")}}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	if got := lastEvidence(byID(rep)[domain.CheckTextWithoutJS]); got != "rendered comparison unavailable: chrome exited" {
		t.Errorf("evidence %q", got)
	}
}

func TestAuditWithoutRendererIsUnchanged(t *testing.T) {
	f := &fakeFetcher{responses: map[string]domain.Fetched{"https://ex.com/": html("<p>hi</p>")}}
	rep, err := Auditor{Fetcher: f}.Audit(context.Background(), "https://ex.com/")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := domain.ParsePage([]byte("<p>hi</p>"))
	got, want := byID(rep)[domain.CheckTextWithoutJS], domain.TextCheck(raw)
	if got.Summary != want.Summary || strings.Join(got.Evidence, "|") != strings.Join(want.Evidence, "|") {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
