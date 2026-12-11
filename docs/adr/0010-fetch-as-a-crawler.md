# 0010. Fetch the page again as a named crawler

Date: 2026-12-11. Status: accepted.

## Context

The robots checks read `robots.txt`, which says what a site asks crawlers to do. Many sites also block AI crawlers in a CDN or web application firewall by matching the `User-Agent` header, and that rule never appears in `robots.txt`. A page can pass every robots check and still answer GPTBot with 403, a challenge page or a redirect.

## Decision

- `--as <token>` (Action input `as`) fetches the page a second time, in parallel with the default fetch, with the user agent the named crawler sends. Only the page is fetched again; `robots.txt`, `llms.txt` and the sitemap are not.
- Each entry of the crawler list carries the user agent its operator publishes. Tokens that only control how fetched pages are used (Google-Extended, Applebot-Extended) have none and are refused by `--as` with a usage error, as are unknown tokens; the error lists the accepted ones.
- The comparison lives in the domain (`CrawlerAccess`) and adds to the page-access check rather than adding a new check, so weights and the score of a run without `--as` do not change. The evidence always gets the crawler's request line (user agent, status, content type). The crawler is "answered differently" when the request fails, the status differs, the final URL differs, or the crawler's page holds less than 90% of the default page's words (the same multiset coverage as `--render`, ADR 0006). Then the evidence says how, and a passing page-access check becomes a warning. A failing check stays failing; a warning keeps its summary.
- The second fetch uses the same HTTP adapter with the same address guard, timeout and redirect limit; only the user agent differs.

## Consequences

- Blocks by user agent are found; blocks by IP range are not. Some operators publish IP ranges and some firewalls verify crawlers by them, so a request from a laptop or a CI runner with GPTBot's user agent is not the same as a request from GPTBot. The README says a pass means "not blocked by user agent".
- A firewall that treats a spoofed crawler user agent as abuse may block the request even when the real crawler is allowed; the warning then overstates the problem. The evidence shows the status and the user agent sent, so a reader can tell.
- User agent strings change with crawler versions. Firewall rules match on the token, which the strings always contain (a unit test checks it), so a version bump on the operator's side does not make the comparison wrong.
- Pages that vary their text on every request (rotating quotes, timestamps) still clear the 90% threshold unless most of the text changes.
