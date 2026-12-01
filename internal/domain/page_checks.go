package domain

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Thresholds for the text check. ADR 0004 explains them.
const (
	minWordsFail = 50
	minWordsWarn = 150
	minTextShare = 0.25
)

// PageAccessCheck grades whether the page itself can be fetched and indexed.
func PageAccessCheck(res Fetched, page Page) Result {
	evidence := []string{fmt.Sprintf("GET %s: HTTP %d, %s", res.URL, res.Status, orNone(res.ContentType))}
	if !res.OK() {
		return newResult(CheckPageAccess, StatusFail, fmt.Sprintf("the page returned HTTP %d", res.Status), evidence...)
	}
	if !strings.Contains(strings.ToLower(res.ContentType), "html") {
		return newResult(CheckPageAccess, StatusFail, "the page is not served as HTML", evidence...)
	}
	directives := page.MetaRobots
	if tag := res.Header["x-robots-tag"]; tag != "" {
		evidence = append(evidence, "X-Robots-Tag: "+tag)
		directives += "," + strings.ToLower(tag)
	}
	if page.MetaRobots != "" {
		evidence = append(evidence, "meta robots: "+page.MetaRobots)
	}
	has := func(d string) bool { return slices.Contains(splitDirectives(directives), d) }
	switch {
	case has("noindex") || has("none"):
		return newResult(CheckPageAccess, StatusFail, "the page asks not to be indexed (noindex)", evidence...)
	case has("nosnippet") || has("noai"):
		return newResult(CheckPageAccess, StatusWarn, "the page limits snippets or AI use (nosnippet or noai)", evidence...)
	}
	return newResult(CheckPageAccess, StatusPass, "the page is served as HTML and may be indexed", evidence...)
}

func splitDirectives(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
	for i, p := range parts {
		// X-Robots-Tag may be scoped to a crawler: "googlebot: noindex".
		if _, after, ok := strings.Cut(p, ":"); ok {
			parts[i] = after
		}
	}
	return parts
}

// TextShare is the share of text-like bytes a crawler can read without running
// scripts: visible text over visible text plus inline script bytes.
func TextShare(page Page) float64 {
	text := len(page.Text)
	if text+page.ScriptBytes == 0 {
		return 0
	}
	return float64(text) / float64(text+page.ScriptBytes)
}

// TextCheck grades how much of the page's text is in the raw HTML.
func TextCheck(page Page) Result {
	share := TextShare(page)
	evidence := []string{
		fmt.Sprintf("%d words of visible text in the raw HTML", page.Words),
		fmt.Sprintf("%d bytes of visible text, %d bytes of inline script", len(page.Text), page.ScriptBytes),
		fmt.Sprintf("text share: %.0f%%", share*100),
	}
	for _, id := range page.EmptyRoots {
		evidence = append(evidence, fmt.Sprintf("empty app mount point #%s: content is rendered by JavaScript", id))
	}
	switch {
	case page.Words < minWordsFail:
		return newResult(CheckTextWithoutJS, StatusFail, fmt.Sprintf("only %d words without JavaScript: crawlers see an empty shell", page.Words), evidence...)
	case page.Words < minWordsWarn:
		return newResult(CheckTextWithoutJS, StatusWarn, fmt.Sprintf("%d words without JavaScript: thin for an answer engine", page.Words), evidence...)
	case share < minTextShare:
		return newResult(CheckTextWithoutJS, StatusWarn, fmt.Sprintf("%.0f%% text share: most of the payload is script", share*100), evidence...)
	}
	return newResult(CheckTextWithoutJS, StatusPass, fmt.Sprintf("%d words readable without JavaScript (%.0f%% text share)", page.Words, share*100), evidence...)
}

// JSONLDCheck grades the page's JSON-LD blocks.
func JSONLDCheck(page Page) Result {
	if len(page.JSONLD) == 0 {
		return newResult(CheckJSONLD, StatusFail, "no JSON-LD blocks found")
	}
	var evidence, types []string
	for i, raw := range page.JSONLD {
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			evidence = append(evidence, fmt.Sprintf("block %d: invalid JSON: %v", i+1, err))
			continue
		}
		found := jsonLDTypes(v)
		evidence = append(evidence, fmt.Sprintf("block %d: @type %s", i+1, orNone(strings.Join(found, ", "))))
		types = append(types, found...)
	}
	if len(types) == 0 {
		return newResult(CheckJSONLD, StatusWarn, "JSON-LD present but no valid block declares a @type", evidence...)
	}
	return newResult(CheckJSONLD, StatusPass, "JSON-LD types: "+strings.Join(uniq(types), ", "), evidence...)
}

func jsonLDTypes(v any) []string {
	var out []string
	switch t := v.(type) {
	case []any:
		for _, item := range t {
			out = append(out, jsonLDTypes(item)...)
		}
	case map[string]any:
		switch typ := t["@type"].(type) {
		case string:
			out = append(out, typ)
		case []any:
			for _, x := range typ {
				if s, ok := x.(string); ok {
					out = append(out, s)
				}
			}
		}
		if graph, ok := t["@graph"]; ok {
			out = append(out, jsonLDTypes(graph)...)
		}
	}
	return out
}

// LLMsTxtCheck grades /llms.txt against the format at llmstxt.org.
func LLMsTxtCheck(res Fetched) Result {
	switch {
	case res.Err != "":
		return newResult(CheckLLMsTxt, StatusWarn, "llms.txt could not be fetched: "+res.Err)
	case !res.OK():
		return newResult(CheckLLMsTxt, StatusFail, fmt.Sprintf("no /llms.txt (HTTP %d)", res.Status))
	}
	body := strings.TrimSpace(string(res.Body))
	evidence := []string{fmt.Sprintf("GET %s: HTTP %d, %s, %d bytes", res.URL, res.Status, orNone(res.ContentType), len(res.Body))}
	if strings.Contains(strings.ToLower(res.ContentType), "html") || strings.HasPrefix(body, "<") {
		return newResult(CheckLLMsTxt, StatusWarn, "/llms.txt is served as HTML, probably a soft 404", evidence...)
	}
	first, _, _ := strings.Cut(body, "\n")
	if !strings.HasPrefix(first, "# ") {
		return newResult(CheckLLMsTxt, StatusWarn, "/llms.txt does not start with an H1 title (\"# Name\")", evidence...)
	}
	links := len(markdownLink.FindAllString(body, -1))
	evidence = append(evidence, fmt.Sprintf("title: %s", strings.TrimPrefix(first, "# ")), fmt.Sprintf("%d Markdown links", links))
	if links == 0 {
		return newResult(CheckLLMsTxt, StatusWarn, "/llms.txt has a title but links to no pages", evidence...)
	}
	return newResult(CheckLLMsTxt, StatusPass, fmt.Sprintf("/llms.txt has a title and %d links", links), evidence...)
}

var markdownLink = regexp.MustCompile(`\[[^\]]+\]\([^)\s]+\)`)

var questionWords = map[string]bool{
	"what": true, "how": true, "why": true, "when": true, "where": true, "who": true, "which": true,
	"can": true, "does": true, "do": true, "is": true, "are": true, "should": true, "will": true,
}

// IsQuestion reports whether a heading reads as a question (English only).
func IsQuestion(text string) bool {
	text = strings.TrimSpace(text)
	if strings.HasSuffix(text, "?") {
		return true
	}
	first, _, _ := strings.Cut(strings.ToLower(text), " ")
	return questionWords[strings.Trim(first, ",.:;")]
}

// HeadingsCheck grades whether headings are phrased as the questions people ask.
func HeadingsCheck(page Page) Result {
	if len(page.Headings) == 0 {
		return newResult(CheckQuestionHeadings, StatusFail, "the page has no headings")
	}
	var questions []string
	for _, h := range page.Headings {
		if IsQuestion(h.Text) {
			questions = append(questions, fmt.Sprintf("h%d: %s", h.Level, h.Text))
		}
	}
	if len(questions) == 0 {
		return newResult(CheckQuestionHeadings, StatusWarn, fmt.Sprintf("%d headings, none phrased as a question", len(page.Headings)),
			fmt.Sprintf("h%d: %s", page.Headings[0].Level, page.Headings[0].Text))
	}
	return newResult(CheckQuestionHeadings, StatusPass, fmt.Sprintf("%d of %d headings are questions", len(questions), len(page.Headings)), firstN(questions, 5)...)
}

var visibleDate = regexp.MustCompile(`(?i)\b(?:(?:19|20)\d{2}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12]\d|3[01])` +
	`|(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.? \d{1,2},? (?:19|20)\d{2}` +
	`|\d{1,2} (?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\.? (?:19|20)\d{2})\b`)

var jsonLDDate = regexp.MustCompile(`"(date(?:Published|Modified))"\s*:\s*"([^"]+)"`)

// DatesCheck grades whether a reader, and so a crawler, can see when the page was written.
func DatesCheck(page Page) Result {
	visible := append([]string{}, page.TimeTexts...)
	visible = append(visible, visibleDate.FindAllString(page.Text, 3)...)
	machine := append([]string{}, page.MetaDates...)
	for _, raw := range page.JSONLD {
		for _, m := range jsonLDDate.FindAllStringSubmatch(raw, 2) {
			machine = append(machine, "JSON-LD "+m[1]+"="+m[2])
		}
	}
	var evidence []string
	for _, d := range firstN(uniq(visible), 3) {
		evidence = append(evidence, "visible: "+d)
	}
	for _, d := range firstN(machine, 3) {
		evidence = append(evidence, "metadata: "+d)
	}
	switch {
	case len(visible) > 0:
		return newResult(CheckVisibleDates, StatusPass, "a date is visible on the page", evidence...)
	case len(machine) > 0:
		return newResult(CheckVisibleDates, StatusWarn, "a date is in the metadata only, not in the visible text", evidence...)
	}
	return newResult(CheckVisibleDates, StatusFail, "no date found on the page or in its metadata")
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func firstN(in []string, n int) []string {
	if len(in) > n {
		return in[:n]
	}
	return in
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
