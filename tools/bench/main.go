// Command bench measures time per site: full audits of the "good" fixture site
// served on loopback, once with no added latency (the tool's own overhead) and once
// with a fixed delay per response (a stand-in for a real server). Raw timings go to
// a JSON file; the README table is rendered from it by tools/stats.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/adapters/httpfetch"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/application"
	"github.com/issamYahiaoui/ai-crawl-readiness/internal/testsite"
)

// Results is the file format of bench/results.json.
type Results struct {
	SchemaVersion string     `json:"schema_version"`
	Commit        string     `json:"commit"`
	Date          string     `json:"date"`
	GoVersion     string     `json:"go_version"`
	Machine       string     `json:"machine"`
	BinaryBytes   int64      `json:"binary_bytes"`
	Scenarios     []Scenario `json:"scenarios"`
}

// Scenario is one benchmark configuration and its raw timings.
type Scenario struct {
	Name     string    `json:"name"`
	DelayMS  int       `json:"delay_ms"`
	Warmup   int       `json:"warmup_runs"`
	Runs     int       `json:"runs"`
	P50MS    float64   `json:"p50_ms"`
	P95MS    float64   `json:"p95_ms"`
	RawMS    []float64 `json:"raw_ms"`
	Requests int       `json:"requests_per_audit"`
}

func main() {
	runs := flag.Int("runs", 50, "measured runs per scenario (at least 30)")
	warmup := flag.Int("warmup", 5, "warm-up runs per scenario")
	delay := flag.Duration("delay", 50*time.Millisecond, "fixed delay per response in the second scenario")
	out := flag.String("out", "bench/results.json", "output file")
	flag.Parse()
	if *runs < 30 {
		log.Fatal("-runs must be at least 30")
	}
	res := Results{
		SchemaVersion: "1",
		Commit:        git("rev-parse", "--short", "HEAD"),
		Date:          time.Now().UTC().Format("2006-01-02"),
		GoVersion:     runtime.Version(),
		Machine:       machine(),
		BinaryBytes:   binarySize(),
	}
	for _, d := range []time.Duration{0, *delay} {
		name := "overhead (no added latency)"
		if d > 0 {
			name = fmt.Sprintf("%d ms per response", d.Milliseconds())
		}
		res.Scenarios = append(res.Scenarios, measure(name, d, *warmup, *runs))
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, append(data, '\n'), 0o600); err != nil {
		log.Fatal(err)
	}
	for _, s := range res.Scenarios {
		log.Printf("%s: p50 %.2f ms, p95 %.2f ms over %d runs", s.Name, s.P50MS, s.P95MS, s.Runs)
	}
}

func measure(name string, delay time.Duration, warmup, runs int) Scenario {
	var requests atomic.Int64
	handler := testsite.Handler(testsite.Dir("good"), delay)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		handler.ServeHTTP(w, r)
	}))
	defer srv.Close()
	noProxy := func(*http.Request) (*url.URL, error) { return nil, nil }
	auditor := application.Auditor{Fetcher: httpfetch.New(httpfetch.Options{AllowPrivate: true, Proxy: noProxy})}
	run := func() time.Duration {
		start := time.Now() // monotonic clock reading
		if _, err := auditor.Audit(context.Background(), srv.URL+"/"); err != nil {
			log.Fatal(err)
		}
		return time.Since(start)
	}
	for range warmup {
		run()
	}
	requests.Store(0)
	raw := make([]float64, 0, runs)
	for range runs {
		raw = append(raw, float64(run().Microseconds())/1000)
	}
	return Scenario{
		Name: name, DelayMS: int(delay.Milliseconds()), Warmup: warmup, Runs: runs,
		P50MS: percentile(raw, 50), P95MS: percentile(raw, 95), RawMS: raw, Requests: int(requests.Load()) / runs,
	}
}

// percentile uses the nearest-rank method.
func percentile(values []float64, p float64) float64 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	return math.Round(sorted[max(rank-1, 0)]*100) / 100
}

func binarySize() int64 {
	dir, err := os.MkdirTemp("", "crawl-ready-bench")
	if err != nil {
		log.Fatal(err)
	}
	size, err := buildAndStat(filepath.Join(dir, "crawl-ready"))
	_ = os.RemoveAll(dir)
	if err != nil {
		log.Fatal(err)
	}
	return size
}

func buildAndStat(bin string) (int64, error) {
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", bin, "./cmd/crawl-ready")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return 0, fmt.Errorf("go build: %w\n%s", err, out)
	}
	info, err := os.Stat(bin)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func git(args ...string) string {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

func machine() string {
	cpu := "unknown CPU"
	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		defer func() { _ = f.Close() }()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if k, v, ok := strings.Cut(sc.Text(), ":"); ok && strings.TrimSpace(k) == "model name" {
				cpu = strings.TrimSpace(v)
				break
			}
		}
	}
	return fmt.Sprintf("%s, %d cores, %s/%s", cpu, runtime.NumCPU(), runtime.GOOS, runtime.GOARCH)
}
