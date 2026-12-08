package domain

import "testing"

func TestNewSiteReport(t *testing.T) {
	r := NewSiteReport([]Report{{Score: 100}, {Score: 68}, {Score: 41}}, nil)
	if r.Score != 70 || r.LowestScore != 41 {
		t.Errorf("score %d, lowest %d; want 70 and 41", r.Score, r.LowestScore)
	}
	if r.Errors == nil || len(r.Errors) != 0 {
		t.Errorf("errors should be an empty list, got %#v", r.Errors)
	}
	if r.SchemaVersion != SchemaVersion {
		t.Errorf("schema version %q", r.SchemaVersion)
	}
}

func TestNewSiteReportWithoutPages(t *testing.T) {
	r := NewSiteReport(nil, []PageFailure{{URL: "https://ex.com/", Error: "timeout"}})
	if r.Score != 0 || r.LowestScore != 0 || r.Pages == nil || len(r.Errors) != 1 {
		t.Errorf("unexpected report %#v", r)
	}
}

func TestNewSiteReportRoundsTheMean(t *testing.T) {
	if got := NewSiteReport([]Report{{Score: 50}, {Score: 51}}, nil).Score; got != 51 {
		t.Errorf("mean of 50 and 51 = %d, want 51 (half rounds up)", got)
	}
}
