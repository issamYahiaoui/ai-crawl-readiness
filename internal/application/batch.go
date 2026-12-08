package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

// DefaultConcurrency is how many pages AuditMany audits at once by default.
const DefaultConcurrency = 4

// maxChildSitemaps caps how many sitemaps of a sitemap index are read.
const maxChildSitemaps = 10

// ErrSitemap is returned when the sitemap given as a source of pages cannot be used.
var ErrSitemap = errors.New("sitemap")

// AuditMany audits every URL, at most concurrency at a time, and aggregates the
// results in the order given. Requests that pages share, such as robots.txt and
// llms.txt of one origin, are made once. A page that cannot be fetched is listed
// in the report's errors; it does not stop the others.
func (a Auditor) AuditMany(ctx context.Context, urls []string, concurrency int) domain.SiteReport {
	if concurrency < 1 {
		concurrency = DefaultConcurrency
	}
	now := a.now()
	started := now()
	shared := a
	shared.Fetcher = newOnceFetcher(a.Fetcher)

	reports := make([]domain.Report, len(urls))
	errs := make([]error, len(urls))
	slots := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
				reports[i], errs[i] = shared.Audit(ctx, u)
			case <-ctx.Done():
				errs[i] = ctx.Err()
			}
		})
	}
	wg.Wait()

	var pages []domain.Report
	var failures []domain.PageFailure
	for i, u := range urls {
		if errs[i] != nil {
			failures = append(failures, domain.PageFailure{URL: u, Error: errs[i].Error()})
			continue
		}
		pages = append(pages, reports[i])
	}
	site := domain.NewSiteReport(pages, failures)
	site.Tool = a.Tool
	site.StartedAt = started.UTC()
	site.DurationMS = now().Sub(started).Milliseconds()
	return site
}

// SitemapURLs reads the sitemap at rawURL and returns the first limit page URLs it
// lists, without duplicates. A sitemap index is followed one level deep, through
// at most maxChildSitemaps sitemaps.
func (a Auditor) SitemapURLs(ctx context.Context, rawURL string, limit int) ([]string, error) {
	target, err := parseTarget(rawURL)
	if err != nil {
		return nil, err
	}
	sm, err := a.readSitemap(ctx, target.String())
	if err != nil {
		return nil, err
	}
	pages := newURLSet(limit)
	if !sm.Index {
		pages.add(sm.Locs...)
		return pages.result(target.String())
	}
	var childErrs []error
	for _, child := range sm.Locs[:min(len(sm.Locs), maxChildSitemaps)] {
		if pages.full() {
			break
		}
		csm, err := a.readSitemap(ctx, child)
		if err == nil && csm.Index {
			err = fmt.Errorf("%w: %s is a nested sitemap index, which is not followed", ErrSitemap, child)
		}
		if err != nil {
			childErrs = append(childErrs, err)
			continue
		}
		pages.add(csm.Locs...)
	}
	urls, err := pages.result(target.String())
	if err != nil && len(childErrs) > 0 {
		return nil, errors.Join(append([]error{err}, childErrs...)...)
	}
	return urls, err
}

func (a Auditor) readSitemap(ctx context.Context, u string) (domain.Sitemap, error) {
	if _, err := parseTarget(u); err != nil {
		return domain.Sitemap{}, fmt.Errorf("%w: %w", ErrSitemap, err)
	}
	res, err := a.Fetcher.Fetch(ctx, u)
	if err != nil {
		return domain.Sitemap{}, fmt.Errorf("%w: fetching %s: %w", ErrSitemap, u, err)
	}
	if !res.OK() {
		return domain.Sitemap{}, fmt.Errorf("%w: %s answered HTTP %d", ErrSitemap, u, res.Status)
	}
	sm, err := domain.ParseSitemap(res.Body)
	if err != nil {
		return domain.Sitemap{}, fmt.Errorf("%w: %s: %w", ErrSitemap, u, err)
	}
	return sm, nil
}

func (a Auditor) now() func() time.Time {
	if a.Now != nil {
		return a.Now
	}
	return time.Now
}

// urlSet collects distinct absolute http(s) URLs up to a limit.
type urlSet struct {
	limit int
	seen  map[string]bool
	urls  []string
}

func newURLSet(limit int) *urlSet { return &urlSet{limit: limit, seen: map[string]bool{}} }

func (s *urlSet) full() bool { return len(s.urls) >= s.limit }

func (s *urlSet) add(locs ...string) {
	for _, loc := range locs {
		if s.full() {
			return
		}
		u, err := parseTarget(loc)
		if err != nil || s.seen[u.String()] {
			continue
		}
		s.seen[u.String()] = true
		s.urls = append(s.urls, u.String())
	}
}

func (s *urlSet) result(sitemap string) ([]string, error) {
	if len(s.urls) == 0 {
		return nil, fmt.Errorf("%w: %s lists no http or https pages", ErrSitemap, sitemap)
	}
	return s.urls, nil
}

// onceFetcher makes each distinct request once and hands every caller the same
// result, so pages of one origin share robots.txt, llms.txt and the sitemap.
type onceFetcher struct {
	next  Fetcher
	mu    sync.Mutex
	calls map[string]*onceCall
}

type onceCall struct {
	once sync.Once
	res  domain.Fetched
	err  error
}

func newOnceFetcher(next Fetcher) *onceFetcher {
	return &onceFetcher{next: next, calls: map[string]*onceCall{}}
}

func (f *onceFetcher) Fetch(ctx context.Context, u string) (domain.Fetched, error) {
	f.mu.Lock()
	c, ok := f.calls[u]
	if !ok {
		c = &onceCall{}
		f.calls[u] = c
	}
	f.mu.Unlock()
	c.once.Do(func() { c.res, c.err = f.next.Fetch(ctx, u) })
	return c.res, c.err
}
