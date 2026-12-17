# 0003. Nine checks, fixed weights, three statuses

Date: 2026-12-01. Status: accepted; the list of checks and the JSON-LD weight are amended by [ADR 0013](0013-canonical-and-hreflang.md), and the weights become defaults a config file can change in [ADR 0014](0014-configurable-weights-and-thresholds.md).

## Context

A single number is useful in CI only if it is stable and explainable.

## Decision

- Each check returns pass, warn or fail with a one-line summary and the evidence behind it. A pass earns the full weight, a warn half, a fail nothing. Weights add up to 100.
- Weights reflect what decides whether an answer engine can use the page at all: text present without JavaScript (25) and answer-engine access in robots.txt (25) dominate; page access (10), sitemap (10) and JSON-LD (10) follow; `llms.txt`, question-style headings, visible dates and training-crawler access are 5 each.
- Answer engines and training crawlers are separate checks. Blocking training crawlers is a legitimate choice, so it can only warn. Blocking every answer engine fails. Googlebot and Bingbot count as answer-engine crawlers because Google AI Overviews and Copilot draw on those indexes.
- `llms.txt` is weighted low: it is a proposal (llmstxt.org) that few crawlers are documented to read.
- Check IDs are stable and appear in the JSON report, which carries `schema_version: "1"`.

## Consequences

Changing a weight changes scores for every user, so it is a breaking change and goes through a minor version bump while the project is below 1.0.
