package domain

import (
	"math"
	"time"
)

// SiteReport is the outcome of auditing several pages in one run. Pages that could
// not be fetched are listed in Errors and left out of the scores.
type SiteReport struct {
	SchemaVersion string        `json:"schema_version"`
	Tool          string        `json:"tool"`
	Sitemap       string        `json:"sitemap,omitempty"`
	Score         int           `json:"score"`
	LowestScore   int           `json:"lowest_score"`
	Pages         []Report      `json:"pages"`
	Errors        []PageFailure `json:"errors"`
	StartedAt     time.Time     `json:"started_at"`
	DurationMS    int64         `json:"duration_ms"`
}

// PageFailure is a page that could not be audited, with the reason.
type PageFailure struct {
	URL   string `json:"url"`
	Error string `json:"error"`
}

// NewSiteReport aggregates the page reports: Score is the rounded mean of the page
// scores and LowestScore the lowest one. Both are 0 when no page was audited.
func NewSiteReport(pages []Report, failures []PageFailure) SiteReport {
	if pages == nil {
		pages = []Report{}
	}
	if failures == nil {
		failures = []PageFailure{}
	}
	r := SiteReport{SchemaVersion: SchemaVersion, Pages: pages, Errors: failures}
	if len(pages) == 0 {
		return r
	}
	sum, lowest := 0, pages[0].Score
	for _, p := range pages {
		sum += p.Score
		lowest = min(lowest, p.Score)
	}
	r.Score = int(math.Round(float64(sum) / float64(len(pages))))
	r.LowestScore = lowest
	return r
}
