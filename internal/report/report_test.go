package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func sample() domain.Report {
	return domain.Report{
		SchemaVersion: "1", Tool: "open-door/0.0.0", URL: "http://a.test/", FinalURL: "https://a.test/<x>",
		Score: 45, StartedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), DurationMS: 12,
		Checks: []domain.Result{
			{ID: "sitemap", Title: "Sitemap", Status: domain.StatusWarn, Weight: 10, Summary: "s", Evidence: []string{"<script>alert(1)</script>"}},
			{ID: "json-ld", Title: "JSON-LD", Status: domain.StatusFail, Weight: 10, Summary: "f", Evidence: []string{}},
		},
	}
}

func TestText(t *testing.T) {
	var plain, colored bytes.Buffer
	if err := Text(&plain, sample(), false); err != nil {
		t.Fatal(err)
	}
	if err := Text(&colored, sample(), true); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"redirected to https://a.test/<x>", "WARN  Sitemap", "Score 45/100", "0 pass, 1 warn, 1 fail"} {
		if !strings.Contains(plain.String(), want) {
			t.Errorf("text report lacks %q:\n%s", want, plain.String())
		}
	}
	if strings.Contains(plain.String(), "\033[") || !strings.Contains(colored.String(), ansiAmber) {
		t.Error("colour handling is wrong")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	if err := JSON(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	var back domain.Report
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil || back.Score != 45 || len(back.Checks) != 2 {
		t.Errorf("round trip: %v %+v", err, back)
	}
	if !strings.Contains(buf.String(), `"evidence": []`) {
		t.Error("empty evidence must encode as [] not null")
	}
}

func TestHTMLEscapes(t *testing.T) {
	var buf bytes.Buffer
	if err := HTML(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "<script>alert") || !strings.Contains(out, "&lt;script&gt;") {
		t.Error("evidence must be escaped")
	}
	if !strings.Contains(out, `class="score fail"`) || !strings.Contains(out, "2026-01-02 03:04:05 UTC") {
		t.Error("score band or timestamp missing")
	}
	if strings.Contains(out, "<link") || strings.Contains(out, " src=") {
		t.Error("the report must not load anything from outside the file")
	}
}
