// Package configfile reads a crawl-ready.json file into a domain.Config. Unknown
// keys are rejected, so a typo cannot silently leave the defaults in place.
package configfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// maxSize caps how much of the file is read; a real config is a few hundred bytes.
const maxSize = 64 << 10

// file is the JSON shape of the config. Every field is optional.
type file struct {
	Weights    map[domain.CheckID]int `json:"weights"`
	Thresholds *thresholds            `json:"thresholds"`
	Disable    []domain.CheckID       `json:"disable"`
}

type thresholds struct {
	MinWordsFail    *int     `json:"min_words_fail"`
	MinWordsWarn    *int     `json:"min_words_warn"`
	MinTextShare    *float64 `json:"min_text_share"`
	MinCoverageFail *float64 `json:"min_rendered_coverage_fail"`
	MinCoverageWarn *float64 `json:"min_rendered_coverage_warn"`
}

// Load reads and validates the config file at path.
func Load(path string) (domain.Config, error) {
	f, err := os.Open(path) //nolint:gosec // the user names the config file
	if err != nil {
		return domain.Config{}, err
	}
	defer func() { _ = f.Close() }()
	cfg, err := Parse(f)
	if err != nil {
		return domain.Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Parse reads a config from r, applies it over the defaults and validates it.
func Parse(r io.Reader) (domain.Config, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxSize+1))
	if err != nil {
		return domain.Config{}, err
	}
	if len(data) > maxSize {
		return domain.Config{}, fmt.Errorf("%w: the file is larger than %d bytes", domain.ErrInvalidConfig, maxSize)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var raw file
	if err := dec.Decode(&raw); err != nil {
		return domain.Config{}, fmt.Errorf("%w: %w", domain.ErrInvalidConfig, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return domain.Config{}, fmt.Errorf("%w: unexpected data after the JSON object", domain.ErrInvalidConfig)
	}
	cfg := domain.DefaultConfig().WithWeights(raw.Weights)
	cfg.Disabled = raw.Disable
	if raw.Thresholds != nil {
		cfg.Thresholds = raw.Thresholds.over(cfg.Thresholds)
	}
	if err := cfg.Validate(); err != nil {
		return domain.Config{}, err
	}
	return cfg, nil
}

// over returns base with the thresholds the file sets.
func (t thresholds) over(base domain.Thresholds) domain.Thresholds {
	set(&base.MinWordsFail, t.MinWordsFail)
	set(&base.MinWordsWarn, t.MinWordsWarn)
	set(&base.MinTextShare, t.MinTextShare)
	set(&base.MinCoverageFail, t.MinCoverageFail)
	set(&base.MinCoverageWarn, t.MinCoverageWarn)
	return base
}

func set[T any](dst *T, v *T) {
	if v != nil {
		*dst = *v
	}
}
