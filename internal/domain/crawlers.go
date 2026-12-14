package domain

import (
	"bytes"
	_ "embed" // the crawler list ships inside the binary
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// Purpose says what a crawler fetches pages for, which decides how blocking it is scored.
type Purpose string

const (
	// PurposeAnswer crawlers fetch pages to answer a user's question or to build the
	// search index an answer engine cites. Blocking them keeps a site out of those answers.
	PurposeAnswer Purpose = "answer"
	// PurposeTraining crawlers collect text for model training. Blocking them is a
	// legitimate choice, so the robots check only warns.
	PurposeTraining Purpose = "training"
)

// Crawler is an AI crawler or fetcher known by its robots.txt product token.
// UserAgent is the User-Agent header it sends, as its operator documents it; it
// is empty for a token that only controls how fetched pages are used and never
// fetches anything itself. Docs is where the operator describes it.
type Crawler struct {
	Token     string  `json:"token"`
	Operator  string  `json:"operator"`
	Purpose   Purpose `json:"purpose"`
	UserAgent string  `json:"user_agent,omitempty"`
	Docs      string  `json:"docs"`
}

// ErrCrawlerList is returned for a crawler list that does not parse or holds an invalid entry.
var ErrCrawlerList = errors.New("invalid crawler list")

//go:embed crawlers.json
var crawlersJSON []byte

var crawlers = mustParseCrawlers(crawlersJSON)

// AnswerCrawlers are the crawlers in crawlers.json with the answer purpose, in file order.
var AnswerCrawlers = byPurpose(crawlers, PurposeAnswer)

// TrainingCrawlers are the crawlers in crawlers.json with the training purpose, in file order.
var TrainingCrawlers = byPurpose(crawlers, PurposeTraining)

// ParseCrawlers reads a crawler list: {"crawlers": [...]}. Unknown keys, a missing
// field, an unknown purpose, a docs value that is not an absolute URL and a token
// listed twice (ignoring case) are all rejected.
func ParseCrawlers(data []byte) ([]Crawler, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var file struct {
		Crawlers []Crawler `json:"crawlers"`
	}
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCrawlerList, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: data after the top-level object", ErrCrawlerList)
	}
	if len(file.Crawlers) == 0 {
		return nil, fmt.Errorf("%w: no crawlers", ErrCrawlerList)
	}
	seen := map[string]bool{}
	for i, c := range file.Crawlers {
		if err := c.validate(); err != nil {
			return nil, fmt.Errorf("%w: crawler %d (%q): %w", ErrCrawlerList, i, c.Token, err)
		}
		key := strings.ToLower(c.Token)
		if seen[key] {
			return nil, fmt.Errorf("%w: %s is listed twice", ErrCrawlerList, c.Token)
		}
		seen[key] = true
	}
	return file.Crawlers, nil
}

func (c Crawler) validate() error {
	switch {
	case strings.TrimSpace(c.Token) == "" || strings.ContainsAny(c.Token, " \t\r\n:"):
		return errors.New("token must be one robots.txt product token")
	case strings.TrimSpace(c.Operator) == "":
		return errors.New("operator is required")
	case c.Purpose != PurposeAnswer && c.Purpose != PurposeTraining:
		return fmt.Errorf("purpose must be %q or %q", PurposeAnswer, PurposeTraining)
	case strings.ContainsAny(c.UserAgent, "\r\n"):
		return errors.New("user_agent must be one line")
	}
	u, err := url.Parse(c.Docs)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "mailto") || (u.Host == "" && u.Opaque == "") {
		return errors.New("docs must be an absolute http, https or mailto URL")
	}
	return nil
}

func mustParseCrawlers(data []byte) []Crawler {
	crawlers, err := ParseCrawlers(data)
	if err != nil {
		panic(err) // the file is embedded at build time; the unit tests load it too
	}
	return crawlers
}

func byPurpose(crawlers []Crawler, p Purpose) []Crawler {
	var out []Crawler
	for _, c := range crawlers {
		if c.Purpose == p {
			out = append(out, c)
		}
	}
	return out
}
