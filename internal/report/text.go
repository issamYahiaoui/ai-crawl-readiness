// Package report renders an audit report as terminal text, JSON or a
// self-contained HTML page.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiGreen = "\033[32m"
	ansiAmber = "\033[33m"
	ansiRed   = "\033[31m"
)

// Text writes a readable terminal report. color adds ANSI colours.
func Text(w io.Writer, r domain.Report, color bool) error {
	paint := painter(color)
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", paint(ansiBold, "Open Door"), r.URL)
	if r.FinalURL != "" && r.FinalURL != r.URL {
		fmt.Fprintf(&b, "%s\n", paint(ansiDim, "  redirected to "+r.FinalURL))
	}
	b.WriteString("\n")
	for _, c := range r.Checks {
		label := fmt.Sprintf("%-4s", strings.ToUpper(string(c.Status)))
		fmt.Fprintf(&b, "%s  %-34s %s\n", paint(statusColor(c.Status), label), c.Title, paint(ansiDim, fmt.Sprintf("(weight %d)", c.Weight)))
		fmt.Fprintf(&b, "      %s\n", c.Summary)
		for _, e := range c.Evidence {
			fmt.Fprintf(&b, "      %s\n", paint(ansiDim, "· "+e))
		}
	}
	if len(r.Disabled) > 0 {
		fmt.Fprintf(&b, "%s\n", paint(ansiDim, "\nNot run, disabled by the config file: "+disabledList(r.Disabled, "")))
	}
	pass, warn, fail := r.Counts()
	fmt.Fprintf(&b, "\n%s %s   %d pass, %d warn, %d fail   %s\n",
		paint(ansiBold, "Score"), paint(ansiBold+scoreColor(r.Score), fmt.Sprintf("%d/100", r.Score)),
		pass, warn, fail, paint(ansiDim, fmt.Sprintf("in %d ms", r.DurationMS)))
	_, err := io.WriteString(w, b.String())
	return err
}

// maxURLColumn caps the width the page URLs are padded to in the site summary.
const maxURLColumn = 60

// SiteText writes the report of several pages for a terminal: one line per page
// with its score, the checks that did not pass, the pages that could not be
// fetched, and the mean score. The JSON and HTML reports carry the evidence.
func SiteText(w io.Writer, s domain.SiteReport, color bool) error {
	paint := painter(color)
	var b strings.Builder
	total := len(s.Pages) + len(s.Errors)
	fmt.Fprintf(&b, "%s %d pages", paint(ansiBold, "Open Door"), total)
	if s.Sitemap != "" {
		fmt.Fprintf(&b, " from %s", s.Sitemap)
	}
	b.WriteString("\n\n")
	width := 0
	for _, p := range s.Pages {
		width = max(width, min(len(p.URL), maxURLColumn))
	}
	for _, p := range s.Pages {
		pass, warn, fail := p.Counts()
		fmt.Fprintf(&b, "%s  %-*s  %s\n", paint(ansiBold+scoreColor(p.Score), fmt.Sprintf("%3d", p.Score)), width, p.URL,
			paint(ansiDim, fmt.Sprintf("%d pass, %d warn, %d fail", pass, warn, fail)))
		for _, c := range p.Checks {
			if c.Status != domain.StatusPass {
				label := fmt.Sprintf("%-4s", strings.ToUpper(string(c.Status)))
				fmt.Fprintf(&b, "     %s  %s: %s\n", paint(statusColor(c.Status), label), c.Title, c.Summary)
			}
		}
	}
	for _, e := range s.Errors {
		fmt.Fprintf(&b, "%s  %s\n     %s\n", paint(ansiRed, "ERR"), e.URL, e.Error)
	}
	fmt.Fprintf(&b, "\n%s %s   lowest %d   %d audited, %d not fetched   %s\n",
		paint(ansiBold, "Mean score"), paint(ansiBold+scoreColor(s.Score), fmt.Sprintf("%d/100", s.Score)),
		s.LowestScore, len(s.Pages), len(s.Errors), paint(ansiDim, fmt.Sprintf("in %d ms", s.DurationMS)))
	_, err := io.WriteString(w, b.String())
	return err
}

func painter(color bool) func(code, s string) string {
	return func(code, s string) string {
		if !color {
			return s
		}
		return code + s + ansiReset
	}
}

// JSON writes a report, of one page or of several, as indented JSON.
func JSON(w io.Writer, r any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func statusColor(s domain.Status) string {
	switch s {
	case domain.StatusPass:
		return ansiGreen
	case domain.StatusWarn:
		return ansiAmber
	default:
		return ansiRed
	}
}

func scoreColor(score int) string {
	switch {
	case score >= 80:
		return ansiGreen
	case score >= 50:
		return ansiAmber
	default:
		return ansiRed
	}
}

// disabledList joins check IDs with commas, each wrapped in quote.
func disabledList(ids []domain.CheckID, quote string) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = quote + string(id) + quote
	}
	return strings.Join(parts, ", ")
}
