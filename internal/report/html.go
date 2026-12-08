package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"regexp"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

var (
	//go:embed parts.html.tmpl
	partsSource string
	//go:embed report.html.tmpl
	reportSource string
	//go:embed site.html.tmpl
	siteSource string
)

// The site's stylesheets and script, inlined so the report looks and behaves like the
// site's pages and still needs nothing outside the file. These are copies of the files
// in site/; a test keeps them identical.
var (
	//go:embed style/ink.css
	inkCSS string
	//go:embed style/site.css
	siteCSS string
	//go:embed style/ink.js
	inkJS string
)

// fontFaces matches the @font-face rules, which point at font files next to the
// site's pages. The report drops them and uses the system fonts instead of loading files.
var fontFaces = regexp.MustCompile(`(?m)^@font-face[^\n]*\n`)

func band(score int) string {
	switch {
	case score >= 80:
		return "pass"
	case score >= 50:
		return "warn"
	default:
		return "fail"
	}
}

// state names the shape of a state; a state is a shape and a word.
func state(s domain.Status) string {
	if s == domain.StatusPass {
		return "ok"
	}
	return string(s)
}

var funcs = template.FuncMap{
	"band":      band,
	"state":     state,
	"bandState": func(score int) string { return state(domain.Status(band(score))) },
}

var (
	reportTemplate = page("report", reportSource)
	siteTemplate   = page("site", siteSource)
)

// page parses a page and then the shared parts. Parsed second, the parts file's
// whitespace between definitions does not replace the page's body.
func page(name, source string) *template.Template {
	return template.Must(template.Must(template.New(name).Funcs(funcs).Parse(source)).Parse(partsSource))
}

// pageView is one page's report as the "checks" block shows it.
type pageView struct {
	Report           domain.Report
	Anchor, Caption  string
	Pass, Warn, Fail int
}

func newPageView(r domain.Report, anchor, caption string) pageView {
	pass, warn, fail := r.Counts()
	return pageView{Report: r, Anchor: anchor, Caption: caption, Pass: pass, Warn: warn, Fail: fail}
}

type assets struct {
	CSS template.CSS
	JS  template.JS
}

func inlineAssets() assets {
	return assets{
		// Both come from files embedded at build time, never from the audited page.
		CSS: template.CSS(fontFaces.ReplaceAllString(inkCSS, "") + siteCSS), //nolint:gosec // trusted embedded file
		JS:  template.JS(inkJS),                                             //nolint:gosec // trusted embedded file
	}
}

type reportView struct {
	domain.Report
	assets
	Page             pageView
	Pass, Warn, Fail int
}

// HTML writes a single self-contained HTML page: inline CSS and script, no external requests.
func HTML(w io.Writer, r domain.Report) error {
	page := newPageView(r, "", "Checks")
	return reportTemplate.Execute(w, reportView{Report: r, assets: inlineAssets(), Page: page, Pass: page.Pass, Warn: page.Warn, Fail: page.Fail})
}

type siteView struct {
	assets
	Site  domain.SiteReport
	Pages []pageView
	Total int
}

// SiteHTML writes the report of several pages as one self-contained HTML page: a
// table of page scores, then every page's checks.
func SiteHTML(w io.Writer, s domain.SiteReport) error {
	pages := make([]pageView, len(s.Pages))
	for i, p := range s.Pages {
		pages[i] = newPageView(p, fmt.Sprintf("page-%d", i+1), "Checks")
	}
	return siteTemplate.Execute(w, siteView{assets: inlineAssets(), Site: s, Pages: pages, Total: len(s.Pages) + len(s.Errors)})
}
