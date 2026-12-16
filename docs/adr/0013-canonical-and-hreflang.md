# 0013. A canonical and hreflang check, weighted 5

Date: 2026-12-16. Status: accepted.

## Context

A page whose canonical URL points somewhere else asks search engines, and the answer engines built on their indexes, to index that other URL instead. The audit could report a page as fully readable while the page itself would never be the one cited. Sites in several languages also declare `hreflang` alternates; an invalid language code, or a set of alternates that does not include the page, is ignored by the engines that read them.

## Decision

- A tenth check, `canonical`, reads `<link rel="canonical">` and `<link rel="alternate" hreflang>` from the document head, and the same relations from the `Link` response header. A canonical in `<body>` is ignored, as search engines ignore it.
- Relative URLs are resolved against `<base href>` (HTML) or the final page URL (header). URLs are compared after lower-casing the scheme and host and dropping a default port and the fragment. Path and query are compared as they are: `/a` and `/a/`, or a page with tracking parameters, are different URLs, and the evidence shows both so the reader can judge.
- Pass: the page names itself as canonical and its alternates, if any, use valid codes (an ISO 639 language with an optional script and region, or `x-default`) and include the page. Warn: no canonical, a canonical that points elsewhere, several different canonicals, an invalid `hreflang`, or alternates that leave out the page. The check never fails: a canonical pointing elsewhere is often deliberate, and only the site owner knows whether it is.
- The weight is 5, taken from JSON-LD (10 to 5). JSON-LD helps rich results in one search engine; the canonical decides which URL is indexed at all. Weights still add up to 100.

## Consequences

- Scores change for every user: JSON-LD counts half as much as before, and a page with no canonical earns half of the new check's 5 points. The single-page-app fixture moves from 40 to 43.
- The check looks at one page. It cannot tell whether the canonical target is itself reachable, indexable or canonical; following it would double the requests per audit.
- The playground's fetch endpoint passes the `Link` header through, so live audits read it too. Pasted HTML has no headers, so only the HTML links count there.
