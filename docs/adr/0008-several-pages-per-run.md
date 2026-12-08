# 0008. Several pages per run

Date: 2026-12-08. Status: accepted.

## Context

One page is rarely representative of a site: a home page can be server-rendered while the docs are a single-page app, or a blog can carry JSON-LD that the product pages lack. Auditing several pages used to mean a shell loop, one process per page, each fetching the same `robots.txt`, `llms.txt` and sitemap again, and no aggregate.

## Decision

- The CLI accepts several URLs and `--sitemap <url> --limit N`. With exactly one URL and no `--sitemap`, the report and exit codes are unchanged, so existing scripts and the Action keep working.
- `Auditor.AuditMany` runs the existing single-page audit for every URL, at most `--concurrency` at a time (a counting semaphore), and keeps the input order in the report. The single-page audit is not changed.
- A fetcher decorator in the application layer makes each distinct request once per run and hands every caller the same result, so pages of one origin share `robots.txt`, `llms.txt` and the sitemap. Every request still goes through the address guard.
- `Auditor.SitemapURLs` reads the sitemap through the same fetcher, follows a sitemap index one level deep through at most 10 child sitemaps, keeps only absolute http and https URLs, drops duplicates (fragments removed) and stops at the limit. A nested index is not followed, which bounds the work a hostile sitemap can cause.
- The site score is the rounded mean of the page scores; the lowest score is reported beside it. A page that cannot be fetched is listed under `errors`, left out of both scores, and makes the run exit with code 3 after the report is written, so a broken page cannot hide behind a good mean. `--min-score` applies to the mean.
- The site report is a new JSON shape (`pages`, `errors`, `score`, `lowest_score`, `sitemap`) under the same schema version, because the single-page shape has not changed.

## Consequences

- Choosing pages stays with the user: no link discovery, no crawl budget, no politeness delay beyond the concurrency cap (default 4, at most 16).
- The mean weighs every page the same. A site with one important page and many thin ones can score low; the per-page table shows why.
- Results are held in memory until the run ends, which is fine at the 500-page limit.
