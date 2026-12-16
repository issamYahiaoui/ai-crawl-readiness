package domain

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// LinkRel is the relation of a <link> element or Link header entry a check reads.
type LinkRel string

// The relations the canonical check reads.
const (
	RelCanonical LinkRel = "canonical"
	RelAlternate LinkRel = "alternate"
)

// Link is a canonical link, or an alternate link with an hreflang.
type Link struct {
	Rel      LinkRel
	Href     string
	Hreflang string // set only on alternates
	Header   bool   // from the HTTP Link header rather than the HTML
}

// maxAlternatesShown caps the hreflang lines in the evidence.
const maxAlternatesShown = 8

// hreflangTag accepts a language (ISO 639), an optional script and an optional
// region (ISO 3166-1 alpha-2 or UN M.49), or x-default.
var hreflangTag = regexp.MustCompile(`(?i)^(?:x-default|[a-z]{2,3}(?:-[a-z]{4})?(?:-(?:[a-z]{2}|\d{3}))?)$`)

// linkOf keeps the links the canonical check reads: canonical, and alternate
// with an hreflang. rel is a space-separated, case-insensitive list.
func linkOf(rel, href, hreflang string) (Link, bool) {
	href = strings.TrimSpace(href)
	if href == "" {
		return Link{}, false
	}
	for _, r := range strings.Fields(strings.ToLower(rel)) {
		switch {
		case r == string(RelCanonical):
			return Link{Rel: RelCanonical, Href: href}, true
		case r == string(RelAlternate) && strings.TrimSpace(hreflang) != "":
			return Link{Rel: RelAlternate, Href: href, Hreflang: strings.TrimSpace(hreflang)}, true
		}
	}
	return Link{}, false
}

// ParseLinkHeader reads the canonical and hreflang entries of an HTTP Link header
// (RFC 8288), for example `<https://a.example/>; rel="canonical"`.
func ParseLinkHeader(value string) []Link {
	var out []Link
	for _, entry := range splitLinkHeader(value) {
		start, end := strings.Index(entry, "<"), strings.Index(entry, ">")
		if start != 0 || end < 0 {
			continue
		}
		params := map[string]string{}
		for _, part := range strings.Split(entry[end+1:], ";") {
			k, v, ok := strings.Cut(part, "=")
			if ok {
				params[strings.ToLower(strings.TrimSpace(k))] = strings.Trim(strings.TrimSpace(v), `"`)
			}
		}
		if l, ok := linkOf(params["rel"], entry[1:end], params["hreflang"]); ok {
			l.Header = true
			out = append(out, l)
		}
	}
	return out
}

// splitLinkHeader splits on commas outside <...> and quotes.
func splitLinkHeader(value string) []string {
	var out []string
	var inURL, inQuote bool
	start := 0
	for i, r := range value {
		switch {
		case r == '<' && !inQuote:
			inURL = true
		case r == '>' && !inQuote:
			inURL = false
		case r == '"' && !inURL:
			inQuote = !inQuote
		case r == ',' && !inURL && !inQuote:
			out = append(out, strings.TrimSpace(value[start:i]))
			start = i + 1
		}
	}
	return append(out, strings.TrimSpace(value[start:]))
}

// CanonicalCheck grades the page's canonical URL and its hreflang alternates.
// A canonical that points to another URL means crawlers index that URL instead.
func CanonicalCheck(res Fetched, page Page) Result {
	pageURL, err := url.Parse(res.URL)
	if err != nil {
		return newResult(CheckCanonical, StatusWarn, "the page URL could not be parsed")
	}
	base := pageURL
	if page.BaseHref != "" {
		if b, err := pageURL.Parse(page.BaseHref); err == nil {
			base = b
		}
	}
	links := append(ParseLinkHeader(res.Header["link"]), page.Links...)
	c := canonicalReading{page: normalizeURL(pageURL)}
	for _, l := range links {
		u := base
		if l.Header {
			u = pageURL
		}
		c.add(l, u)
	}
	return c.result()
}

type canonicalReading struct {
	page       string
	canonicals []string // normalised, unique
	invalid    []string
	alternates []Link // Href normalised
	badTags    []string
	evidence   []string
}

func (c *canonicalReading) add(l Link, base *url.URL) {
	source := "HTML"
	if l.Header {
		source = "Link header"
	}
	abs, ok := resolveHTTP(base, l.Href)
	switch l.Rel {
	case RelCanonical:
		if !ok {
			c.invalid = append(c.invalid, l.Href)
			c.evidence = append(c.evidence, fmt.Sprintf("canonical (%s): %q is not an http or https URL", source, l.Href))
			return
		}
		c.evidence = append(c.evidence, fmt.Sprintf("canonical (%s): %s", source, abs))
		c.canonicals = uniq(append(c.canonicals, abs))
	case RelAlternate:
		if !hreflangTag.MatchString(l.Hreflang) {
			c.badTags = append(c.badTags, l.Hreflang)
		}
		if ok {
			c.alternates = append(c.alternates, Link{Rel: RelAlternate, Href: abs, Hreflang: l.Hreflang})
		}
	}
}

func (c *canonicalReading) result() Result {
	evidence := slices.Concat(c.evidence, c.alternateEvidence())
	result := func(s Status, summary string) Result { return newResult(CheckCanonical, s, summary, evidence...) }
	switch {
	case len(c.canonicals) > 1:
		return result(StatusWarn, fmt.Sprintf("%d different canonical URLs: crawlers may ignore all of them", len(c.canonicals)))
	case len(c.canonicals) == 0 && len(c.invalid) > 0:
		return result(StatusWarn, "the canonical URL is not a valid http or https URL")
	case len(c.canonicals) == 1 && c.canonicals[0] != c.page:
		return result(StatusWarn, "the canonical URL points to another page: crawlers index "+c.canonicals[0]+" instead")
	case len(c.badTags) > 0:
		return result(StatusWarn, fmt.Sprintf("invalid hreflang value %q: crawlers ignore that alternate", c.badTags[0]))
	case len(c.alternates) > 0 && !c.selfReferenced():
		return result(StatusWarn, fmt.Sprintf("%d hreflang alternates, but none points back to this page", len(c.alternates)))
	case len(c.canonicals) == 0:
		evidence = append(evidence, `no <link rel="canonical"> in the HTML head and no canonical in the Link header`)
		return result(StatusWarn, "no canonical URL declared: crawlers pick which URL variant to index")
	case len(c.alternates) > 0:
		return result(StatusPass, fmt.Sprintf("the page is its own canonical and lists %d hreflang alternates", len(c.alternates)))
	}
	return result(StatusPass, "the page declares itself as the canonical URL")
}

func (c *canonicalReading) selfReferenced() bool {
	for _, a := range c.alternates {
		if a.Href == c.page {
			return true
		}
	}
	return false
}

func (c *canonicalReading) alternateEvidence() []string {
	var out []string
	for _, a := range firstN(c.alternates, maxAlternatesShown) {
		out = append(out, fmt.Sprintf("hreflang %s: %s", a.Hreflang, a.Href))
	}
	if extra := len(c.alternates) - maxAlternatesShown; extra > 0 {
		out = append(out, fmt.Sprintf("and %d more hreflang alternates", extra))
	}
	for _, t := range firstN(uniq(c.badTags), 3) {
		out = append(out, fmt.Sprintf("hreflang %q is not a language code or x-default", t))
	}
	return out
}

// resolveHTTP resolves href against base and returns it normalised, if it is http or https.
func resolveHTTP(base *url.URL, href string) (string, bool) {
	u, err := base.Parse(href)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	return normalizeURL(u), true
}

// normalizeURL lower-cases the scheme and host, drops a default port and the
// fragment, and gives an empty path "/". The path and query are kept as they are:
// "/a" and "/a/" are different URLs to a crawler.
func normalizeURL(u *url.URL) string {
	n := *u
	n.Scheme = strings.ToLower(n.Scheme)
	n.Host = strings.ToLower(n.Host)
	if port := n.Port(); (n.Scheme == "http" && port == "80") || (n.Scheme == "https" && port == "443") {
		n.Host = n.Hostname()
	}
	n.Fragment, n.RawFragment = "", ""
	if n.Path == "" && n.RawPath == "" {
		n.Path = "/"
	}
	return n.String()
}
