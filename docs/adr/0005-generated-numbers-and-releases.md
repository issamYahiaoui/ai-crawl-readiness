# 0005. Generated README numbers, semantic-release, demo from tapes

Date: 2026-12-01. Status: accepted.

## Decision

- `make stats` (`tools/stats`) measures code size with `scc`, tests and coverage with `go test -json`, and runtime dependencies with `go list -deps`, writes `bench/stats.json`, and renders the README table between `<!-- STATS:START -->` and `<!-- STATS:END -->`. `make bench` (`tools/bench`) runs 5 warm-up and 50 measured audits per scenario against a fixture site on loopback, timed with Go's monotonic clock, once with no added latency and once with a fixed 50 ms delay per response, and commits the raw timings to `bench/results.json`.
- CI runs `make stats-check`: it fails when the deterministic numbers (lines, test count, coverage, dependencies) differ from `bench/stats.json`, or when the README table differs from what the committed JSON renders. Timings depend on the machine and are recorded, not compared.
- `semantic-release` runs after CI passes on `main`, writes `CHANGELOG.md`, bumps `internal/version/VERSION` (embedded into the binary), regenerates the demo with VHS, and tags. Breaking changes bump the minor version and a `v0.0.0` seed tag keeps versions below 1.0.0. A moving `v0` tag lets workflows pin `@v0`.
- The demo GIF and the walkthrough video come from VHS tapes in `demo/`. Captions are printed by the tape into the terminal, so they cannot drift out of sync with the video.
- Observability (OpenTelemetry, Grafana) from the standards is not applied: the tool makes no LLM calls and runs for milliseconds; its JSON report is its telemetry.
