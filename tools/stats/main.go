// Command stats measures the repository (lines of code, tests, coverage, runtime
// dependencies), writes bench/stats.json and renders the README's "By the numbers"
// table from it and from bench/results.json. With -check it fails when either
// the committed stats or the README table is out of date.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	statsPath   = "bench/stats.json"
	resultsPath = "bench/results.json"
	readmePath  = "README.md"
	startMarker = "<!-- STATS:START -->"
	endMarker   = "<!-- STATS:END -->"
	sccModule   = "github.com/boyter/scc/v3@v3.7.0"
	mainModule  = "github.com/issamYahiaoui/ai-crawl-readiness"
)

// Stats is the file format of bench/stats.json. Fields under Stable are compared
// by -check; the others depend on the machine and are only recorded.
type Stats struct {
	Stable struct {
		SourceLines   int      `json:"source_lines"`
		SourceFiles   int      `json:"source_files"`
		TemplateLines int      `json:"template_lines"`
		WebLines      int      `json:"web_lines"`
		WebTestLines  int      `json:"web_test_lines"`
		TestLines     int      `json:"test_lines"`
		TestFiles     int      `json:"test_files"`
		Tests         int      `json:"tests"`
		Coverage      float64  `json:"statement_coverage_percent"`
		RuntimeDeps   []string `json:"runtime_dependencies"`
	} `json:"stable"`
	TestWallSeconds float64 `json:"test_wall_seconds"`
	Commit          string  `json:"commit"`
}

// results mirrors the fields of bench/results.json the table needs.
type results struct {
	Commit      string `json:"commit"`
	Date        string `json:"date"`
	GoVersion   string `json:"go_version"`
	Machine     string `json:"machine"`
	BinaryBytes int64  `json:"binary_bytes"`
	Scenarios   []struct {
		Name    string  `json:"name"`
		Runs    int     `json:"runs"`
		Warmup  int     `json:"warmup_runs"`
		P50MS   float64 `json:"p50_ms"`
		P95MS   float64 `json:"p95_ms"`
		Request int     `json:"requests_per_audit"`
	} `json:"scenarios"`
}

func main() {
	check := flag.Bool("check", false, "fail if bench/stats.json or the README table is out of date")
	flag.Parse()
	measured := measure()
	if *check {
		os.Exit(runCheck(measured))
	}
	writeJSON(statsPath, measured)
	readme, err := os.ReadFile(readmePath)
	must(err)
	updated, err := replaceTable(string(readme), render(measured, loadResults()))
	must(err)
	must(os.WriteFile(readmePath, []byte(updated), 0o600))
	log.Printf("wrote %s and the README table", statsPath)
}

// coverageTolerance is how far, in percentage points, measured coverage may
// drift from the committed figure before -check fails.
const coverageTolerance = 0.5

func runCheck(measured Stats) int {
	var committed Stats
	raw, err := os.ReadFile(statsPath)
	must(err)
	must(json.Unmarshal(raw, &committed))
	status := 0
	// Coverage moves by a few tenths with the local Chrome version, because the
	// rendered-comparison tests take different paths; it is compared with a
	// tolerance and every other field exactly.
	coverageDrift := math.Abs(measured.Stable.Coverage - committed.Stable.Coverage)
	exact := func(s Stats) []byte {
		s.Stable.Coverage = 0
		out, _ := json.Marshal(s.Stable)
		return out
	}
	a, b := exact(measured), exact(committed)
	if !bytes.Equal(a, b) || coverageDrift > coverageTolerance {
		log.Printf("%s is out of date:\n measured  %s, coverage %.1f%%\n committed %s, coverage %.1f%%",
			statsPath, a, measured.Stable.Coverage, b, committed.Stable.Coverage)
		status = 1
	}
	readme, err := os.ReadFile(readmePath)
	must(err)
	want, err := replaceTable(string(readme), render(committed, loadResults()))
	must(err)
	if want != string(readme) {
		log.Printf("the README table does not match %s and %s", statsPath, resultsPath)
		status = 1
	}
	if status != 0 {
		log.Print("run `make stats` and commit the result")
	} else {
		log.Print("README numbers are current")
	}
	return status
}

func measure() Stats {
	var s Stats
	countLines(&s)
	countTests(&s)
	s.Stable.RuntimeDeps = runtimeDeps()
	s.Commit = strings.TrimSpace(run("git", "rev-parse", "--short", "HEAD"))
	return s
}

type sccLanguage struct {
	Name  string `json:"Name"`
	Files []struct {
		Location string `json:"Location"`
		Code     int    `json:"Code"`
	} `json:"Files"`
}

// countLines splits code lines (scc's count, no blanks or comments) into source and
// tests. internal/testsite is test support, so it counts as tests.
func countLines(s *Stats) {
	var langs []sccLanguage
	out := run("go", "run", sccModule, "--by-file", "--format", "json", "--no-cocomo", "cmd", "internal")
	must(json.Unmarshal([]byte(out), &langs))
	for _, lang := range langs {
		for _, f := range lang.Files {
			path := filepath.ToSlash(f.Location)
			switch {
			case lang.Name == "Go" && (strings.HasSuffix(path, "_test.go") || strings.HasPrefix(path, "internal/testsite/")):
				s.Stable.TestLines += f.Code
				s.Stable.TestFiles++
			case lang.Name == "Go":
				s.Stable.SourceLines += f.Code
				s.Stable.SourceFiles++
			case strings.HasSuffix(path, ".tmpl"):
				s.Stable.TemplateLines += f.Code
			}
		}
	}
	countWebLines(s)
}

// countWebLines counts the playground's browser script and the site Worker,
// whose tests live in site/worker/test.
func countWebLines(s *Stats) {
	var langs []sccLanguage
	out := run("go", "run", sccModule, "--by-file", "--format", "json", "--no-cocomo", "site/worker", "site/playground.js")
	must(json.Unmarshal([]byte(out), &langs))
	for _, lang := range langs {
		for _, f := range lang.Files {
			if strings.HasPrefix(filepath.ToSlash(f.Location), "site/worker/test/") {
				s.Stable.WebTestLines += f.Code
			} else {
				s.Stable.WebLines += f.Code
			}
		}
	}
}

var coverageTotal = regexp.MustCompile(`total:\s+\(statements\)\s+([0-9.]+)%`)

func countTests(s *Stats) {
	profile := filepath.Join(os.TempDir(), "open-door-coverage.out")
	start := time.Now()
	out := run("go", "test", "-count=1", "-json", "-coverpkg=./internal/...", "-coverprofile="+profile, "./...")
	s.TestWallSeconds = round(time.Since(start).Seconds(), 1)
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var ev struct{ Action, Test string }
		if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Action == "pass" && ev.Test != "" {
			s.Stable.Tests++
		}
	}
	m := coverageTotal.FindStringSubmatch(run("go", "tool", "cover", "-func="+profile))
	if m == nil {
		log.Fatal("no coverage total")
	}
	_, err := fmt.Sscanf(m[1], "%g", &s.Stable.Coverage)
	must(err)
}

// runtimeDeps lists the modules linked into the binary, other than this one.
func runtimeDeps() []string {
	out := run("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "./cmd/crawl-ready")
	seen := map[string]bool{}
	deps := []string{}
	for line := range strings.Lines(out) {
		mod := strings.TrimSpace(line)
		if mod != "" && mod != mainModule && !seen[mod] {
			seen[mod] = true
			deps = append(deps, mod)
		}
	}
	return deps
}

func loadResults() results {
	var r results
	raw, err := os.ReadFile(resultsPath)
	must(err)
	must(json.Unmarshal(raw, &r))
	return r
}

func render(s Stats, r results) string {
	st := s.Stable
	var b strings.Builder
	b.WriteString("| Metric | Value | How it was measured |\n|---|---|---|\n")
	row := func(metric, value, how string) { fmt.Fprintf(&b, "| %s | %s | %s |\n", metric, value, how) }
	row("Source", fmt.Sprintf("%d lines of Go in %d files, plus a %d-line HTML report template", st.SourceLines, st.SourceFiles, st.TemplateLines),
		"`scc` code lines in `cmd/` and `internal/`, tests excluded")
	row("Playground web code", fmt.Sprintf("%d lines of TypeScript and JavaScript, plus %d lines of tests", st.WebLines, st.WebTestLines),
		"`scc` code lines in `site/worker` (the fetch endpoint) and `site/playground.js`")
	row("Tests", fmt.Sprintf("%d lines of Go in %d files", st.TestLines, st.TestFiles), "`scc` code lines of `_test.go` files and `internal/testsite`")
	row("Test count", fmt.Sprintf("%d", st.Tests), "passing tests and subtests in `go test -json ./...`")
	row("Coverage", fmt.Sprintf("%.1f%% of statements", st.Coverage), "`go test -coverpkg=./internal/...`")
	row("Test suite wall time", fmt.Sprintf("%.1f s", s.TestWallSeconds), "`go test -count=1 ./...`, on the machine below")
	row("Runtime dependencies", fmt.Sprintf("%d (%s)", len(st.RuntimeDeps), strings.Join(codeList(st.RuntimeDeps), ", ")), "modules linked into the binary, from `go list -deps`")
	row("Binary size", fmt.Sprintf("%.1f MB", float64(r.BinaryBytes)/1e6), "`CGO_ENABLED=0 go build -trimpath -ldflags \"-s -w\"`, linux/amd64")
	for _, sc := range r.Scenarios {
		row("Time per site, "+sc.Name, fmt.Sprintf("p50 %.2f ms, p95 %.2f ms", sc.P50MS, sc.P95MS),
			fmt.Sprintf("%d runs after %d warm-up, %d requests per audit, fixture site on loopback", sc.Runs, sc.Warmup, sc.Request))
	}
	fmt.Fprintf(&b, "\nBenchmarks: `make bench` on %s, %s, commit `%s`, %s. Raw timings: [`bench/results.json`](bench/results.json).\n",
		r.Machine, r.GoVersion, r.Commit, r.Date)
	return b.String()
}

func codeList(items []string) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = "`" + it + "`"
	}
	return out
}

func replaceTable(readme, table string) (string, error) {
	start := strings.Index(readme, startMarker)
	end := strings.Index(readme, endMarker)
	if start < 0 || end < start {
		return "", fmt.Errorf("README lacks %s ... %s", startMarker, endMarker)
	}
	return readme[:start+len(startMarker)] + "\n" + table + readme[end:], nil
}

func writeJSON(path string, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	must(err)
	must(os.WriteFile(path, append(data, '\n'), 0o600))
}

func run(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, stderr.String())
	}
	return string(out)
}

func round(v float64, places int) float64 {
	p := 1.0
	for range places {
		p *= 10
	}
	return float64(int(v*p+0.5)) / p
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
