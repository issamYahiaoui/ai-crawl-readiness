package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrInvalidConfig is returned when a Config breaks one of its rules.
var ErrInvalidConfig = errors.New("invalid config")

// Thresholds are the limits the text check grades against. ADR 0004 and ADR 0006
// explain the defaults.
type Thresholds struct {
	MinWordsFail    int     // fewer words in the raw HTML fail
	MinWordsWarn    int     // fewer words in the raw HTML warn
	MinTextShare    float64 // a lower text share warns (without --render)
	MinCoverageFail float64 // a lower share of the rendered text fails (with --render)
	MinCoverageWarn float64 // a lower share of the rendered text warns (with --render)
}

// DefaultThresholds are the limits used when no config changes them.
var DefaultThresholds = Thresholds{
	MinWordsFail:    50,
	MinWordsWarn:    150,
	MinTextShare:    0.25,
	MinCoverageFail: 0.50,
	MinCoverageWarn: 0.90,
}

// Config changes how a report is graded: the weight of each check, the text
// check's thresholds and which checks run. The zero value is not valid; start
// from DefaultConfig.
type Config struct {
	Weights    map[CheckID]int // every check, with its weight
	Thresholds Thresholds
	Disabled   []CheckID // checks left out of the report and the score
	custom     bool      // weights were set, so the checks that run must add up to 100
}

// DefaultConfig grades with the weights of ADR 0003 and runs every check.
func DefaultConfig() Config {
	weights := make(map[CheckID]int, len(definitions))
	for id, def := range definitions {
		weights[id] = def.weight
	}
	return Config{Weights: weights, Thresholds: DefaultThresholds}
}

// WithWeights returns the config with these weights replacing the defaults of the
// checks they name. Once weights are set, the checks that run must add up to 100.
func (c Config) WithWeights(weights map[CheckID]int) Config {
	merged := make(map[CheckID]int, len(c.Weights))
	for id, w := range c.Weights {
		merged[id] = w
	}
	for id, w := range weights {
		merged[id] = w
	}
	c.Weights = merged
	c.custom = c.custom || len(weights) > 0
	return c
}

// Validate reports every rule the config breaks, wrapped in ErrInvalidConfig.
func (c Config) Validate() error {
	var problems []string
	for _, id := range sortedIDs(c.Weights) {
		if _, ok := definitions[id]; !ok {
			problems = append(problems, fmt.Sprintf("weights: unknown check %q", id))
		} else if w := c.Weights[id]; w < 0 || w > 100 {
			problems = append(problems, fmt.Sprintf("weights: %s is %d, not between 0 and 100", id, w))
		}
	}
	for _, id := range c.Disabled {
		if _, ok := definitions[id]; !ok {
			problems = append(problems, fmt.Sprintf("disable: unknown check %q", id))
		}
	}
	running := c.running()
	if len(running) == 0 {
		problems = append(problems, "disable: at least one check must run")
	}
	if sum := c.sum(running); c.custom && len(running) > 0 && sum != 100 {
		problems = append(problems, fmt.Sprintf("weights: the checks that run add up to %d, not 100", sum))
	} else if sum == 0 && len(running) > 0 {
		problems = append(problems, "weights: the checks that run all weigh 0")
	}
	problems = append(problems, c.Thresholds.problems()...)
	if len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalidConfig, strings.Join(problems, "; "))
	}
	return nil
}

func (t Thresholds) problems() []string {
	var out []string
	if t.MinWordsFail < 0 {
		out = append(out, fmt.Sprintf("thresholds: min_words_fail is %d, not 0 or more", t.MinWordsFail))
	}
	if t.MinWordsWarn < t.MinWordsFail {
		out = append(out, fmt.Sprintf("thresholds: min_words_warn (%d) is below min_words_fail (%d)", t.MinWordsWarn, t.MinWordsFail))
	}
	for _, s := range []struct {
		name  string
		value float64
	}{
		{"min_text_share", t.MinTextShare},
		{"min_rendered_coverage_fail", t.MinCoverageFail},
		{"min_rendered_coverage_warn", t.MinCoverageWarn},
	} {
		if s.value < 0 || s.value > 1 {
			out = append(out, fmt.Sprintf("thresholds: %s is %g, not between 0 and 1", s.name, s.value))
		}
	}
	if t.MinCoverageWarn < t.MinCoverageFail {
		out = append(out, fmt.Sprintf("thresholds: min_rendered_coverage_warn (%g) is below min_rendered_coverage_fail (%g)",
			t.MinCoverageWarn, t.MinCoverageFail))
	}
	return out
}

// Runs reports whether the check is part of the report.
func (c Config) Runs(id CheckID) bool { return !slices.Contains(c.Disabled, id) }

// Apply drops the disabled checks and gives the others their configured weight.
func (c Config) Apply(results []Result) []Result {
	out := make([]Result, 0, len(results))
	for _, r := range results {
		if !c.Runs(r.ID) {
			continue
		}
		if w, ok := c.Weights[r.ID]; ok {
			r.Weight = w
		}
		out = append(out, r)
	}
	return out
}

// DisabledInOrder returns the disabled checks in report order, without duplicates.
func (c Config) DisabledInOrder() []CheckID {
	var out []CheckID
	for _, id := range CheckOrder {
		if !c.Runs(id) {
			out = append(out, id)
		}
	}
	return out
}

func (c Config) running() []CheckID {
	var out []CheckID
	for _, id := range CheckOrder {
		if c.Runs(id) {
			out = append(out, id)
		}
	}
	return out
}

func (c Config) sum(ids []CheckID) int {
	total := 0
	for _, id := range ids {
		total += c.Weights[id]
	}
	return total
}

func sortedIDs(m map[CheckID]int) []CheckID {
	ids := make([]CheckID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
