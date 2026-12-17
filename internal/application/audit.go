// Package application holds the audit use case. It reaches the network only
// through the Fetcher port.
package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// Fetcher retrieves one URL. A transport failure is returned as an error; any HTTP
// response, whatever its status, is returned as a Fetched value.
type Fetcher interface {
	Fetch(ctx context.Context, rawURL string) (domain.Fetched, error)
}

// Renderer loads a URL in a browser that runs scripts and returns the DOM it
// ends up with, serialised as HTML. It is optional: without one the text check
// uses the raw-HTML heuristic (ADR 0004).
type Renderer interface {
	Render(ctx context.Context, rawURL string) ([]byte, error)
}

// CrawlerFetch fetches the page a second time as one crawler: Fetcher sends
// Crawler.UserAgent. The page-access check then reports any difference.
type CrawlerFetch struct {
	Crawler domain.Crawler
	Fetcher Fetcher
}

// ErrInvalidURL is returned when the target is not an absolute http or https URL.
var ErrInvalidURL = errors.New("invalid URL")

// PageError means the page itself could not be fetched, so no check can run.
type PageError struct {
	URL string
	Err error
}

func (e *PageError) Error() string { return fmt.Sprintf("fetching %s: %v", e.URL, e.Err) }
func (e *PageError) Unwrap() error { return e.Err }

// maxSitemaps caps how many sitemaps declared in robots.txt are tried.
const maxSitemaps = 3

// Auditor runs every check against one URL.
type Auditor struct {
	Fetcher  Fetcher
	Renderer Renderer      // optional
	As       *CrawlerFetch // optional
	Tool     string
	Now      func() time.Time
	// Config sets weights, thresholds and which checks run. The zero value
	// means domain.DefaultConfig.
	Config domain.Config
}

func (a Auditor) config() domain.Config {
	if a.Config.Weights == nil {
		return domain.DefaultConfig()
	}
	return a.Config
}

// Audit fetches the page, robots.txt, llms.txt, llms-full.txt and the sitemap,
// and grades them. The links in llms.txt are fetched once llms.txt is read.
func (a Auditor) Audit(ctx context.Context, rawURL string) (domain.Report, error) {
	target, err := parseTarget(rawURL)
	if err != nil {
		return domain.Report{}, err
	}
	now := a.now()
	started := now()
	requested := target.String()

	var page, robots, llms, llmsFull, asCrawler domain.Fetched
	var pageErr, renderErr error
	var rendered []byte
	var wg sync.WaitGroup
	wg.Go(func() { page, pageErr = a.Fetcher.Fetch(ctx, target.String()) })
	if a.Renderer != nil {
		wg.Go(func() { rendered, renderErr = a.Renderer.Render(ctx, target.String()) })
	}
	if a.As != nil {
		wg.Go(func() { asCrawler = fetchSoft(ctx, a.As.Fetcher, target.String()) })
	}
	wg.Go(func() { robots = a.fetchSoft(ctx, resolve(target, "/robots.txt")) })
	wg.Go(func() { llms = a.fetchSoft(ctx, resolve(target, "/llms.txt")) })
	wg.Go(func() { llmsFull = a.fetchSoft(ctx, resolve(target, "/llms-full.txt")) })
	wg.Wait()
	if pageErr != nil {
		return domain.Report{}, &PageError{URL: target.String(), Err: pageErr}
	}

	parsed, err := domain.ParsePage(page.Body)
	if err != nil {
		return domain.Report{}, &PageError{URL: target.String(), Err: err}
	}
	// Robots rules and the llms.txt files belong to the origin the page redirected to.
	if final, err := url.Parse(page.URL); err == nil && final.Host != "" && (final.Host != target.Host || final.Scheme != target.Scheme) {
		target = final
		robots = a.fetchSoft(ctx, resolve(target, "/robots.txt"))
		llms = a.fetchSoft(ctx, resolve(target, "/llms.txt"))
		llmsFull = a.fetchSoft(ctx, resolve(target, "/llms-full.txt"))
	}
	answer, training := domain.RobotsCheck(robots, pathOf(target))
	var sitemaps []domain.Fetched
	var declared bool
	var links []domain.LinkedDoc
	wg.Go(func() { sitemaps, declared = a.fetchSitemaps(ctx, target, robots) })
	wg.Go(func() { links = a.fetchLinks(ctx, domain.LLMsTxtLinks(llms)) })
	wg.Wait()

	cfg := a.config()
	checks := cfg.Apply([]domain.Result{
		a.accessCheck(page, parsed, asCrawler),
		answer,
		training,
		domain.SitemapCheck(sitemaps, declared, page.URL),
		domain.CanonicalCheck(page, parsed),
		a.textCheck(parsed, rendered, renderErr),
		domain.JSONLDCheck(parsed),
		domain.LLMsTxtCheck(domain.LLMsTxt{Index: llms, Full: llmsFull, Links: links}),
		domain.HeadingsCheck(parsed),
		domain.DatesCheck(parsed),
	})
	return domain.Report{
		SchemaVersion: domain.SchemaVersion,
		Tool:          a.Tool,
		URL:           requested,
		FinalURL:      page.URL,
		Score:         domain.Score(checks),
		Checks:        checks,
		Disabled:      cfg.DisabledInOrder(),
		StartedAt:     started.UTC(),
		DurationMS:    now().Sub(started).Milliseconds(),
	}, nil
}

// textCheck compares against the rendered page when a renderer ran.
func (a Auditor) textCheck(raw domain.Page, rendered []byte, renderErr error) domain.Result {
	t := a.config().Thresholds
	if a.Renderer == nil {
		return t.TextCheck(raw)
	}
	if renderErr != nil {
		return t.TextCheckRenderFailed(raw, renderErr.Error())
	}
	page, err := domain.ParseRenderedPage(rendered)
	if err != nil {
		return t.TextCheckRenderFailed(raw, err.Error())
	}
	return t.TextCheckRendered(raw, page)
}

// accessCheck adds the crawler's fetch to the page-access check when one ran.
func (a Auditor) accessCheck(page domain.Fetched, parsed domain.Page, asCrawler domain.Fetched) domain.Result {
	base := domain.PageAccessCheck(page, parsed)
	if a.As == nil {
		return base
	}
	return domain.CrawlerAccess(base, page, parsed, a.As.Crawler, asCrawler)
}

// fetchSoft turns a transport error into a Fetched value, so a check can report it.
func (a Auditor) fetchSoft(ctx context.Context, u string) domain.Fetched {
	return fetchSoft(ctx, a.Fetcher, u)
}

func fetchSoft(ctx context.Context, f Fetcher, u string) domain.Fetched {
	res, err := f.Fetch(ctx, u)
	if err != nil {
		return domain.Fetched{URL: u, Err: err.Error()}
	}
	return res
}

// fetchLinks fetches the first domain.MaxLLMsTxtLinks links of llms.txt in parallel.
func (a Auditor) fetchLinks(ctx context.Context, links []string) []domain.LinkedDoc {
	links = links[:min(len(links), domain.MaxLLMsTxtLinks)]
	docs := make([]domain.LinkedDoc, len(links))
	var wg sync.WaitGroup
	for i, u := range links {
		wg.Go(func() { docs[i] = domain.LinkedDoc{URL: u, Res: a.fetchSoft(ctx, u)} })
	}
	wg.Wait()
	return docs
}

// fetchSitemaps fetches the sitemaps robots.txt declares, or /sitemap.xml when it
// declares none. It stops at the first readable one.
func (a Auditor) fetchSitemaps(ctx context.Context, target *url.URL, robots domain.Fetched) ([]domain.Fetched, bool) {
	var declared []string
	if robots.OK() {
		declared = domain.ParseRobots(string(robots.Body)).Sitemaps
	}
	candidates := declared
	if len(candidates) == 0 {
		candidates = []string{resolve(target, "/sitemap.xml")}
	}
	var out []domain.Fetched
	for _, u := range candidates[:min(len(candidates), maxSitemaps)] {
		res := a.fetchSoft(ctx, u)
		if len(declared) == 0 && res.Err == "" && res.Status == 404 {
			return nil, false
		}
		out = append(out, res)
		if res.OK() {
			break
		}
	}
	return out, len(declared) > 0
}

func parseTarget(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%w: %q is not an absolute http or https URL", ErrInvalidURL, raw)
	}
	u.Fragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u, nil
}

func resolve(base *url.URL, path string) string {
	return (&url.URL{Scheme: base.Scheme, Host: base.Host, Path: path}).String()
}

func pathOf(u *url.URL) string {
	p := u.EscapedPath()
	if u.RawQuery != "" {
		p += "?" + u.RawQuery
	}
	return p
}

// ValidateURL reports whether raw is an absolute http or https URL an audit accepts.
func ValidateURL(raw string) error {
	_, err := parseTarget(raw)
	return err
}
