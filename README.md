<p align="center">
  <img src="assets/banner-light.svg#gh-light-mode-only" alt="Open Door" width="100%">
  <img src="assets/banner-dark.svg#gh-dark-mode-only" alt="Open Door" width="100%">
</p>

# 🚪 Open Door

Can AI crawlers and answer engines actually read your site? One binary, one score, with evidence.

**[Try it in your browser](https://open-door.mr-issam-yahiaoui.workers.dev/playground)**: paste a page and its `robots.txt`, or audit a live URL. No install, no sign-up.

[![CI](https://github.com/issamYahiaoui/ai-crawl-readiness/actions/workflows/ci.yml/badge.svg)](https://github.com/issamYahiaoui/ai-crawl-readiness/actions/workflows/ci.yml)
![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8)
[![MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

<img src="assets/demo.gif" alt="crawl-ready auditing a single-page app: it scores 43 out of 100 because crawlers without JavaScript see nine words, then exits with code 1 under --min-score 70." width="100%">

[Walkthrough video (2 min, captioned)](docs/walkthrough.mp4) · [Still image](assets/demo.png) · Live site: [open-door.mr-issam-yahiaoui.workers.dev](https://open-door.mr-issam-yahiaoui.workers.dev), with the docs, this demo and sample reports.

## Quickstart

```sh
go install github.com/issamYahiaoui/ai-crawl-readiness/cmd/crawl-ready@latest
crawl-ready https://your.site/ --html report.html
crawl-ready https://your.site/ --min-score 70   # exit code 1 below 70
```

Several pages in one run: list them, or read them from a sitemap. The report gives each page's score and the mean, and `--min-score` applies to the mean.

```sh
crawl-ready https://your.site/ https://your.site/pricing https://your.site/docs/
crawl-ready --sitemap https://your.site/sitemap.xml --limit 20 --html site.html
```

Reports: the terminal one by default, or `--format json`, `html` or `markdown` on stdout; `--json`, `--html` and `--markdown` also write that report to a file. The Markdown report is GitHub-flavoured, with every check's evidence, ready for a pull request comment or a job summary; text from the audited page is escaped so it cannot add links, HTML or table cells.

Add `--render` to also load the page in a local headless Chrome and measure how much of the rendered text is in the raw HTML (`--chrome` or `CHROME_PATH` picks the browser).

Add `--as GPTBot` (or any crawler below that fetches pages) to fetch the page a second time with that crawler's user agent. Some CDNs and firewalls block AI user agents whatever `robots.txt` says; when the crawler gets another status, another final URL or less than 90% of the text, the page-access check names the difference and warns:

```sh
crawl-ready https://your.site/ --as GPTBot
```

No Go? Each [release](https://github.com/issamYahiaoui/ai-crawl-readiness/releases) has archives for Linux, macOS and Windows on amd64 and arm64, with `checksums.txt` (SHA-256):

```sh
repo=https://github.com/issamYahiaoui/ai-crawl-readiness/releases
v=$(curl -fsSLo /dev/null -w '%{url_effective}' "$repo/latest"); v=${v##*/v}
curl -fsSL "$repo/download/v$v/crawl-ready_${v}_linux_amd64.tar.gz" | tar -xz crawl-ready
```

Or `docker compose up`, which builds the image, serves a fixture site and audits it; `docker compose run --rm crawl-ready https://your.site/` audits yours.

In a workflow:

```yaml
- uses: issamYahiaoui/ai-crawl-readiness@v0
  with:
    url: https://your.site/
    min-score: 80
```

The Action writes `crawl-ready-report/report.json`, `report.html` and `report.md`, uses the Markdown report (checks and evidence) as the job summary, and exposes `score`, `report-json`, `report-html` and `report-markdown` as outputs. Inputs: `url`, `min-score` (default 70), `timeout`, `allow-private`, `render` (default false; GitHub-hosted Ubuntu runners have Chrome), `as` (a crawler token, default none), `config` (a config file, default none), `report-dir`, `version` and `release-url`.

The Action does not install Go or compile anything: it downloads the prebuilt binary for the runner (Linux, macOS or Windows, x64 or ARM64) from the release its ref points at, checks it against the release's `checksums.txt`, and fails if the checksum does not match. Pin a release tag (`@v0` or `@v0.7.0`), not a branch or commit between releases, whose binary has not been published yet; `version` picks another release, and `release-url` a mirror that keeps the same layout. See [ADR 0009](docs/adr/0009-prebuilt-release-binaries.md).

## The headline number

A full audit of the fixture site (page, `robots.txt`, `llms.txt`, `llms-full.txt`, the sitemap and the two pages `llms.txt` links to: seven requests in two parallel rounds) costs about a millisecond of the tool's own time at the median. Against a server that takes 50 ms per response it takes two round trips, about 102 ms. Reproduce with `make bench`; the exact figures, machine and commit are in the table below.

## By the numbers

<!-- STATS:START -->
| Metric | Value | How it was measured |
|---|---|---|
| Source | 3881 lines of Go in 36 files, plus a 138-line HTML report template | `scc` code lines in `cmd/` and `internal/`, tests excluded |
| Playground web code | 508 lines of TypeScript and JavaScript, plus 289 lines of tests | `scc` code lines in `site/worker` (the fetch endpoint) and `site/playground.js` |
| Tests | 2919 lines of Go in 31 files | `scc` code lines of `_test.go` files and `internal/testsite` |
| Test count | 215 | passing tests and subtests in `go test -json ./...` |
| Coverage | 93.3% of statements | `go test -coverpkg=./internal/...` |
| Test suite wall time | 4.0 s | `go test -count=1 ./...`, on the machine below |
| Runtime dependencies | 1 (`golang.org/x/net`) | modules linked into the binary, from `go list -deps` |
| Binary size | 10.5 MB | `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`, linux/amd64 |
| Time per site, overhead (no added latency) | p50 1.18 ms, p95 4.04 ms | 50 runs after 5 warm-up, 7 requests per audit, fixture site on loopback |
| Time per site, 50 ms per response | p50 102.37 ms, p95 103.01 ms | 50 runs after 5 warm-up, 7 requests per audit, fixture site on loopback |

Benchmarks: `make bench` on Intel(R) Xeon(R) Processor @ 2.30GHz, 4 cores, linux/amd64, go1.27.4, commit `244206d`, 2026-12-15. Raw timings: [`bench/results.json`](bench/results.json).
<!-- STATS:END -->

Regenerate with `make bench` (timings) and `make stats` (everything else). CI fails when the table is out of date.

## What it checks

| Check | Weight | Pass | Warn | Fail |
|---|---|---|---|---|
| Page access | 10 | 2xx HTML, indexable | `nosnippet` or `noai`; with `--as`, the crawler is answered differently | non-2xx, not HTML, `noindex` |
| Answer engines in `robots.txt` | 25 | all 11 allowed | some blocked | all blocked, or `robots.txt` answers 5xx |
| Training crawlers in `robots.txt` | 5 | all 8 allowed | any blocked | never |
| Sitemap | 10 | declared in `robots.txt` and readable | only at `/sitemap.xml` | missing or unreadable |
| Canonical URL and hreflang | 5 | the page is its own canonical; hreflang alternates, if any, are valid and include the page | no canonical, a canonical that points to another URL, several different canonicals, an invalid hreflang value, or alternates that leave out the page | never |
| Text without JavaScript | 25 | 150+ words, 25%+ text share | under 150 words or under 25% share | under 50 words |
| Text without JavaScript, `--render` | 25 | 150+ words, 90%+ of rendered words in the raw HTML | under 150 words or under 90% | under 50 words or under 50% |
| JSON-LD | 5 | a valid block with `@type` | blocks without a valid `@type` | none |
| `llms.txt` | 5 | H1 title and links, and the first 10 links resolve | HTML soft 404, no title, no links, a link that does not resolve, or only `llms-full.txt` | missing |
| Question-style headings | 5 | at least one | headings, no questions | no headings |
| Visible dates | 5 | a date in the visible text or a `<time>` | date only in metadata | none |

A heading is a question when it ends with `?` or `؟`, opens with `¿`, or starts with a question word in the page's language. The language comes from `<html lang>` (its primary subtag, so `fr-CA` is French): English, French, Spanish, German and Arabic have word lists in [`internal/domain/question.go`](internal/domain/question.go); any other or missing language uses the English list.

Answer engines: OAI-SearchBot, ChatGPT-User, Claude-SearchBot, Claude-User, PerplexityBot, Perplexity-User, Googlebot (AI Overviews), Bingbot (Copilot), DuckAssistBot, MistralAI-User, meta-externalfetcher. Training crawlers: GPTBot, ClaudeBot, Google-Extended, Applebot-Extended, CCBot, Bytespider, meta-externalagent, Amazonbot. `--as` accepts every one of them except Google-Extended and Applebot-Extended, which are `robots.txt` tokens only and never fetch pages; the user agent sent is the one each operator publishes, shown in the evidence. `robots.txt` is evaluated per RFC 9309: the crawler's own group if there is one, otherwise `*`; longest match wins, `Allow` wins a tie; `*` and `$` are supported.

Score: a pass earns the check's weight, a warn half, a fail nothing. Exit codes: 0 ok, 1 below `--min-score`, 2 usage error or invalid config file, 3 the page, one of several pages, or the sitemap could not be fetched (including a refused address).

### Your own weights and thresholds

A docs site and a shop care about different checks. `--config crawl-ready.json` (the Action's `config` input) changes the weights, the text check's thresholds and which checks run. Every key is optional; anything the file leaves out keeps the default above:

```json
{
  "weights": { "text-without-js": 30, "llms-txt": 10, "robots-training": 0 },
  "thresholds": { "min_words_warn": 100 },
  "disable": ["visible-dates"]
}
```

| Key | Default | Meaning |
|---|---|---|
| `weights` | the table above | weight per check ID (`page-access`, `robots-answer-engines`, `robots-training`, `sitemap`, `canonical`, `text-without-js`, `json-ld`, `llms-txt`, `question-headings`, `visible-dates`), 0 to 100 |
| `thresholds.min_words_fail` | 50 | fewer words in the raw HTML fail the text check |
| `thresholds.min_words_warn` | 150 | fewer words warn |
| `thresholds.min_text_share` | 0.25 | a lower share of text against inline script warns |
| `thresholds.min_rendered_coverage_fail` | 0.5 | with `--render`, a lower share of the rendered words in the raw HTML fails |
| `thresholds.min_rendered_coverage_warn` | 0.9 | with `--render`, a lower share warns |
| `disable` | none | check IDs left out of the report and the score |

The file is checked before anything is fetched, and the run stops with exit code 2 on an unknown key or check ID, a value of the wrong type, a threshold out of range or out of order, every check disabled, or weights that do not add up to 100. That last rule applies once the file sets any weight, and counts only the checks that run; a file that only disables checks keeps the default weights, and the score is taken over the weights left. Reports show each check's weight as configured, and name the disabled checks, so a score is never read without its settings. See [ADR 0014](docs/adr/0014-configurable-weights-and-thresholds.md).

## How it works

```mermaid
flowchart LR
  CLI["cli: flags, exit codes"] --> UC["application: Audit"]
  UC -->|Fetcher port| HTTP["adapters/httpfetch<br/>address guard at connect time"]
  HTTP --> P["page"] & R["robots.txt"] & L["llms.txt"] & LF["llms-full.txt"]
  R -->|Sitemap lines| S["sitemap(s)"]
  L -->|"Markdown links (first 10)"| LL["linked pages"]
  UC -.->|"Renderer port (--render)"| CH["adapters/chrome<br/>headless Chrome over DevTools,<br/>traffic through the guard proxy"]
  UC --> D["domain: 10 checks + score<br/>(no I/O)"]
  D --> REP["report: text, JSON, HTML"]
```

The [playground](https://open-door.mr-issam-yahiaoui.workers.dev/playground) runs the same `application` and `domain` code compiled to WebAssembly in the browser (`cmd/playground-wasm`). Pasted HTML and `robots.txt` are served to the audit from memory (`adapters/memfetch`), so they never leave the browser. For a live URL the audit reads each document through the site's Worker endpoint, `POST /api/fetch`, because a browser cannot read other origins; the Worker resolves the host over DNS over HTTPS and refuses private, loopback, link-local and metadata addresses for every DNS answer and every redirect hop, caps each response at 2 MB and 10 s, rate limits per client, and stores nothing. See [ADR 0007](docs/adr/0007-playground-in-the-browser.md).

The page, `robots.txt`, `llms.txt` and `llms-full.txt` are fetched in parallel. Then, also in parallel, the sitemap (because `robots.txt` says where it is) and the first 10 pages `llms.txt` links to; a link that answers with an error status after redirects, or cannot be fetched (including a refused address), is named in the evidence and makes the check warn. `llms-full.txt` is optional: it is reported in the evidence, and lifts a missing `llms.txt` from fail to warn. If the page redirects to another origin, `robots.txt` and both `llms.txt` files are fetched again from there. The HTML is parsed with scripting disabled, as a crawler without JavaScript would see it. The canonical URL is read from `<link rel="canonical">` in the head and from the `Link` response header, resolved against `<base href>` and the final URL after redirects, and compared with that URL after lower-casing the scheme and host and dropping a default port and the fragment; a trailing slash or a query string still makes it a different page. See [ADR 0013](docs/adr/0013-canonical-and-hreflang.md). With `--render`, a headless Chrome loads the page at the same time, waits for the network to go idle (at most 5 s after the load event), and returns its DOM; the text check then reports the share of rendered words that are also in the raw HTML.

With several URLs, or `--sitemap`, each page runs the same audit, `--concurrency` pages at a time (default 4, at most 16). `--sitemap` reads up to `--limit` page URLs (default 10, at most 500) from a sitemap, following a sitemap index one level deep. Requests the pages share, such as one origin's `robots.txt`, `llms.txt` files, the pages `llms.txt` links to and the sitemap, are made once per run. The JSON report then holds `pages` (one full report each), `errors` (pages that could not be fetched, left out of the scores), `score` (the rounded mean) and `lowest_score`. The terminal report lists each page's score and the checks that did not pass; the JSON and HTML reports carry every check and its evidence. See [ADR 0008](docs/adr/0008-several-pages-per-run.md).

## Design decisions and tradeoffs

- **No browser by default.** The text check reads the raw HTML and compares visible text with inline script. It cannot see text fetched by JavaScript from an API, and a server-rendered page with a large hydration payload can warn. See [ADR 0004](docs/adr/0004-text-share-without-rendering.md).
- **`--render` uses the Chrome you already have.** The binary drives it over the DevTools protocol with a 180-line built-in WebSocket client, so it gains no dependency; all of Chrome's traffic goes through a loopback proxy that applies the address guard. See [ADR 0006](docs/adr/0006-optional-rendered-comparison.md).
- **The address guard sits on the socket**, after DNS, so redirects and changing DNS answers are covered. Behind an HTTP proxy the target is resolved and checked first, but the proxy resolves it again. See [ADR 0002](docs/adr/0002-address-guard-at-dial-time.md).
- **Answer engines and training crawlers are scored apart**: blocking GPTBot is a policy choice, blocking OAI-SearchBot hides you from ChatGPT search. See [ADR 0003](docs/adr/0003-checks-weights-and-score.md).
- **The playground runs the real audit, not a copy.** Go compiles to a 6 MB WebAssembly module (about 1.7 MB compressed); a reimplementation in JavaScript would be smaller but could drift from the binary. The Worker only fetches. See [ADR 0007](docs/adr/0007-playground-in-the-browser.md).
- **Status is a shape and a word, never a colour.** The site, the playground and the HTML report use only black, white and grey, dark by default with a switch to light: a filled dot passes, a half-filled dot warns, a diamond fails. Nothing depends on telling colours apart. The stylesheet, script and fonts in `site/` (`ink.css`, `ink.js`, `fonts/`) are shared with sibling projects and kept unchanged; Open Door's own rules are in `site/site.css`. The HTML report inlines both stylesheets and the script, so it looks and behaves like the playground (sortable checks table, a light theme that is remembered) and still loads nothing: it uses the system fonts and reads in full with scripts off. `make style` downloads the shared files again and refreshes the report's copies; a test fails if they drift.
- **Pages, not a crawl.** It audits the URLs you list or a sitemap names, and does not follow links. A mean over several pages is easier to read than one page's score, and the lowest score points at the page to fix first. See [ADR 0008](docs/adr/0008-several-pages-per-run.md).
- **`--as` compares two fetches instead of trusting `robots.txt`.** A firewall or CDN rule that blocks an AI user agent never shows up in `robots.txt`, so the page is fetched a second time with the crawler's published user agent and the answers are compared. It cannot see blocks by IP range, which is how some operators verify their crawlers, so a pass means "not blocked by user agent", not "reachable by the crawler". See [ADR 0010](docs/adr/0010-fetch-as-a-crawler.md).
- **`llms.txt` links are fetched, not audited.** The first 10 are requested to see that they resolve, because a file that points to dead pages misleads the models that read it; they are not scored as pages. A 200 page that says "not found" passes. See [ADR 0012](docs/adr/0012-llms-txt-links-and-full-text.md).
- **The Action downloads a release binary instead of building one.** Installing Go took most of the Action's run time; a checked download takes seconds. The cost is that a ref without a release cannot be used, and that `make release-archives` and CI must keep the six archives building. See [ADR 0009](docs/adr/0009-prebuilt-release-binaries.md).
- **One runtime dependency**, `golang.org/x/net/html`. See [ADR 0001](docs/adr/0001-go-binary-ports-and-adapters.md) and [ADR 0005](docs/adr/0005-generated-numbers-and-releases.md).

## Compared with other tools

| Tool | What it is | Difference |
|---|---|---|
| [agent-readiness-cli](https://pypi.org/project/agent-readiness-cli/) | Python CLI that scores a URL for llms.txt, JSON-LD, AI-bot robots.txt rules and sitemap | Closest match. Open Door adds the text-without-JavaScript measurement, the address guard and a GitHub Action, and ships as one binary instead of a Python package. |
| [ai.robots.txt](https://github.com/ai-robots-txt/ai.robots.txt) | Community list of AI crawlers with ready-made `robots.txt` and server configs | A list for blocking, not a checker. Useful next to Open Door when you decide what to block. |
| Hosted audits on [Apify](https://apify.com/zinin/ai-crawler-access-checker) and similar | Paid or metered actors that check robots.txt, llms.txt and sitemaps in bulk | They run on someone else's servers and handle many URLs; Open Door runs in your CI, on a page or up to 500 from a sitemap. |
| [Google Rich Results Test](https://search.google.com/test/rich-results) | Validates structured data against Google's rules and renders JavaScript | Much deeper on JSON-LD; covers one search engine and no crawler access rules. |
| Lighthouse SEO audits | Page-quality audits in Chrome, including `robots.txt` validity and indexability | Renders with JavaScript, so it does not show what a non-rendering crawler sees, and knows nothing about AI crawlers. |

## When not to use this

- To audit pages behind a login, on a non-standard port or on your own network in the playground. Its fetch endpoint only reaches public hosts on ports 80 and 443; run the binary for anything else.
- To crawl a whole site. It reads up to 500 pages from a sitemap or the URLs you list, and does not discover pages by following links.
- For pages whose text is loaded from an API after the page loads, without `--render`. The heuristic cannot tell that text apart from no text, and will (correctly for most AI crawlers) score it low, but only `--render` measures what is missing.
- As proof that a crawler respects your `robots.txt`. It checks what your rules say, not what crawlers do; your server logs answer that.
- For pages in languages other than English, French, Spanish, German and Arabic, the question-heading check only recognises a heading by its question mark.

> [!NOTE]
> The crawler list changes as vendors add and rename bots. It is data, in [`internal/domain/crawlers.json`](internal/domain/crawlers.json): token, operator, purpose, user agent and documentation link for each, compiled into the binary. A weekly workflow lists the names in [ai.robots.txt](https://github.com/ai-robots-txt/ai.robots.txt) that it lacks; a pull request is the update mechanism. See [ADR 0011](docs/adr/0011-crawler-list-as-data.md).

## Contributing

Bug reports and ideas are welcome in [issues](https://github.com/issamYahiaoui/ai-crawl-readiness/issues). Changes per release are in [`CHANGELOG.md`](CHANGELOG.md).

## Development

`make dev` serves a fixture site and audits it; `make lint typecheck test` is what CI runs (the site's Worker and its tests live in [`site/`](site) and need Node 22 with pnpm through `corepack enable`). `make e2e` builds the site and drives the playground in Chromium. `make release-archives` builds the six release archives and `checksums.txt` into `dist/`, as each release does. The fixture sites in [`testdata/sites`](testdata/sites) cover every check. `make demo` regenerates the GIF and the walkthrough from the VHS tapes in [`demo/`](demo) (needs `vhs`, `ttyd`, `ffmpeg`, `jq`).

## License

[MIT](LICENSE)

<!-- SERIES:START -->
## Part of a series

Small, measured pieces of the agent stack. Each works alone and plugs into the next.

| | Repo | What it is |
|---|---|---|
| 📼 Tape | [`llm-replay-proxy`](https://github.com/issamYahiaoui/llm-replay-proxy) | Record real LLM API traffic once, replay it byte for byte in tests, in any language. |
| 🧰 Once | [`tool-once`](https://github.com/issamYahiaoui/tool-once) | Define an agent tool once in TypeScript; use it in every SDK and over MCP. |
| 🤺 Shootout | [`agent-harness-shootout`](https://github.com/issamYahiaoui/agent-harness-shootout) | The same ten agent tasks run through five harnesses, with trajectories, tokens, latency and success side by side. |
| 👣 Trail | [`agent-trajectory-evals`](https://github.com/issamYahiaoui/agent-trajectory-evals) | pytest assertions for what an agent did, not just what it said, with the score change posted on every pull request. |
| 📒 Ledger | [`agent-memory-ledger`](https://github.com/issamYahiaoui/agent-memory-ledger) | A memory service for agents where every write records why it happened and every recall shows its score. |
| 🎧 Callsift | [`callsift`](https://github.com/issamYahiaoui/callsift) | Classify call recordings into a strict QA schema using several engines fused by deterministic rules, with reproducible evals. |
| 🚧 Gatekeeper | [`rag-pr-gate`](https://github.com/issamYahiaoui/rag-pr-gate) | A RAG service where no retrieval change merges without its effect on recall and citation correctness showing up on the pull request. |
| ✍️ Countersign | [`agent-tool-confirm`](https://github.com/issamYahiaoui/agent-tool-confirm) | Human approval for destructive agent tool calls, as a small library: the model cannot change the arguments between preview and execution. |
| ⏱️ Stopwatch | [`voice-latency-bench`](https://github.com/issamYahiaoui/voice-latency-bench) | How much latency does your voice agent framework add, and how do Arabic and English compare? |
| 📞 Caller | [`voice-agent-evals`](https://github.com/issamYahiaoui/voice-agent-evals) | Regression tests for voice agents with pre-recorded callers, so the same call is placed the same way every time. |
| 🔦 Beacon | [`agent-observability-grafana`](https://github.com/issamYahiaoui/agent-observability-grafana) | One Grafana stack for agents built on any SDK: collector rules that normalise each SDK's telemetry to the OpenTelemetry GenAI conventions, and dashboards built only on those names. |
| ✂️ Tailor | [`llm-context-fit`](https://github.com/issamYahiaoui/llm-context-fit) | Fit a conversation into a token budget without breaking it: tool results are cut by whole records, stay valid JSON, and say how much was removed. |
| 🧹 Thrift | [`prompt-cache-lint`](https://github.com/issamYahiaoui/prompt-cache-lint) | Find what breaks your prompt cache, offline, in CI, and put a price on it. |
| ⚖️ Verdict | [`llm-decide`](https://github.com/issamYahiaoui/llm-decide) | Ask a model a typed question and get probabilities, not prose. |
| **🚪 Open Door** | [`ai-crawl-readiness`](https://github.com/issamYahiaoui/ai-crawl-readiness) | Can AI crawlers and answer engines actually read your site? One binary, one score, with evidence. |
| 🧱 Stack | [`agent-stack`](https://github.com/issamYahiaoui/agent-stack) | The whole series running together from one compose file. |
<!-- SERIES:END -->
