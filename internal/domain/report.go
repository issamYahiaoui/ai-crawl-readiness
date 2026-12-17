package domain

import "time"

// SchemaVersion is the version of the JSON report.
const SchemaVersion = "1"

// Report is the full outcome of auditing one URL.
type Report struct {
	SchemaVersion string    `json:"schema_version"`
	Tool          string    `json:"tool"`
	URL           string    `json:"url"`
	FinalURL      string    `json:"final_url"`
	Score         int       `json:"score"`
	Checks        []Result  `json:"checks"`
	Disabled      []CheckID `json:"disabled_checks,omitempty"` // left out by a config file
	StartedAt     time.Time `json:"started_at"`
	DurationMS    int64     `json:"duration_ms"`
}

// Counts returns how many checks passed, warned and failed.
func (r Report) Counts() (pass, warn, fail int) {
	for _, c := range r.Checks {
		switch c.Status {
		case StatusPass:
			pass++
		case StatusWarn:
			warn++
		default:
			fail++
		}
	}
	return pass, warn, fail
}
