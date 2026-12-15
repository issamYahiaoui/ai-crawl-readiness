# 0012. llms.txt links are fetched, and llms-full.txt is reported

Date: 2026-12-15. Status: accepted.

## Context

The `llms.txt` check read the file's title and counted its Markdown links, but never followed them. A file whose links point to moved or deleted pages sends a model to dead ends, which is worse than having no file. Many sites also publish `/llms-full.txt`, the whole documentation in one file, which the check ignored.

## Decision

- `llms-full.txt` is fetched in parallel with `llms.txt`, from the same origin, and re-fetched from the final origin when the page redirects. It is optional in the format, so it never lowers the score: the evidence states whether it is there, its size, or that it is an HTML soft 404. When `llms.txt` is missing but a plain-text `llms-full.txt` is there, the check warns instead of failing.
- The http and https links of a valid `llms.txt` are resolved against its URL, de-duplicated (fragments ignored) and the first 10 are fetched in parallel, at the same time as the sitemap, so a full audit still takes two round trips. A link is broken when it cannot be fetched or its final status after redirects is not 2xx. Any broken link makes the check warn; the evidence names up to five of them with the status or error, and says how many links were checked out of how many.
- Links go through the same `Fetcher` port as every other request, so the address guard applies: a link to a private or internal address is refused and reported as broken. In a run over several pages, the links are fetched once per origin like `robots.txt`.

## Consequences

- An audit makes up to 11 more requests. The cap keeps that bounded for files with hundreds of links and keeps the playground within its per-client rate limit; links past the cap are counted but not checked.
- A soft 404 (a 200 page that says "not found") behind a link is not detected; detecting it reliably would need page-specific heuristics.
- `mailto:` and other non-web links are not fetched.
