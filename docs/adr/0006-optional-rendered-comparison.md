# 0006. Optional rendered comparison through a local Chrome

Date: 2026-12-02. Status: accepted. Refines [ADR 0004](0004-text-share-without-rendering.md).

## Context

The text check estimates what a crawler without JavaScript misses from the raw HTML alone. Measuring it needs the page as a browser renders it. Bundling a browser, or a DevTools library such as chromedp, would break the single static binary with one runtime dependency.

## Decision

- A `Renderer` port in the application layer, used only with `--render`. Without the flag nothing changes.
- The adapter (`internal/adapters/chrome`) starts the Chrome or Chromium already installed (`--chrome`, then `CHROME_PATH`, then `PATH` and the usual install paths) with a fresh temporary profile, reads the DevTools address from the profile's `DevToolsActivePort` file, and speaks the DevTools protocol through a minimal built-in RFC 6455 client: `Target.createTarget`, `Target.attachToTarget` (flattened session), `Page.navigate`, then waits for the `networkIdle` lifecycle event, or at most 5 s after `load`, and reads `document.documentElement.outerHTML`. The method names were checked against the protocol schema the installed Chrome (158) serves at `/json/protocol`.
- Unless `--allow-private` is set, Chrome gets `--proxy-server` pointing at a loopback proxy that dials through the same guard as the fetcher, with `--proxy-bypass-list=<-loopback>` so loopback is not exempt. If the page's own host, or the host it ends up on, is refused, the render fails with the guard's error instead of returning the proxy's error page. WebRTC is limited to proxied UDP.
- The rendered DOM is parsed with scripting on, so `<noscript>` text does not count. Coverage is the share of rendered words, as a multiset of lower-cased letter and digit tokens, that appear in the raw HTML's visible text.
- Grading with a render: under 50% coverage fails, under 90% warns; the raw-HTML word thresholds (50 and 150) still apply; the script-share heuristic is dropped because the measurement replaces it. If the render fails, the heuristic result stands and the evidence says why.

## Consequences

- The binary stays dependency-free; `--render` needs a local Chrome and adds about one to two seconds per page.
- The guard proxy dials directly and ignores `HTTPS_PROXY`, so `--render` does not work where the only way out is a proxy.
- Coverage counts words, not their order or place on the page: text duplicated between the raw HTML and the rendered page counts as present even if it moved.
- Chrome runs with `--no-sandbox` only when the process runs as root, as in most containers.
