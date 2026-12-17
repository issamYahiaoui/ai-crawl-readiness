package configfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func TestLoadValidFile(t *testing.T) {
	cfg, err := Load(filepath.Join("..", "..", "..", "testdata", "config", "docs-site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Weights[domain.CheckTextWithoutJS] != 30 || cfg.Weights[domain.CheckLLMsTxt] != 10 {
		t.Errorf("weights %v", cfg.Weights)
	}
	if cfg.Weights[domain.CheckRobotsAnswer] != 25 {
		t.Errorf("a weight the file does not set keeps its default, got %d", cfg.Weights[domain.CheckRobotsAnswer])
	}
	if cfg.Thresholds.MinWordsWarn != 100 || cfg.Thresholds.MinWordsFail != domain.DefaultThresholds.MinWordsFail {
		t.Errorf("thresholds %+v", cfg.Thresholds)
	}
	if cfg.Runs(domain.CheckVisibleDates) || !cfg.Runs(domain.CheckLLMsTxt) {
		t.Errorf("disabled %v", cfg.Disabled)
	}
}

func TestParseEmptyObjectIsTheDefault(t *testing.T) {
	cfg, err := Parse(strings.NewReader("{}\n"))
	if err != nil {
		t.Fatal(err)
	}
	def := domain.DefaultConfig()
	if cfg.Thresholds != def.Thresholds || len(cfg.Disabled) != 0 {
		t.Errorf("got %+v", cfg)
	}
	for id, w := range def.Weights {
		if cfg.Weights[id] != w {
			t.Errorf("%s: %d, want %d", id, cfg.Weights[id], w)
		}
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]struct{ json, want string }{
		"unknown top-level key":    {`{"weight": {}}`, `unknown field "weight"`},
		"unknown threshold key":    {`{"thresholds": {"min_words": 10}}`, `unknown field "min_words"`},
		"unknown check in weights": {`{"weights": {"speed": 100}}`, `unknown check "speed"`},
		"weights not adding to 100": {`{"weights": {"text-without-js": 40}}`,
			"the checks that run add up to 115, not 100"},
		"wrong type":         {`{"weights": {"sitemap": "10"}}`, "cannot unmarshal string"},
		"trailing data":      {`{} {}`, "unexpected data after the JSON object"},
		"not JSON":           {`weights: 10`, "invalid character"},
		"unknown disable ID": {`{"disable": ["robots"]}`, `disable: unknown check "robots"`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(c.json))
			if !errors.Is(err, domain.ErrInvalidConfig) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
}

func TestParseRejectsAHugeFile(t *testing.T) {
	_, err := Parse(strings.NewReader(`{"disable": [` + strings.Repeat(" ", maxSize) + `]}`))
	if !errors.Is(err, domain.ErrInvalidConfig) {
		t.Fatalf("got %v", err)
	}
}

func TestLoadNamesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "crawl-ready.json")
	if err := os.WriteFile(path, []byte(`{"bogus": 1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("got %v", err)
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}
