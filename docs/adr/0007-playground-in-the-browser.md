# 0007. A playground that runs the audit in the browser

Date: 2026-12-03. Status: accepted. Extends [ADR 0002](0002-address-guard-at-dial-time.md).

## Context

People should be able to try crawl-ready without installing Go or Docker. The site is already a Cloudflare Worker with static assets. Two kinds of input make sense: pasted HTML and `robots.txt`, which need no network, and a live URL, which a browser cannot read across origins. An endpoint that fetches any URL a visitor types is a server-side request forgery risk, the same one ADR 0002 handles for the binary.

## Decision

- **Strategy: the real code in WebAssembly.** `cmd/playground-wasm` compiles the `application` and `domain` packages with `GOOS=js GOARCH=wasm` and exposes `auditPasted` and `auditURL`. It does not link `net/http`, the Chrome adapter or the CLI. A JavaScript port of the checks was rejected: it would drift from the binary.
- **Adapters, not special cases.** Pasted documents are served by `adapters/memfetch`, an in-memory `Fetcher`; anything not pasted answers 404, so `llms.txt` and the sitemap report as missing and the page says so. Live URLs use `playground.RemoteFetcher`, a `Fetcher` that calls the Worker. The use case is unchanged.
- **The Worker only fetches.** `POST /api/fetch` takes `{"url"}` (validated with Zod, unknown keys rejected, body at most 4 KB), and answers with status, content type, the two headers the checks read and the body in base64. Before every hop it checks the URL (http or https, no credentials, default ports only, no `localhost`, `.local`, `.internal` and similar names, no private IP literal in any notation the URL parser accepts) and resolves the host over DNS over HTTPS; if any A or AAAA answer is not a public unicast address the request is refused. Redirects are followed by hand, at most five, each hop checked the same way. One 10 s deadline covers the chain, and the body is cut at 2 MB. A rate limiting binding allows 60 requests a minute per client IP; one audit makes four to six.
- **Nothing is kept.** The Worker does not log, has observability turned off, sets `cache-control: no-store`, and refuses cross-site callers. The page has no analytics. Pasted text never leaves the browser.

## Consequences

- The DNS check and the connection are separate steps, so a name that changes its answer between them (DNS rebinding) is not caught by the check itself. The connection is made from Cloudflare's network, which has no route to the visitor's or our private networks, so the remaining risk is limited to what the public internet can reach anyway.
- The WebAssembly module is about 6 MB, 1.7 MB compressed. It loads once and is cached.
- The Worker is TypeScript with its own toolchain in `site/` (pnpm, ESLint, Prettier, Vitest, Playwright), tested in CI next to the Go code. A Playwright test drives the default example and an edited input; after each deploy the smoke test runs it against the live site, together with a live URL and a refused metadata address.
