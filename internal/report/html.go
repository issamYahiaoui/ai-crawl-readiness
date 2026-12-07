package report

import (
	_ "embed"
	"html/template"
	"io"
	"regexp"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

//go:embed report.html.tmpl
var htmlSource string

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

var htmlTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"band": func(score int) string {
		switch {
		case score >= 80:
			return "pass"
		case score >= 50:
			return "warn"
		default:
			return "fail"
		}
	},
	// A state is a shape and a word; the class names the shape.
	"state": func(s domain.Status) string {
		if s == domain.StatusPass {
			return "ok"
		}
		return string(s)
	},
}).Parse(htmlSource))

type htmlView struct {
	domain.Report
	Pass, Warn, Fail int
	CSS              template.CSS
	JS               template.JS
}

// HTML writes a single self-contained HTML page: inline CSS and script, no external requests.
func HTML(w io.Writer, r domain.Report) error {
	pass, warn, fail := r.Counts()
	return htmlTemplate.Execute(w, htmlView{
		Report: r, Pass: pass, Warn: warn, Fail: fail,
		// Both come from files embedded at build time, never from the audited page.
		CSS: template.CSS(fontFaces.ReplaceAllString(inkCSS, "") + siteCSS), //nolint:gosec // trusted embedded file
		JS:  template.JS(inkJS),                                             //nolint:gosec // trusted embedded file
	})
}
