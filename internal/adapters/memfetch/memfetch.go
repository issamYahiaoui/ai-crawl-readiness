// Package memfetch is an in-memory adapter for the application's Fetcher port. It
// serves a fixed set of documents and answers 404 for everything else, so an audit
// can run on pasted HTML and robots.txt without touching the network.
package memfetch

import (
	"context"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// Site maps absolute URLs to the responses served for them.
type Site map[string]domain.Fetched

// Add serves body at rawURL with status 200 and the given content type.
func (s Site) Add(rawURL, contentType, body string) {
	s[rawURL] = domain.Fetched{
		URL:         rawURL,
		Status:      200,
		ContentType: contentType,
		Header:      map[string]string{},
		Body:        []byte(body),
	}
}

// Fetch returns the stored response, or a 404 when there is none.
func (s Site) Fetch(_ context.Context, rawURL string) (domain.Fetched, error) {
	if res, ok := s[rawURL]; ok {
		return res, nil
	}
	return domain.Fetched{
		URL:         rawURL,
		Status:      404,
		ContentType: "text/plain; charset=utf-8",
		Header:      map[string]string{},
		Body:        []byte("not found"),
	}, nil
}
