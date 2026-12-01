# 0004. Measure text in raw HTML, without rendering

Date: 2026-12-01. Status: accepted.

## Context

Most AI crawlers do not execute JavaScript. The question is how much of a page's text they get. The exact answer needs a headless browser to render the page and compare, which would add a browser dependency to a single static binary.

## Decision

- Parse the raw HTML with scripting disabled (so `<noscript>` counts as visible), collect the visible text outside `script`, `style`, `template`, `svg`, `head` and `hidden` elements, and measure:
  - words of visible text;
  - text share: visible text bytes over visible text bytes plus inline script bytes (JSON-LD excluded).
- Fail below 50 words (an empty shell), warn below 150 words or below a 25% text share, pass otherwise. Empty mount points (`#root`, `#app`, `#__next`, `#__nuxt`, `#svelte`) are reported as evidence.

## Consequences

This is a heuristic: a server-rendered page that also ships a large hydration payload can warn although its text is all there, and the check cannot see text that is only fetched by JavaScript from an API. Comparing against a rendered page through an optional browser adapter is the first item in `BACKLOG.md`.
