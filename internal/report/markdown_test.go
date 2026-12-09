package report

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

// golden compares got with testdata/name, or rewrites the file with -update.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the output; run go test ./internal/report -update to accept it.\ngot:\n%s", path, got)
	}
}

func TestMarkdownGolden(t *testing.T) {
	var buf bytes.Buffer
	if err := Markdown(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	golden(t, "report.md", buf.Bytes())
}

func TestSiteMarkdownGolden(t *testing.T) {
	var buf bytes.Buffer
	if err := SiteMarkdown(&buf, sampleSite()); err != nil {
		t.Fatal(err)
	}
	golden(t, "site.md", buf.Bytes())
}

// Every check title and every line of evidence reaches the Markdown report, which
// is what the job summary of the GitHub Action shows.
func TestMarkdownKeepsEvidence(t *testing.T) {
	r := sample()
	r.Checks = append(r.Checks, domain.Result{ID: "llms-txt", Title: "llms.txt", Status: domain.StatusPass, Weight: 5,
		Summary: "found", Evidence: []string{"GET /llms.txt: 200", "3 links"}})
	var buf bytes.Buffer
	if err := Markdown(&buf, r); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, c := range r.Checks {
		if !strings.Contains(out, "| "+md(c.Title)+" | "+string(c.Status)+" |") {
			t.Errorf("table lacks %s", c.Title)
		}
		for _, e := range c.Evidence {
			if !strings.Contains(out, "- "+md(e)+"\n") {
				t.Errorf("evidence %q missing", e)
			}
		}
	}
}

// Page data is text: it cannot add HTML, links, table cells or new blocks.
func TestMarkdownEscapesPageData(t *testing.T) {
	for in, want := range map[string]string{
		"<script>alert(1)</script>": `\<script\>alert(1)\</script\>`,
		"a | b":                     `a \| b`,
		"[x](javascript:y)":         `\[x\](javascript:y)`,
		"line\n# heading":           `line \# heading`,
		"*bold* _em_ `code` ~s~":    "\\*bold\\* \\_em\\_ \\`code\\` \\~s\\~",
		`&lt; \`:                    `\&lt; \\`,
	} {
		if got := md(in); got != want {
			t.Errorf("md(%q) = %q, want %q", in, got, want)
		}
	}
}
