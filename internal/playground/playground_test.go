package playground

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func pasted(t *testing.T, in PastedInput) Result {
	t.Helper()
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	return AuditPasted(context.Background(), raw)
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../testdata/sites/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "{{ORIGIN}}", "https://example.com")
}

func check(t *testing.T, r Result, id domain.CheckID) domain.Result {
	t.Helper()
	if r.Report == nil {
		t.Fatalf("no report: %s", r.Error)
	}
	for _, c := range r.Report.Checks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("no %s check", id)
	return domain.Result{}
}

func TestAuditPastedGoodPage(t *testing.T) {
	r := pasted(t, PastedInput{HTML: fixture(t, "good/index.html"), Robots: fixture(t, "good/robots.txt")})
	if got := check(t, r, domain.CheckTextWithoutJS).Status; got != domain.StatusPass {
		t.Errorf("text check: %s", got)
	}
	if got := check(t, r, domain.CheckRobotsAnswer).Status; got != domain.StatusPass {
		t.Errorf("robots check: %s", got)
	}
	if got := check(t, r, domain.CheckLLMsTxt).Status; got != domain.StatusFail {
		t.Errorf("llms.txt is not pasted, so it must be missing: %s", got)
	}
	if r.Report.URL != DefaultPastedURL {
		t.Errorf("url: %s", r.Report.URL)
	}
}

func TestAuditPastedShellFailsText(t *testing.T) {
	r := pasted(t, PastedInput{HTML: fixture(t, "spa-shell/index.html")})
	if got := check(t, r, domain.CheckTextWithoutJS).Status; got != domain.StatusFail {
		t.Errorf("text check: %s", got)
	}
}

func TestAuditPastedRobotsBlocksAnswerEngines(t *testing.T) {
	robots := "User-agent: OAI-SearchBot\nUser-agent: PerplexityBot\nUser-agent: Claude-SearchBot\nDisallow: /\n"
	r := pasted(t, PastedInput{URL: "https://shop.example/products/1", HTML: fixture(t, "good/index.html"), Robots: robots})
	c := check(t, r, domain.CheckRobotsAnswer)
	if c.Status == domain.StatusPass {
		t.Errorf("blocked answer engines must not pass: %+v", c)
	}
	if r.Report.URL != "https://shop.example/products/1" {
		t.Errorf("url: %s", r.Report.URL)
	}
}

func TestAuditPastedRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"not json":      `{`,
		"unknown field": `{"html":"<p>x</p>","cookie":"x"}`,
		"no html":       `{"html":"  "}`,
		"bad url":       `{"html":"<p>x</p>","url":"ftp://example.com/"}`,
		"relative url":  `{"html":"<p>x</p>","url":"/page"}`,
		"html too big":  `{"html":"` + strings.Repeat("a", MaxDocumentBytes+1) + `"}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			r := AuditPasted(context.Background(), []byte(raw))
			if r.Error == "" || r.Report != nil {
				t.Fatalf("want an error, got %+v", r)
			}
		})
	}
}

// endpoint fakes the fetch endpoint with the good fixture site.
func endpoint(t *testing.T) RoundTrip {
	files := map[string]string{
		"https://example.com/":           "good/index.html",
		"https://example.com/robots.txt": "good/robots.txt",
		"https://example.com/llms.txt":   "good/llms.txt",
	}
	return func(_ context.Context, rawURL string) ([]byte, error) {
		if strings.HasPrefix(rawURL, "https://private.example") {
			return []byte(`{"error":"refusing to fetch a private or internal address"}`), nil
		}
		ans := remoteAnswer{URL: rawURL, Status: 404, ContentType: "text/plain", Body: ""}
		if name, ok := files[rawURL]; ok {
			ans = remoteAnswer{URL: rawURL, Status: 200, ContentType: "text/html; charset=utf-8",
				Headers: map[string]string{"X-Robots-Tag": ""}, Body: base64.StdEncoding.EncodeToString([]byte(fixture(t, name)))}
		}
		return json.Marshal(ans)
	}
}

func TestAuditURL(t *testing.T) {
	r := AuditURL(context.Background(), "example.com", endpoint(t))
	if r.Report == nil {
		t.Fatalf("no report: %s", r.Error)
	}
	if r.Report.URL != "https://example.com/" {
		t.Errorf("a bare host must become https: %s", r.Report.URL)
	}
	if got := check(t, r, domain.CheckTextWithoutJS).Status; got != domain.StatusPass {
		t.Errorf("text check: %s", got)
	}
}

func TestAuditURLErrors(t *testing.T) {
	ctx := context.Background()
	if r := AuditURL(ctx, "https://private.example/", endpoint(t)); !strings.Contains(r.Error, "private or internal") {
		t.Errorf("refused page: %+v", r)
	}
	if r := AuditURL(ctx, "  ", endpoint(t)); r.Error == "" {
		t.Error("empty URL must be refused")
	}
	if r := AuditURL(ctx, "https://example.com/"+strings.Repeat("a", MaxURLLength), endpoint(t)); r.Error == "" {
		t.Error("long URL must be refused")
	}
	if r := AuditURL(ctx, "ftp://example.com/", endpoint(t)); !strings.Contains(r.Error, "absolute http or https") {
		t.Errorf("ftp: %+v", r)
	}
	down := func(context.Context, string) ([]byte, error) { return nil, errors.New("network down") }
	if r := AuditURL(ctx, "https://example.com/", down); !strings.Contains(r.Error, "network down") {
		t.Errorf("transport error: %+v", r)
	}
	garbage := func(context.Context, string) ([]byte, error) { return []byte("<html>"), nil }
	if r := AuditURL(ctx, "https://example.com/", garbage); !strings.Contains(r.Error, "unreadable answer") {
		t.Errorf("garbage answer: %+v", r)
	}
	badBody := func(context.Context, string) ([]byte, error) { return []byte(`{"status":200,"body":"%%%"}`), nil }
	if r := AuditURL(ctx, "https://example.com/", badBody); !strings.Contains(r.Error, "unreadable body") {
		t.Errorf("bad body: %+v", r)
	}
}
