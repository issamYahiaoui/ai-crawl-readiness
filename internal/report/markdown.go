package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// markdownEscaper makes page data literal text in GitHub-flavoured Markdown: it
// backslash-escapes the characters that start emphasis, links, code, tables or HTML,
// and flattens line breaks so a value cannot start a new block.
var markdownEscaper = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", `*`, `\*`, `_`, `\_`, `[`, `\[`, `]`, `\]`,
	`<`, `\<`, `>`, `\>`, `|`, `\|`, `&`, `\&`, `~`, `\~`, `#`, `\#`,
	"\r\n", " ", "\n", " ", "\r", " ",
)

func md(s string) string { return markdownEscaper.Replace(s) }

// Markdown writes a page's report as GitHub-flavoured Markdown, for a pull request
// comment or a GitHub Actions job summary: the score, a table of the checks, then
// the evidence of every check.
func Markdown(w io.Writer, r domain.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "## Open Door: %d/100 for %s\n\n", r.Score, md(r.URL))
	if r.FinalURL != "" && r.FinalURL != r.URL {
		fmt.Fprintf(&b, "Redirected to %s.\n\n", md(r.FinalURL))
	}
	pass, warn, fail := r.Counts()
	fmt.Fprintf(&b, "%d pass, %d warn, %d fail. %s\n\n", pass, warn, fail, footnote(r.Tool, r.StartedAt, r.DurationMS))
	writeChecksMarkdown(&b, r, "###")
	return writeTrimmed(w, &b)
}

// SiteMarkdown writes the report of several pages as GitHub-flavoured Markdown: the
// mean score, a table of page scores, the pages that could not be fetched, then each
// page's checks and evidence.
func SiteMarkdown(w io.Writer, s domain.SiteReport) error {
	var b strings.Builder
	total := len(s.Pages) + len(s.Errors)
	fmt.Fprintf(&b, "## Open Door: mean %d/100 over %d of %d pages\n\n", s.Score, len(s.Pages), total)
	if s.Sitemap != "" {
		fmt.Fprintf(&b, "Pages from %s.\n\n", md(s.Sitemap))
	}
	fmt.Fprintf(&b, "Lowest %d, %d not fetched. %s\n\n", s.LowestScore, len(s.Errors), footnote(s.Tool, s.StartedAt, s.DurationMS))
	if len(s.Pages) > 0 {
		b.WriteString("| Score | Page | Pass | Warn | Fail |\n|---:|---|---:|---:|---:|\n")
		for _, p := range s.Pages {
			pass, warn, fail := p.Counts()
			fmt.Fprintf(&b, "| %d | %s | %d | %d | %d |\n", p.Score, md(p.URL), pass, warn, fail)
		}
		b.WriteString("\n")
	}
	if len(s.Errors) > 0 {
		b.WriteString("### Pages not fetched\n\n")
		for _, e := range s.Errors {
			fmt.Fprintf(&b, "- %s: %s\n", md(e.URL), md(e.Error))
		}
		b.WriteString("\n")
	}
	for _, p := range s.Pages {
		fmt.Fprintf(&b, "### %d/100 for %s\n\n", p.Score, md(p.URL))
		writeChecksMarkdown(&b, p, "####")
	}
	return writeTrimmed(w, &b)
}

// writeChecksMarkdown writes the table of checks and then the evidence of each check
// under a heading of the given level.
func writeChecksMarkdown(b *strings.Builder, r domain.Report, heading string) {
	b.WriteString("| Check | Status | Weight | Summary |\n|---|---|---:|---|\n")
	for _, c := range r.Checks {
		fmt.Fprintf(b, "| %s | %s | %d | %s |\n", md(c.Title), c.Status, c.Weight, md(c.Summary))
	}
	if len(r.Disabled) > 0 {
		fmt.Fprintf(b, "\nNot run, disabled by the config file: %s.\n", disabledList(r.Disabled, "`"))
	}
	fmt.Fprintf(b, "\n%s Evidence\n\n", heading)
	for _, c := range r.Checks {
		fmt.Fprintf(b, "**%s** (%s)\n\n", md(c.Title), c.Status)
		if len(c.Evidence) == 0 {
			b.WriteString("- none recorded\n\n")
			continue
		}
		for _, e := range c.Evidence {
			fmt.Fprintf(b, "- %s\n", md(e))
		}
		b.WriteString("\n")
	}
}

func footnote(tool string, started time.Time, durationMS int64) string {
	return fmt.Sprintf("Audited by %s on %s in %d ms.", md(tool), started.UTC().Format("2006-01-02 15:04:05 UTC"), durationMS)
}

// writeTrimmed writes the document with exactly one newline at the end.
func writeTrimmed(w io.Writer, b *strings.Builder) error {
	_, err := io.WriteString(w, strings.TrimRight(b.String(), "\n")+"\n")
	return err
}
