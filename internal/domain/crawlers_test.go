package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestEmbeddedCrawlerListLoads(t *testing.T) {
	crawlers, err := ParseCrawlers(crawlersJSON)
	if err != nil {
		t.Fatalf("crawlers.json: %v", err)
	}
	if got, want := len(AnswerCrawlers)+len(TrainingCrawlers), len(crawlers); got != want {
		t.Fatalf("split into %d crawlers, file holds %d", got, want)
	}
	for _, c := range AnswerCrawlers {
		if c.Purpose != PurposeAnswer {
			t.Errorf("%s is in AnswerCrawlers with purpose %q", c.Token, c.Purpose)
		}
	}
	for _, c := range TrainingCrawlers {
		if c.Purpose != PurposeTraining {
			t.Errorf("%s is in TrainingCrawlers with purpose %q", c.Token, c.Purpose)
		}
	}
	for _, c := range crawlers {
		if c.Docs == "" || c.Operator == "" {
			t.Errorf("%s: operator and docs are required", c.Token)
		}
	}
	if AnswerCrawlers[0].Token != "OAI-SearchBot" || TrainingCrawlers[0].Token != "GPTBot" {
		t.Errorf("file order is not kept: %s, %s", AnswerCrawlers[0].Token, TrainingCrawlers[0].Token)
	}
}

func TestParseCrawlersRejectsBadLists(t *testing.T) {
	entry := func(fields string) string {
		return `{"crawlers": [{"token": "ExampleBot", "operator": "Example", "purpose": "answer", ` +
			`"docs": "https://example.com/bot"` + fields + `}]}`
	}
	cases := []struct{ name, data, want string }{
		{"not JSON", `{"crawlers": [`, "unexpected EOF"},
		{"unknown key", entry(`, "colour": "red"`), `unknown field "colour"`},
		{"unknown top-level key", `{"crawlers": [], "version": 2}`, `unknown field "version"`},
		{"empty", `{"crawlers": []}`, "no crawlers"},
		{"trailing data", entry("") + ` {}`, "data after"},
		{"bad purpose", strings.Replace(entry(""), `"answer"`, `"search"`, 1), "purpose must be"},
		{"no operator", strings.Replace(entry(""), `"Example"`, `""`, 1), "operator is required"},
		{"token with a space", strings.Replace(entry(""), `"ExampleBot"`, `"Example Bot"`, 1), "token must be"},
		{"relative docs", strings.Replace(entry(""), `https://example.com/bot`, `/bot`, 1), "docs must be"},
		{"docs on ftp", strings.Replace(entry(""), `https://`, `ftp://`, 1), "docs must be"},
		{"two-line user agent", entry(`, "user_agent": "ExampleBot/1.0\nX-Injected: 1"`), "one line"},
		{"duplicate token", `{"crawlers": [` +
			`{"token": "ExampleBot", "operator": "A", "purpose": "answer", "docs": "https://a.example/"},` +
			`{"token": "examplebot", "operator": "B", "purpose": "training", "docs": "https://b.example/"}]}`,
			"listed twice"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseCrawlers([]byte(tc.data))
			if !errors.Is(err, ErrCrawlerList) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want ErrCrawlerList containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestParseCrawlersAcceptsAMailtoContact(t *testing.T) {
	data := `{"crawlers": [{"token": "ExampleBot", "operator": "Example", "purpose": "training", ` +
		`"user_agent": "ExampleBot/1.0", "docs": "mailto:bot@example.com"}]}`
	got, err := ParseCrawlers([]byte(data))
	if err != nil || len(got) != 1 || got[0].UserAgent != "ExampleBot/1.0" {
		t.Fatalf("ParseCrawlers = %+v, %v", got, err)
	}
}
