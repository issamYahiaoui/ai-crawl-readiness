package report

import (
	_ "embed"
	"html/template"
	"io"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

//go:embed report.html.tmpl
var htmlSource string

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
}).Parse(htmlSource))

type htmlView struct {
	domain.Report
	Pass, Warn, Fail int
}

// HTML writes a single self-contained HTML page: inline CSS, no scripts, no external requests.
func HTML(w io.Writer, r domain.Report) error {
	pass, warn, fail := r.Counts()
	return htmlTemplate.Execute(w, htmlView{Report: r, Pass: pass, Warn: warn, Fail: fail})
}
