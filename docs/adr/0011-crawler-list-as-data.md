# 0011. The crawler list is an embedded JSON file

Date: 2026-12-14. Status: accepted.

## Context

The robots checks and `--as` read one list of AI crawlers: each one's `robots.txt` token, operator, purpose and published user agent. Vendors add and rename bots every few months. The list was two Go slices, so updating it meant editing code, and nothing told a maintainer that a new bot had appeared.

## Decision

- The list lives in `internal/domain/crawlers.json` and is compiled into the binary with `go:embed`, so the binary still reads no file at run time and the WebAssembly playground gets the same list.
- Each entry has `token`, `operator`, `purpose` (`answer` or `training`, which decides whether blocking it fails or warns), `user_agent` (absent for tokens that never fetch) and `docs` (where the operator describes the crawler; a `mailto:` contact when that is all the operator publishes).
- The file is parsed strictly: unknown keys, a missing field, an unknown purpose, a docs value that is not an absolute URL, a multi-line user agent and a token listed twice (ignoring case) are errors. A unit test loads the embedded file, so a bad edit fails CI rather than the binary at start-up.
- A workflow compares the list with the community list at [ai.robots.txt](https://github.com/ai-robots-txt/ai.robots.txt) on every pull request, on `main` and weekly, and prints the names it has and ours lacks. It never fails: that list is built for blocking and holds many scrapers that feed no answer engine, so which names belong here is a review, not a sync.

## Consequences

- Adding a crawler is a one-entry pull request with no Go change.
- The comparison prints a long list, most of which is deliberately left out. New names are found by comparing it with the previous run's output, not by its length.
- Order in the file is the order in reports, so it is kept: answer engines first, then training crawlers.
