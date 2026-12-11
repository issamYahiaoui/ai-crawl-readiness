package domain

import (
	"errors"
	"fmt"
	"strings"
)

// minSameText is the share of the default fetch's words a crawler's fetch must
// also contain to count as the same page. Below it, the crawler is served
// different text: a block page, a challenge or a trimmed version.
const minSameText = 0.90

// ErrUnknownCrawler is returned for a token that is in neither crawler list.
var ErrUnknownCrawler = errors.New("unknown crawler")

// ErrNoUserAgent is returned for a token that never fetches pages itself, such
// as Google-Extended, so there is no user agent to send.
var ErrNoUserAgent = errors.New("is a robots.txt token only and never fetches pages")

// FindCrawler looks a crawler up by its robots.txt token, ignoring case, and
// returns it only if it has a user agent to fetch with.
func FindCrawler(token string) (Crawler, error) {
	for _, list := range [][]Crawler{AnswerCrawlers, TrainingCrawlers} {
		for _, c := range list {
			if !strings.EqualFold(c.Token, token) {
				continue
			}
			if c.UserAgent == "" {
				return Crawler{}, fmt.Errorf("%s %w", c.Token, ErrNoUserAgent)
			}
			return c, nil
		}
	}
	return Crawler{}, fmt.Errorf("%w %q; known: %s", ErrUnknownCrawler, token, strings.Join(FetchingCrawlers(), ", "))
}

// FetchingCrawlers lists the tokens of the crawlers that have a user agent.
func FetchingCrawlers() []string {
	var out []string
	for _, list := range [][]Crawler{AnswerCrawlers, TrainingCrawlers} {
		for _, c := range list {
			if c.UserAgent != "" {
				out = append(out, c.Token)
			}
		}
	}
	return out
}

// CrawlerAccess adds to the page-access result what the page looked like when
// fetched with a crawler's user agent. When the crawler is answered differently
// from the default fetch (another status, another final URL, a failed request or
// less than 90% of the text), it says how, and a passing check becomes a warning:
// a CDN or firewall rule can shut a crawler out whatever robots.txt allows.
func CrawlerAccess(base Result, def Fetched, defPage Page, c Crawler, as Fetched) Result {
	r := base
	r.Evidence = append(append([]string{}, base.Evidence...), crawlerEvidence(c, as))
	diffs := crawlerDiffs(def, defPage, as)
	if len(diffs) == 0 {
		r.Evidence = append(r.Evidence, c.Token+" gets the same status and text as the default fetch")
		return r
	}
	r.Evidence = append(r.Evidence, c.Token+" is answered differently: "+strings.Join(diffs, "; "))
	if r.Status == StatusPass {
		r.Status = StatusWarn
		r.Summary = fmt.Sprintf("%s is answered differently from the default fetch (%s)", c.Token, diffs[0])
	}
	return r
}

func crawlerEvidence(c Crawler, as Fetched) string {
	if as.Err != "" {
		return fmt.Sprintf("GET as %s (%s): request failed: %s", c.Token, c.UserAgent, as.Err)
	}
	return fmt.Sprintf("GET as %s (%s): HTTP %d, %s", c.Token, c.UserAgent, as.Status, orNone(as.ContentType))
}

func crawlerDiffs(def Fetched, defPage Page, as Fetched) []string {
	if as.Err != "" {
		return []string{"the request failed"}
	}
	var diffs []string
	if as.Status != def.Status {
		diffs = append(diffs, fmt.Sprintf("HTTP %d instead of %d", as.Status, def.Status))
	}
	if as.URL != def.URL {
		diffs = append(diffs, "redirected to "+as.URL)
	}
	if !def.OK() || !as.OK() || defPage.Words == 0 {
		return diffs
	}
	asPage, err := ParsePage(as.Body)
	if err != nil {
		return append(diffs, "the HTML could not be parsed")
	}
	// Coverage counts the default page's words found in the crawler's page.
	if share, words := Coverage(asPage, defPage); share < minSameText {
		diffs = append(diffs, fmt.Sprintf("%d words, %.0f%% of the default fetch's %d", asPage.Words, share*100, words))
	}
	return diffs
}
