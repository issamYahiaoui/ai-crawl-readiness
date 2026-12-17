// Package cli is the transport layer: it parses flags, runs one audit and maps the
// result to output and an exit code.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/chrome"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/configfile"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/httpfetch"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/application"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/report"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/version"
)

// Exit codes.
const (
	ExitOK         = 0
	ExitBelowScore = 1
	ExitUsage      = 2
	ExitFetch      = 3
)

const usage = `crawl-ready checks whether AI crawlers and answer engines can read a page.

Usage:
  crawl-ready [flags] <url>
  crawl-ready [flags] <url> <url>...
  crawl-ready [flags] --sitemap <sitemap url> [--limit N] [<url>...]

With one URL the report covers that page. With several, or with --sitemap, every
page is audited (--concurrency at a time) and the report gives each page's score
and the mean; --min-score then applies to the mean.

--config reads a JSON file that changes the weights, the text check's
thresholds and which checks run; the README documents its keys.

Exit codes: 0 ok, 1 score below --min-score, 2 usage error or invalid config,
3 a page or the sitemap could not be fetched.

Flags:
`

type options struct {
	format       string
	jsonPath     string
	htmlPath     string
	markdownPath string
	minScore     int
	timeout      time.Duration
	userAgent    string
	as           string
	allowPrivate bool
	render       bool
	chromePath   string
	noColor      bool
	showVersion  bool
	sitemap      string
	limit        int
	concurrency  int
	configPath   string
}

// Limits of the multi-page flags.
const (
	defaultLimit   = 10
	maxLimit       = 500
	maxConcurrency = 16
)

// Env is what the CLI needs from the process.
type Env struct {
	Stdout, Stderr io.Writer
	Color          bool // stdout is a terminal
	// NewFetcher builds the fetcher; tests swap it. Nil means the HTTP adapter.
	NewFetcher func(httpfetch.Options) application.Fetcher
}

// Run executes the command and returns the exit code.
func Run(ctx context.Context, args []string, env Env) int {
	opts, targets, err := parse(args, env.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return ExitOK
	}
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %v\nRun crawl-ready -h for usage.\n", err)
		return ExitUsage
	}
	if opts.showVersion {
		_, _ = fmt.Fprintln(env.Stdout, version.Tool())
		return ExitOK
	}
	auditor, code := newAuditor(opts, env)
	if code != ExitOK {
		return code
	}
	if opts.sitemap == "" && len(targets) == 1 {
		return runOne(ctx, auditor, targets[0], opts, env)
	}
	return runMany(ctx, auditor, targets, opts, env)
}

func newAuditor(opts options, env Env) (application.Auditor, int) {
	newFetcher := env.NewFetcher
	if newFetcher == nil {
		newFetcher = func(o httpfetch.Options) application.Fetcher { return httpfetch.New(o) }
	}
	auditor := application.Auditor{
		Fetcher: newFetcher(httpfetch.Options{UserAgent: opts.userAgent, Timeout: opts.timeout, AllowPrivate: opts.allowPrivate}),
		Tool:    version.Tool(),
	}
	if opts.configPath != "" {
		cfg, err := configfile.Load(opts.configPath)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: --config: %v\n", err)
			return auditor, ExitUsage
		}
		auditor.Config = cfg
	}
	if opts.as != "" {
		crawler, err := domain.FindCrawler(opts.as)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: --as: %v\n", err)
			return auditor, ExitUsage
		}
		auditor.As = &application.CrawlerFetch{
			Crawler: crawler,
			Fetcher: newFetcher(httpfetch.Options{UserAgent: crawler.UserAgent, Timeout: opts.timeout, AllowPrivate: opts.allowPrivate}),
		}
	}
	if opts.render {
		path, err := chrome.Find(opts.chromePath)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: --render: %v\n", err)
			return auditor, ExitUsage
		}
		auditor.Renderer = chrome.New(chrome.Options{Path: path, Timeout: 2 * opts.timeout, AllowPrivate: opts.allowPrivate})
	}
	return auditor, ExitOK
}

func runOne(ctx context.Context, auditor application.Auditor, target string, opts options, env Env) int {
	rep, err := auditor.Audit(ctx, target)
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %v\n", err)
		if errors.Is(err, application.ErrInvalidURL) {
			return ExitUsage
		}
		return ExitFetch
	}
	out := renderers{
		text: func(w io.Writer, color bool) error { return report.Text(w, rep, color) },
		json: func(w io.Writer) error { return report.JSON(w, rep) },
		html: func(w io.Writer) error { return report.HTML(w, rep) },
		md:   func(w io.Writer) error { return report.Markdown(w, rep) },
	}
	if err := write(out, opts, env); err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: writing report: %v\n", err)
		return ExitUsage
	}
	return checkScore(rep.Score, "score", opts.minScore, env)
}

func runMany(ctx context.Context, auditor application.Auditor, targets []string, opts options, env Env) int {
	for _, t := range targets {
		if err := application.ValidateURL(t); err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %v\n", err)
			return ExitUsage
		}
	}
	if opts.sitemap != "" {
		listed, err := auditor.SitemapURLs(ctx, opts.sitemap, opts.limit)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %v\n", err)
			if errors.Is(err, application.ErrInvalidURL) {
				return ExitUsage
			}
			return ExitFetch
		}
		targets = append(targets, listed...)
	}
	site := auditor.AuditMany(ctx, dedupe(targets), opts.concurrency)
	site.Sitemap = opts.sitemap
	out := renderers{
		text: func(w io.Writer, color bool) error { return report.SiteText(w, site, color) },
		json: func(w io.Writer) error { return report.JSON(w, site) },
		html: func(w io.Writer) error { return report.SiteHTML(w, site) },
		md:   func(w io.Writer) error { return report.SiteMarkdown(w, site) },
	}
	if err := write(out, opts, env); err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: writing report: %v\n", err)
		return ExitUsage
	}
	if len(site.Errors) > 0 {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %d of %d pages could not be fetched\n", len(site.Errors), len(site.Errors)+len(site.Pages))
		return ExitFetch
	}
	return checkScore(site.Score, "mean score", opts.minScore, env)
}

func checkScore(score int, what string, minScore int, env Env) int {
	if score < minScore {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %s %d is below the minimum of %d\n", what, score, minScore)
		return ExitBelowScore
	}
	return ExitOK
}

// dedupe drops repeated URLs and keeps the first occurrence of each.
func dedupe(urls []string) []string {
	seen := map[string]bool{}
	out := urls[:0:0]
	for _, u := range urls {
		if !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	return out
}

func parse(args []string, stderr io.Writer) (options, []string, error) {
	var o options
	fs := flag.NewFlagSet("crawl-ready", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	fs.StringVar(&o.format, "format", "text", "report on stdout: text, json, html or markdown")
	fs.StringVar(&o.jsonPath, "json", "", "also write the JSON report to this file")
	fs.StringVar(&o.htmlPath, "html", "", "also write the HTML report to this file")
	fs.StringVar(&o.markdownPath, "markdown", "", "also write the Markdown report to this file")
	fs.IntVar(&o.minScore, "min-score", 0, "exit with code 1 when the score is below this (0 to 100)")
	fs.DurationVar(&o.timeout, "timeout", httpfetch.DefaultTimeout, "timeout per request")
	fs.StringVar(&o.userAgent, "user-agent", version.UserAgent(), "User-Agent header to send")
	fs.StringVar(&o.as, "as", "", "also fetch the page with this crawler's user agent, such as GPTBot, and report any difference")
	fs.BoolVar(&o.allowPrivate, "allow-private", false, "allow private and loopback addresses (local testing only)")
	fs.BoolVar(&o.render, "render", false, "also render the page in a local headless Chrome and measure how much of its text is in the raw HTML")
	fs.StringVar(&o.chromePath, "chrome", "", "Chrome or Chromium executable for --render (default: $CHROME_PATH, then PATH)")
	fs.BoolVar(&o.noColor, "no-color", false, "disable colours in the text report")
	fs.BoolVar(&o.showVersion, "version", false, "print the version and exit")
	fs.StringVar(&o.sitemap, "sitemap", "", "also audit the pages this sitemap lists (a sitemap index is followed one level)")
	fs.IntVar(&o.limit, "limit", defaultLimit, fmt.Sprintf("audit at most this many pages from --sitemap (1 to %d)", maxLimit))
	fs.IntVar(&o.concurrency, "concurrency", application.DefaultConcurrency, fmt.Sprintf("pages audited at once when there are several (1 to %d)", maxConcurrency))
	fs.StringVar(&o.configPath, "config", "", "read weights, thresholds and disabled checks from this JSON file, such as crawl-ready.json")
	if err := fs.Parse(reorder(args)); err != nil {
		return o, nil, err
	}
	if o.showVersion {
		return o, nil, nil
	}
	if err := validate(o, fs.NArg()); err != nil {
		return o, nil, err
	}
	return o, fs.Args(), nil
}

// reorder moves flags before positional arguments, so "crawl-ready URL --format json" works.
func reorder(args []string) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		case len(a) > 1 && a[0] == '-':
			flags = append(flags, a)
			if takesValue(a) && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
		default:
			positional = append(positional, a)
		}
	}
	return append(flags, positional...)
}

func takesValue(flagArg string) bool {
	if strings.ContainsRune(flagArg, '=') {
		return false
	}
	switch strings.TrimLeft(flagArg, "-") {
	case "format", "json", "html", "markdown", "min-score", "timeout", "user-agent", "as", "chrome", "sitemap", "limit", "concurrency", "config":
		return true
	}
	return false
}

func validate(o options, nargs int) error {
	switch {
	case nargs == 0 && o.sitemap == "":
		return errors.New("expected a URL or --sitemap")
	case o.limit < 1 || o.limit > maxLimit:
		return fmt.Errorf("--limit must be between 1 and %d, not %d", maxLimit, o.limit)
	case o.concurrency < 1 || o.concurrency > maxConcurrency:
		return fmt.Errorf("--concurrency must be between 1 and %d, not %d", maxConcurrency, o.concurrency)
	case o.format != "text" && o.format != "json" && o.format != "html" && o.format != "markdown":
		return fmt.Errorf("--format must be text, json, html or markdown, not %q", o.format)
	case o.minScore < 0 || o.minScore > 100:
		return fmt.Errorf("--min-score must be between 0 and 100, not %d", o.minScore)
	case o.timeout <= 0:
		return errors.New("--timeout must be positive")
	}
	return nil
}

// renderers writes one report in each output format.
type renderers struct {
	text func(w io.Writer, color bool) error
	json func(w io.Writer) error
	html func(w io.Writer) error
	md   func(w io.Writer) error
}

func write(r renderers, o options, env Env) error {
	var err error
	switch o.format {
	case "json":
		err = r.json(env.Stdout)
	case "html":
		err = r.html(env.Stdout)
	case "markdown":
		err = r.md(env.Stdout)
	default:
		err = r.text(env.Stdout, env.Color && !o.noColor)
	}
	if err != nil {
		return err
	}
	for _, file := range []struct {
		path   string
		render func(io.Writer) error
	}{{o.jsonPath, r.json}, {o.htmlPath, r.html}, {o.markdownPath, r.md}} {
		if file.path == "" {
			continue
		}
		if err := writeFile(file.path, file.render); err != nil {
			return err
		}
	}
	return nil
}

func writeFile(path string, render func(io.Writer) error) (err error) {
	f, err := os.Create(path) //nolint:gosec // the user chooses where the report goes
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return render(f)
}
