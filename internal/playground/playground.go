// Package playground is the transport layer of the in-browser playground. It runs
// the same audit use case as the CLI, either on pasted documents served from
// memory or on a live URL fetched through the site's guarded fetch endpoint.
// It does no I/O itself: the browser glue in cmd/playground-wasm supplies the
// round trip to that endpoint.
package playground

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/memfetch"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/application"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/version"
)

// Limits on what a visitor can submit.
const (
	MaxDocumentBytes = 2 << 20
	MaxURLLength     = 2048
	// DefaultPastedURL is where pasted documents are served when no URL is given.
	DefaultPastedURL = "https://example.com/"
)

// PastedInput is a page and, optionally, the robots.txt of its origin.
type PastedInput struct {
	URL    string `json:"url"`
	HTML   string `json:"html"`
	Robots string `json:"robots"`
}

// Result is what the browser receives: a report, or a readable error.
type Result struct {
	Report *domain.Report `json:"report,omitempty"`
	Error  string         `json:"error,omitempty"`
}

// RoundTrip asks the fetch endpoint for one URL and returns its JSON answer.
type RoundTrip func(ctx context.Context, rawURL string) ([]byte, error)

// AuditPasted audits pasted documents. llms.txt and the sitemap are not pasted,
// so those checks report them as missing.
func AuditPasted(ctx context.Context, raw []byte) Result {
	in, err := decodePasted(raw)
	if err != nil {
		return Result{Error: err.Error()}
	}
	base, err := url.Parse(in.URL)
	if err != nil {
		return Result{Error: "the page URL is not valid"}
	}
	site := memfetch.Site{}
	site.Add(base.String(), "text/html; charset=utf-8", in.HTML)
	if strings.TrimSpace(in.Robots) != "" {
		site.Add((&url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/robots.txt"}).String(), "text/plain; charset=utf-8", in.Robots)
	}
	return audit(ctx, site, base.String())
}

// AuditURL audits a live URL through the fetch endpoint.
func AuditURL(ctx context.Context, rawURL string, rt RoundTrip) Result {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return Result{Error: "enter a URL to audit"}
	}
	if len(rawURL) > MaxURLLength {
		return Result{Error: fmt.Sprintf("the URL is longer than %d characters", MaxURLLength)}
	}
	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}
	return audit(ctx, RemoteFetcher{RoundTrip: rt}, rawURL)
}

func audit(ctx context.Context, f application.Fetcher, target string) Result {
	rep, err := application.Auditor{Fetcher: f, Tool: version.Tool(), Now: time.Now}.Audit(ctx, target)
	var pageErr *application.PageError
	switch {
	case errors.Is(err, application.ErrInvalidURL):
		return Result{Error: "enter an absolute http or https URL, such as https://example.com/"}
	case errors.As(err, &pageErr):
		return Result{Error: fmt.Sprintf("could not fetch the page: %v", pageErr.Err)}
	case err != nil:
		return Result{Error: err.Error()}
	}
	return Result{Report: &rep}
}

func decodePasted(raw []byte) (PastedInput, error) {
	if len(raw) > 2*MaxDocumentBytes+MaxURLLength+1024 {
		return PastedInput{}, errors.New("the input is too large")
	}
	var in PastedInput
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return PastedInput{}, fmt.Errorf("the input could not be read: %w", err)
	}
	switch {
	case strings.TrimSpace(in.HTML) == "":
		return PastedInput{}, errors.New("paste the HTML of a page")
	case len(in.HTML) > MaxDocumentBytes:
		return PastedInput{}, fmt.Errorf("the HTML is larger than %d MB", MaxDocumentBytes>>20)
	case len(in.Robots) > MaxDocumentBytes:
		return PastedInput{}, fmt.Errorf("robots.txt is larger than %d MB", MaxDocumentBytes>>20)
	case len(in.URL) > MaxURLLength:
		return PastedInput{}, fmt.Errorf("the URL is longer than %d characters", MaxURLLength)
	}
	in.URL = strings.TrimSpace(in.URL)
	if in.URL == "" {
		in.URL = DefaultPastedURL
	}
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return PastedInput{}, errors.New("the page URL must be an absolute http or https URL")
	}
	u.Fragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	in.URL = u.String()
	return in, nil
}

// RemoteFetcher is the Fetcher adapter for the fetch endpoint. The endpoint
// answers with the response it got, the body base64-encoded, or with an error
// when it refused or could not reach the URL.
type RemoteFetcher struct {
	RoundTrip RoundTrip
}

type remoteAnswer struct {
	URL         string            `json:"url"`
	Status      int               `json:"status"`
	ContentType string            `json:"contentType"`
	Headers     map[string]string `json:"headers"`
	Body        string            `json:"body"`
	Error       string            `json:"error"`
}

// Fetch implements application.Fetcher.
func (r RemoteFetcher) Fetch(ctx context.Context, rawURL string) (domain.Fetched, error) {
	raw, err := r.RoundTrip(ctx, rawURL)
	if err != nil {
		return domain.Fetched{}, err
	}
	var a remoteAnswer
	if err := json.Unmarshal(raw, &a); err != nil {
		return domain.Fetched{}, fmt.Errorf("unreadable answer from the fetch endpoint: %w", err)
	}
	if a.Error != "" {
		return domain.Fetched{}, errors.New(a.Error)
	}
	body, err := base64.StdEncoding.DecodeString(a.Body)
	if err != nil {
		return domain.Fetched{}, fmt.Errorf("unreadable body from the fetch endpoint: %w", err)
	}
	header := map[string]string{}
	for k, v := range a.Headers {
		header[strings.ToLower(k)] = v
	}
	return domain.Fetched{URL: a.URL, Status: a.Status, ContentType: a.ContentType, Header: header, Body: body}, nil
}
