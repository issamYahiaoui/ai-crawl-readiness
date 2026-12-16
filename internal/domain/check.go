// Package domain holds the checks, their evidence and the score. It does no I/O.
package domain

// Status is the outcome of one check.
type Status string

// The three outcomes a check can have.
const (
	StatusPass Status = "pass"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

// credit is the share of a check's weight that a status earns.
func (s Status) credit() float64 {
	switch s {
	case StatusPass:
		return 1
	case StatusWarn:
		return 0.5
	default:
		return 0
	}
}

// CheckID names a check. IDs are stable: reports and the Action refer to them.
type CheckID string

// The checks, in report order.
const (
	CheckPageAccess       CheckID = "page-access"
	CheckRobotsAnswer     CheckID = "robots-answer-engines"
	CheckRobotsTraining   CheckID = "robots-training"
	CheckSitemap          CheckID = "sitemap"
	CheckCanonical        CheckID = "canonical"
	CheckTextWithoutJS    CheckID = "text-without-js"
	CheckJSONLD           CheckID = "json-ld"
	CheckLLMsTxt          CheckID = "llms-txt"
	CheckQuestionHeadings CheckID = "question-headings"
	CheckVisibleDates     CheckID = "visible-dates"
)

// Result is the outcome of one check with the evidence behind it.
type Result struct {
	ID       CheckID  `json:"id"`
	Title    string   `json:"title"`
	Status   Status   `json:"status"`
	Weight   int      `json:"weight"`
	Summary  string   `json:"summary"`
	Evidence []string `json:"evidence"`
}

func newResult(id CheckID, status Status, summary string, evidence ...string) Result {
	def := definitionOf(id)
	if evidence == nil {
		evidence = []string{}
	}
	return Result{ID: id, Title: def.title, Weight: def.weight, Status: status, Summary: summary, Evidence: evidence}
}
