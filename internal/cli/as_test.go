package cli

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/testsite"
)

// A firewall that answers 403 to GPTBot, whatever robots.txt allows.
func TestAsCrawlerBlockedByFirewall(t *testing.T) {
	srv := httptest.NewServer(testsite.DenyAgent(testsite.Handler(testsite.Dir("good"), 0), "GPTBot"))
	t.Cleanup(srv.Close)

	code, out, errOut := run(t, "--allow-private", "--format", "json", "--as", "GPTBot", srv.URL+"/")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var rep domain.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	access := rep.Checks[0]
	if access.ID != domain.CheckPageAccess || access.Status != domain.StatusWarn {
		t.Fatalf("page access = %+v", access)
	}
	evidence := strings.Join(access.Evidence, "\n")
	for _, want := range []string{"GET as GPTBot (Mozilla/5.0", "HTTP 403", "GPTBot is answered differently: HTTP 403 instead of 200"} {
		if !strings.Contains(evidence, want) {
			t.Errorf("evidence lacks %q:\n%s", want, evidence)
		}
	}
	if rep.Score != 95 {
		t.Errorf("score = %d, want 95 (page access warns)", rep.Score)
	}
}

func TestAsCrawlerServedTheSamePage(t *testing.T) {
	rep := auditArgs(t, "good", "--as", "claude-user")
	access := rep.Checks[0]
	if access.Status != domain.StatusPass || !strings.Contains(strings.Join(access.Evidence, "\n"), "Claude-User gets the same status and text") {
		t.Errorf("page access = %+v", access)
	}
	if rep.Score != 100 {
		t.Errorf("score = %d, want 100", rep.Score)
	}
}

func TestAsRejectsUnknownAndNonFetchingTokens(t *testing.T) {
	for token, want := range map[string]string{
		"NoSuchBot":       "unknown crawler",
		"Google-Extended": "never fetches pages",
	} {
		code, _, errOut := run(t, "--as", token, "https://example.com/")
		if code != ExitUsage || !strings.Contains(errOut, want) {
			t.Errorf("--as %s: exit %d, stderr %q", token, code, errOut)
		}
	}
}
