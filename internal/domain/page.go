package domain

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Page is what a crawler that does not run JavaScript can read in an HTML document.
type Page struct {
	Text        string   // visible text, whitespace collapsed
	Words       int      // words in Text
	ScriptBytes int      // bytes inside <script> elements, JSON-LD excluded
	JSONLD      []string // raw bodies of application/ld+json scripts
	Headings    []Heading
	TimeTexts   []string // visible text of <time> elements
	MetaDates   []string // dates in meta tags (article:published_time and the like)
	MetaRobots  string   // content of <meta name="robots">, lower-cased
	EmptyRoots  []string // ids of empty single-page-app mount points
	BaseHref    string   // href of <base> in <head>, if any
	Links       []Link   // canonical and alternate <link> elements in <head>
	Lang        string   // lang attribute of <html>, as written

	rendered bool // parsed from a rendered DOM: <noscript> is not shown
}

// Heading is an h1 to h6 element and its text.
type Heading struct {
	Level int
	Text  string
}

var appRootIDs = map[string]bool{"root": true, "app": true, "__next": true, "__nuxt": true, "svelte": true}

var dateMetaKeys = map[string]bool{
	"article:published_time": true, "article:modified_time": true, "og:updated_time": true,
	"datepublished": true, "datemodified": true, "date": true, "dc.date": true, "last-modified": true,
}

// ParsePage parses HTML the way a crawler without JavaScript sees it: scripting is
// off, so <noscript> content counts as visible text.
func ParsePage(body []byte) (Page, error) {
	return parse(body, false)
}

// ParseRenderedPage parses the DOM a browser serialised after running scripts.
// Scripting is on, so <noscript> content is not counted.
func ParseRenderedPage(body []byte) (Page, error) {
	return parse(body, true)
}

func parse(body []byte, rendered bool) (Page, error) {
	doc, err := html.ParseWithOptions(bytes.NewReader(body), html.ParseOptionEnableScripting(rendered))
	if err != nil {
		return Page{}, err
	}
	p := Page{rendered: rendered}
	var text strings.Builder
	p.walk(doc, &text)
	p.Text = strings.Join(strings.Fields(text.String()), " ")
	p.Words = len(strings.Fields(p.Text))
	p.rendered = false
	return p, nil
}

func (p *Page) walk(n *html.Node, text *strings.Builder) {
	if n.Type == html.TextNode {
		text.WriteString(n.Data)
		text.WriteByte(' ')
		return
	}
	if n.Type == html.ElementNode && p.element(n) {
		return
	}
	for c := range n.ChildNodes() {
		p.walk(c, text)
	}
	if n.Type == html.ElementNode && isBlock(n.DataAtom) {
		text.WriteByte(' ')
	}
}

// element records what n contributes and reports whether its subtree is not visible text.
func (p *Page) element(n *html.Node) (skip bool) {
	switch n.DataAtom {
	case atom.Html:
		p.Lang = strings.TrimSpace(attr(n, "lang"))
	case atom.Script:
		body := rawText(n)
		if strings.EqualFold(strings.TrimSpace(attr(n, "type")), "application/ld+json") {
			p.JSONLD = append(p.JSONLD, body)
		} else {
			p.ScriptBytes += len(body)
		}
		return true
	case atom.Meta:
		p.meta(n)
		return true
	case atom.Noscript:
		if p.rendered {
			return true
		}
	case atom.Style, atom.Template, atom.Svg, atom.Title, atom.Head:
		if n.DataAtom == atom.Head {
			p.head(n)
		}
		return true
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		p.Headings = append(p.Headings, Heading{Level: int(n.Data[1] - '0'), Text: collapse(innerText(n))})
	case atom.Time:
		if t := collapse(innerText(n)); t != "" {
			p.TimeTexts = append(p.TimeTexts, t)
		}
	}
	if _, hidden := attrOK(n, "hidden"); hidden {
		return true
	}
	if id := attr(n, "id"); appRootIDs[id] && collapse(innerText(n)) == "" {
		p.EmptyRoots = append(p.EmptyRoots, id)
	}
	return false
}

// head records the <head> children: canonical and alternate links count only here.
func (p *Page) head(n *html.Node) {
	for c := range n.ChildNodes() {
		if c.Type != html.ElementNode {
			continue
		}
		switch c.DataAtom {
		case atom.Link:
			if l, ok := linkOf(attr(c, "rel"), attr(c, "href"), attr(c, "hreflang")); ok {
				p.Links = append(p.Links, l)
			}
		case atom.Base:
			if href, ok := attrOK(c, "href"); ok && p.BaseHref == "" {
				p.BaseHref = strings.TrimSpace(href)
			}
		default:
			p.element(c)
		}
	}
}

func (p *Page) meta(n *html.Node) {
	name := strings.ToLower(attr(n, "name"))
	if name == "" {
		name = strings.ToLower(attr(n, "property"))
	}
	if name == "" {
		name = strings.ToLower(attr(n, "itemprop"))
	}
	content := strings.TrimSpace(attr(n, "content"))
	switch {
	case name == "robots":
		p.MetaRobots = strings.ToLower(content)
	case dateMetaKeys[name] && content != "":
		p.MetaDates = append(p.MetaDates, name+"="+content)
	}
}

func isBlock(a atom.Atom) bool {
	switch a {
	case atom.P, atom.Div, atom.Li, atom.Br, atom.Section, atom.Article, atom.Header, atom.Footer,
		atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Td, atom.Th, atom.Tr, atom.Nav, atom.Main:
		return true
	}
	return false
}

func innerText(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data)
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// rawText is the unmodified text inside a raw-text element such as <script>.
func rawText(n *html.Node) string {
	var b strings.Builder
	for c := range n.ChildNodes() {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return b.String()
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func attr(n *html.Node, key string) string {
	v, _ := attrOK(n, key)
	return v
}

func attrOK(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && strings.EqualFold(a.Key, key) {
			return a.Val, true
		}
	}
	return "", false
}
