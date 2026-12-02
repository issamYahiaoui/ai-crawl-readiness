package domain

import (
	"fmt"
	"strings"
	"unicode"
)

// Thresholds for the rendered comparison. ADR 0006 explains them.
const (
	minCoverageFail = 0.50
	minCoverageWarn = 0.90
)

// Coverage is the share of the rendered page's words that are also in the raw
// HTML, counted as a multiset: a word the rendered page shows three times must
// appear three times in the raw HTML to be fully covered. It also returns the
// number of words in the rendered page. A rendered page with no words is fully
// covered.
func Coverage(raw, rendered Page) (share float64, renderedWords int) {
	have := map[string]int{}
	for _, w := range tokens(raw.Text) {
		have[w]++
	}
	words := tokens(rendered.Text)
	if len(words) == 0 {
		return 1, 0
	}
	matched := 0
	for _, w := range words {
		if have[w] > 0 {
			have[w]--
			matched++
		}
	}
	return float64(matched) / float64(len(words)), len(words)
}

// tokens lower-cases text and splits it into words of letters and digits.
func tokens(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// TextCheckRendered grades the text check against the page as a browser renders
// it. The measured coverage replaces the script-share heuristic of TextCheck; the
// word-count thresholds on the raw HTML still apply.
func TextCheckRendered(raw, rendered Page) Result {
	share, words := Coverage(raw, rendered)
	evidence := TextCheck(raw).Evidence
	evidence = append(evidence,
		fmt.Sprintf("rendered page: %d words; %.0f%% of them are in the raw HTML", words, share*100))
	pct := share * 100
	switch {
	case share < minCoverageFail:
		return newResult(CheckTextWithoutJS, StatusFail, fmt.Sprintf("%.0f%% of the rendered text is in the raw HTML: crawlers without JavaScript miss most of the page", pct), evidence...)
	case raw.Words < minWordsFail:
		return newResult(CheckTextWithoutJS, StatusFail, fmt.Sprintf("only %d words without JavaScript: crawlers see an empty shell", raw.Words), evidence...)
	case share < minCoverageWarn:
		return newResult(CheckTextWithoutJS, StatusWarn, fmt.Sprintf("%.0f%% of the rendered text is in the raw HTML: some content needs JavaScript", pct), evidence...)
	case raw.Words < minWordsWarn:
		return newResult(CheckTextWithoutJS, StatusWarn, fmt.Sprintf("%d words without JavaScript: thin for an answer engine", raw.Words), evidence...)
	}
	return newResult(CheckTextWithoutJS, StatusPass, fmt.Sprintf("%d words readable without JavaScript, %.0f%% of the rendered text", raw.Words, pct), evidence...)
}

// TextCheckRenderFailed is TextCheck with a note that the rendered comparison was
// asked for but could not run.
func TextCheckRenderFailed(raw Page, reason string) Result {
	r := TextCheck(raw)
	r.Evidence = append(r.Evidence, "rendered comparison unavailable: "+reason)
	return r
}
