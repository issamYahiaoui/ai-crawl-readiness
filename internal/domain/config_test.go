package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestDefaultConfigIsValidAndMatchesTheDefinitions(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := cfg.sum(CheckOrder); got != 100 {
		t.Errorf("default weights add up to %d", got)
	}
}

func TestConfigValidate(t *testing.T) {
	cases := map[string]struct {
		cfg  func() Config
		want string // empty: valid
	}{
		"weights add up to 100": {func() Config {
			return DefaultConfig().WithWeights(map[CheckID]int{CheckTextWithoutJS: 30, CheckRobotsAnswer: 20})
		}, ""},
		"weights do not add up to 100": {func() Config {
			return DefaultConfig().WithWeights(map[CheckID]int{CheckTextWithoutJS: 30})
		}, "the checks that run add up to 105, not 100"},
		"disabled check's weight moved elsewhere": {func() Config {
			c := DefaultConfig().WithWeights(map[CheckID]int{CheckLLMsTxt: 0, CheckJSONLD: 10})
			c.Disabled = []CheckID{CheckLLMsTxt}
			return c
		}, ""},
		"disabled without weights is normalised": {func() Config {
			c := DefaultConfig()
			c.Disabled = []CheckID{CheckLLMsTxt, CheckVisibleDates}
			return c
		}, ""},
		"weights must count only checks that run": {func() Config {
			c := DefaultConfig().WithWeights(map[CheckID]int{CheckSitemap: 10})
			c.Disabled = []CheckID{CheckLLMsTxt}
			return c
		}, "add up to 95, not 100"},
		"unknown weight": {func() Config {
			return DefaultConfig().WithWeights(map[CheckID]int{"speed": 5})
		}, `unknown check "speed"`},
		"negative weight": {func() Config {
			return DefaultConfig().WithWeights(map[CheckID]int{CheckSitemap: -5, CheckTextWithoutJS: 40})
		}, "sitemap is -5"},
		"unknown disabled check": {func() Config {
			c := DefaultConfig()
			c.Disabled = []CheckID{"speed"}
			return c
		}, `disable: unknown check "speed"`},
		"every check disabled": {func() Config {
			c := DefaultConfig()
			c.Disabled = append([]CheckID(nil), CheckOrder...)
			return c
		}, "at least one check must run"},
		"words out of order": {func() Config {
			c := DefaultConfig()
			c.Thresholds.MinWordsWarn = 10
			return c
		}, "min_words_warn (10) is below min_words_fail (50)"},
		"share out of range": {func() Config {
			c := DefaultConfig()
			c.Thresholds.MinTextShare = 25
			return c
		}, "min_text_share is 25, not between 0 and 1"},
		"coverage out of order": {func() Config {
			c := DefaultConfig()
			c.Thresholds.MinCoverageFail = 0.95
			return c
		}, "min_rendered_coverage_warn (0.9) is below min_rendered_coverage_fail (0.95)"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := c.cfg().Validate()
			if c.want == "" {
				if err != nil {
					t.Fatalf("want valid, got %v", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
}

func TestConfigApplyReweightsAndDropsDisabledChecks(t *testing.T) {
	cfg := DefaultConfig().WithWeights(map[CheckID]int{CheckTextWithoutJS: 30, CheckLLMsTxt: 0})
	cfg.Disabled = []CheckID{CheckLLMsTxt}
	got := cfg.Apply([]Result{
		newResult(CheckTextWithoutJS, StatusPass, "ok"),
		newResult(CheckLLMsTxt, StatusFail, "missing"),
		newResult(CheckSitemap, StatusFail, "missing"),
	})
	if len(got) != 2 || got[0].ID != CheckTextWithoutJS || got[0].Weight != 30 || got[1].Weight != 10 {
		t.Fatalf("got %+v", got)
	}
	if Score(got) != 75 {
		t.Errorf("score %d, want 75", Score(got))
	}
	if d := cfg.DisabledInOrder(); len(d) != 1 || d[0] != CheckLLMsTxt {
		t.Errorf("disabled %v", d)
	}
}

func TestThresholdsChangeTheTextCheck(t *testing.T) {
	page := Page{Text: strings.Repeat("word ", 100), Words: 100}
	if got := TextCheck(page).Status; got != StatusWarn {
		t.Fatalf("default: %s, want warn", got)
	}
	lenient := DefaultThresholds
	lenient.MinWordsWarn = 80
	if got := lenient.TextCheck(page).Status; got != StatusPass {
		t.Errorf("min_words_warn 80: %s, want pass", got)
	}
	strict := DefaultThresholds
	strict.MinWordsFail, strict.MinWordsWarn = 120, 300
	if got := strict.TextCheck(page).Status; got != StatusFail {
		t.Errorf("min_words_fail 120: %s, want fail", got)
	}
	rendered := Page{Text: strings.Repeat("word ", 100) + strings.Repeat("more ", 25)}
	if got := TextCheckRendered(page, rendered).Status; got != StatusWarn {
		t.Errorf("rendered default: %s, want warn", got)
	}
	loose := lenient
	loose.MinCoverageWarn = 0.75
	if got := loose.TextCheckRendered(page, rendered).Status; got != StatusPass {
		t.Errorf("rendered with coverage 0.75: %s, want pass", got)
	}
}
