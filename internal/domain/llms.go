package domain

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// MaxLLMsTxtLinks caps how many links of /llms.txt are fetched to see whether they
// resolve. Links past the cap are counted but not fetched.
const MaxLLMsTxtLinks = 10

// maxBrokenEvidence caps how many broken links are named in the evidence.
const maxBrokenEvidence = 5

// LLMsTxt is what was fetched for the llms.txt check: the index file, the optional
// full-text file, and the linked documents that were fetched, in link order.
type LLMsTxt struct {
	Index Fetched
	Full  Fetched
	Links []LinkedDoc
}

// LinkedDoc is one link of /llms.txt, as resolved, and the response it got.
type LinkedDoc struct {
	URL string
	Res Fetched
}

// Broken reports whether the link failed: a transport error or a status that is
// not 2xx after redirects.
func (d LinkedDoc) Broken() bool { return !d.Res.OK() }

// LLMsTxtLinks returns the distinct http and https links of a readable /llms.txt,
// resolved against its URL, in the order they appear. It returns nil when the
// file is missing or is not an llms.txt file.
func LLMsTxtLinks(res Fetched) []string {
	body, ok := llmsTxtBody(res)
	if !ok {
		return nil
	}
	base, err := url.Parse(res.URL)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range markdownLink.FindAllStringSubmatch(body, -1) {
		ref, err := url.Parse(m[1])
		if err != nil {
			continue
		}
		u := base.ResolveReference(ref)
		u.Fragment = ""
		if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || seen[u.String()] {
			continue
		}
		seen[u.String()] = true
		out = append(out, u.String())
	}
	return out
}

// llmsTxtBody returns the trimmed body when res is a plain-text file that starts
// with an H1 title, as the format at llmstxt.org asks.
func llmsTxtBody(res Fetched) (string, bool) {
	if !res.OK() || servedAsHTML(res) {
		return "", false
	}
	body := strings.TrimSpace(string(res.Body))
	first, _, _ := strings.Cut(body, "\n")
	return body, strings.HasPrefix(first, "# ")
}

func servedAsHTML(res Fetched) bool {
	return strings.Contains(strings.ToLower(res.ContentType), "html") ||
		strings.HasPrefix(strings.TrimSpace(string(res.Body)), "<")
}

// LLMsTxtCheck grades /llms.txt against the format at llmstxt.org, whether the
// links it lists resolve, and reports /llms-full.txt when it is there.
func LLMsTxtCheck(in LLMsTxt) Result {
	res := in.Index
	full := fullEvidence(in.Full)
	switch {
	case res.Err != "":
		return newResult(CheckLLMsTxt, StatusWarn, "llms.txt could not be fetched: "+res.Err, full...)
	case !res.OK() && in.Full.OK() && !servedAsHTML(in.Full):
		return newResult(CheckLLMsTxt, StatusWarn,
			fmt.Sprintf("no /llms.txt (HTTP %d), but /llms-full.txt is there", res.Status), full...)
	case !res.OK():
		return newResult(CheckLLMsTxt, StatusFail, fmt.Sprintf("no /llms.txt (HTTP %d)", res.Status), full...)
	}
	evidence := []string{fmt.Sprintf("GET %s: HTTP %d, %s, %d bytes", res.URL, res.Status, orNone(res.ContentType), len(res.Body))}
	if servedAsHTML(res) {
		return newResult(CheckLLMsTxt, StatusWarn, "/llms.txt is served as HTML, probably a soft 404", append(evidence, full...)...)
	}
	body, ok := llmsTxtBody(res)
	if !ok {
		return newResult(CheckLLMsTxt, StatusWarn, "/llms.txt does not start with an H1 title (\"# Name\")", append(evidence, full...)...)
	}
	first, _, _ := strings.Cut(body, "\n")
	links := len(markdownLink.FindAllString(body, -1))
	evidence = append(evidence, "title: "+strings.TrimPrefix(first, "# "), fmt.Sprintf("%d Markdown links", links))
	if links == 0 {
		return newResult(CheckLLMsTxt, StatusWarn, "/llms.txt has a title but links to no pages", append(evidence, full...)...)
	}
	evidence = append(evidence, linkEvidence(in.Links, len(LLMsTxtLinks(res)))...)
	evidence = append(evidence, full...)
	if broken := countBroken(in.Links); broken > 0 {
		return newResult(CheckLLMsTxt, StatusWarn,
			fmt.Sprintf("/llms.txt links to %d of %d checked pages that do not resolve", broken, len(in.Links)), evidence...)
	}
	return newResult(CheckLLMsTxt, StatusPass, fmt.Sprintf("/llms.txt has a title and %d links", links), evidence...)
}

// linkEvidence states how many links were checked and names the broken ones.
func linkEvidence(docs []LinkedDoc, total int) []string {
	if len(docs) == 0 {
		return nil
	}
	checked := fmt.Sprintf("%d links checked", len(docs))
	if total > len(docs) {
		checked = fmt.Sprintf("first %d of %d links checked", len(docs), total)
	}
	broken := countBroken(docs)
	if broken == 0 {
		return []string{checked + ", all resolve"}
	}
	out := []string{fmt.Sprintf("%s, %d do not resolve", checked, broken)}
	for _, d := range docs {
		if !d.Broken() {
			continue
		}
		if len(out) > maxBrokenEvidence {
			out = append(out, fmt.Sprintf("and %d more broken links", broken-maxBrokenEvidence))
			break
		}
		out = append(out, "broken link: "+d.URL+" ("+answer(d.Res)+")")
	}
	return out
}

func countBroken(docs []LinkedDoc) int {
	n := 0
	for _, d := range docs {
		if d.Broken() {
			n++
		}
	}
	return n
}

// fullEvidence describes /llms-full.txt. It is optional, so it adds evidence only.
func fullEvidence(res Fetched) []string {
	switch {
	case res.URL == "" && res.Err == "":
		return nil
	case res.Err != "":
		return []string{"/llms-full.txt could not be fetched: " + res.Err}
	case !res.OK():
		return []string{fmt.Sprintf("no /llms-full.txt (HTTP %d)", res.Status)}
	case servedAsHTML(res):
		return []string{"/llms-full.txt is served as HTML, probably a soft 404"}
	}
	return []string{fmt.Sprintf("/llms-full.txt: HTTP %d, %s, %d bytes", res.Status, orNone(res.ContentType), len(res.Body))}
}

// answer is a short description of a response, for evidence.
func answer(res Fetched) string {
	if res.Err != "" {
		return res.Err
	}
	return fmt.Sprintf("HTTP %d", res.Status)
}

var markdownLink = regexp.MustCompile(`\[[^\]]+\]\(([^)\s]+)\)`)
