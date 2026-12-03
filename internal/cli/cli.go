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

Exit codes: 0 ok, 1 score below --min-score, 2 usage error, 3 page could not be fetched.

Flags:
`

type options struct {
	format       string
	jsonPath     string
	htmlPath     string
	minScore     int
	timeout      time.Duration
	userAgent    string
	allowPrivate bool
	render       bool
	chromePath   string
	noColor      bool
	showVersion  bool
}

// Env is what the CLI needs from the process.
type Env struct {
	Stdout, Stderr io.Writer
	Color          bool // stdout is a terminal
	// NewFetcher builds the fetcher; tests swap it. Nil means the HTTP adapter.
	NewFetcher func(httpfetch.Options) application.Fetcher
}

// Run executes the command and returns the exit code.
func Run(ctx context.Context, args []string, env Env) int {
	opts, target, err := parse(args, env.Stderr)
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
	newFetcher := env.NewFetcher
	if newFetcher == nil {
		newFetcher = func(o httpfetch.Options) application.Fetcher { return httpfetch.New(o) }
	}
	auditor := application.Auditor{
		Fetcher: newFetcher(httpfetch.Options{UserAgent: opts.userAgent, Timeout: opts.timeout, AllowPrivate: opts.allowPrivate}),
		Tool:    version.Tool(),
	}
	if opts.render {
		path, err := chrome.Find(opts.chromePath)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: --render: %v\n", err)
			return ExitUsage
		}
		auditor.Renderer = chrome.New(chrome.Options{Path: path, Timeout: 2 * opts.timeout, AllowPrivate: opts.allowPrivate})
	}
	rep, err := auditor.Audit(ctx, target)
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: %v\n", err)
		if errors.Is(err, application.ErrInvalidURL) {
			return ExitUsage
		}
		return ExitFetch
	}
	if err := write(rep, opts, env); err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: writing report: %v\n", err)
		return ExitUsage
	}
	if rep.Score < opts.minScore {
		_, _ = fmt.Fprintf(env.Stderr, "crawl-ready: score %d is below the minimum of %d\n", rep.Score, opts.minScore)
		return ExitBelowScore
	}
	return ExitOK
}

func parse(args []string, stderr io.Writer) (options, string, error) {
	var o options
	fs := flag.NewFlagSet("crawl-ready", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	fs.StringVar(&o.format, "format", "text", "report on stdout: text, json or html")
	fs.StringVar(&o.jsonPath, "json", "", "also write the JSON report to this file")
	fs.StringVar(&o.htmlPath, "html", "", "also write the HTML report to this file")
	fs.IntVar(&o.minScore, "min-score", 0, "exit with code 1 when the score is below this (0 to 100)")
	fs.DurationVar(&o.timeout, "timeout", httpfetch.DefaultTimeout, "timeout per request")
	fs.StringVar(&o.userAgent, "user-agent", version.UserAgent(), "User-Agent header to send")
	fs.BoolVar(&o.allowPrivate, "allow-private", false, "allow private and loopback addresses (local testing only)")
	fs.BoolVar(&o.render, "render", false, "also render the page in a local headless Chrome and measure how much of its text is in the raw HTML")
	fs.StringVar(&o.chromePath, "chrome", "", "Chrome or Chromium executable for --render (default: $CHROME_PATH, then PATH)")
	fs.BoolVar(&o.noColor, "no-color", false, "disable colours in the text report")
	fs.BoolVar(&o.showVersion, "version", false, "print the version and exit")
	if err := fs.Parse(reorder(args)); err != nil {
		return o, "", err
	}
	if o.showVersion {
		return o, "", nil
	}
	if err := validate(o, fs.NArg()); err != nil {
		return o, "", err
	}
	return o, fs.Arg(0), nil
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
	case "format", "json", "html", "min-score", "timeout", "user-agent", "chrome":
		return true
	}
	return false
}

func validate(o options, nargs int) error {
	switch {
	case nargs != 1:
		return errors.New("expected exactly one URL")
	case o.format != "text" && o.format != "json" && o.format != "html":
		return fmt.Errorf("--format must be text, json or html, not %q", o.format)
	case o.minScore < 0 || o.minScore > 100:
		return fmt.Errorf("--min-score must be between 0 and 100, not %d", o.minScore)
	case o.timeout <= 0:
		return errors.New("--timeout must be positive")
	}
	return nil
}

func write(rep domain.Report, o options, env Env) error {
	var err error
	switch o.format {
	case "json":
		err = report.JSON(env.Stdout, rep)
	case "html":
		err = report.HTML(env.Stdout, rep)
	default:
		err = report.Text(env.Stdout, rep, env.Color && !o.noColor)
	}
	if err != nil {
		return err
	}
	if o.jsonPath != "" {
		if err := writeFile(o.jsonPath, func(w io.Writer) error { return report.JSON(w, rep) }); err != nil {
			return err
		}
	}
	if o.htmlPath != "" {
		return writeFile(o.htmlPath, func(w io.Writer) error { return report.HTML(w, rep) })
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
