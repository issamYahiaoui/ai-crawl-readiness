#!/usr/bin/env bash
# Assembles the static site in site/dist: the page, the playground, the demo, the
# walkthrough video and sample reports of the fixture sites. SITE_URL (optional) is the public URL,
# used for the sitemap.
set -euo pipefail
cd "$(dirname "$0")/.."
dist=site/dist
rm -rf "$dist" && mkdir -p "$dist/reports"

go build -o bin/fixtureserve ./tools/fixtureserve
fixture_pids=()
trap 'kill "${fixture_pids[@]}" 2>/dev/null || true' EXIT
port=8091
for site in good spa-shell partial; do
  bin/fixtureserve -site "$site" -addr "127.0.0.1:$port" 2>/dev/null &
  fixture_pids+=($!)
  until bin/fixtureserve -check "http://127.0.0.1:$port/"; do sleep 0.2; done
  bin/crawl-ready --allow-private --html "$dist/reports/$site.html" "http://127.0.0.1:$port/" >/dev/null || true
  port=$((port + 1))
done
# A site report: every page the multi fixture's sitemap lists.
bin/fixtureserve -site multi -addr "127.0.0.1:$port" 2>/dev/null &
fixture_pids+=($!)
until bin/fixtureserve -check "http://127.0.0.1:$port/"; do sleep 0.2; done
bin/crawl-ready --allow-private --html "$dist/reports/site.html" --sitemap "http://127.0.0.1:$port/sitemap.xml" >/dev/null || true
# A report is self-contained and uses the system fonts. On this site the fonts are
# next to it, so the sample reports load them like every other page.
faces=$(grep '^@font-face' site/ink.css | sed 's|url("fonts/|url("/fonts/|g' | tr -d '\n')
for report in "$dist"/reports/*.html; do
  FACES="$faces" awk '/^<\/head>$/ { print "<style>" ENVIRON["FACES"] "</style>" } { print }' "$report" > "$report.tmp"
  mv "$report.tmp" "$report"
done

version=$(bin/crawl-ready --version)
updated=$(date -u +%Y-%m-%d)
sed -e "s|{{VERSION}}|$version|g" -e "s|{{UPDATED}}|$updated|g" site/index.html > "$dist/index.html"
cp site/404.html site/site.css site/site.js site/ink.css site/ink.js site/playground.html "$dist/"
cp -r site/fonts "$dist/fonts"

# Playground: the audit as WebAssembly, Go's loader, the page script and the
# presets, taken from the fixture sites the tests use.
mkdir -p "$dist/playground"
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "$dist/playground/crawl-ready.wasm" ./cmd/playground-wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/playground.js "$dist/playground/"
fixture() { sed 's|{{ORIGIN}}|https://example.com|g' "testdata/sites/$1"; }
jq -n \
  --arg goodHTML "$(fixture good/index.html)" --arg goodRobots "$(fixture good/robots.txt)" \
  --arg shellHTML "$(fixture spa-shell/index.html)" \
  --arg blockedHTML "$(fixture blocked/index.html)" --arg blockedRobots "$(fixture blocked/robots.txt)" \
  '{
    "good": {url: "https://example.com/", html: $goodHTML, robots: $goodRobots},
    "spa-shell": {url: "https://example.com/", html: $shellHTML, robots: ""},
    "blocked": {url: "https://example.com/", html: $blockedHTML, robots: $blockedRobots},
    "live": {url: "https://example.com/"}
  }' > "$dist/playground/presets.json"
cp assets/demo.gif assets/demo.png assets/logo-light.svg assets/logo-dark.svg assets/social.png "$dist/"
cp docs/walkthrough.mp4 "$dist/"

cat > "$dist/llms.txt" <<LLMS
# Open Door

> crawl-ready is a single Go binary and GitHub Action that scores how well AI crawlers and answer engines can read a page, with the evidence for every check.

## Pages

- [Overview](/): what the checks are and how the score is computed
- [Playground](/playground): run the audit in the browser on pasted HTML or a live URL
- [Report of a well-built page](/reports/good.html): every check passes
- [Report of a JavaScript-only page](/reports/spa-shell.html): an empty shell without JavaScript
- [Source code](https://github.com/issamYahiaoui/ai-crawl-readiness)
LLMS

{
  echo "User-agent: *"
  echo "Allow: /"
  if [ -n "${SITE_URL:-}" ]; then echo; echo "Sitemap: ${SITE_URL%/}/sitemap.xml"; fi
} > "$dist/robots.txt"
if [ -n "${SITE_URL:-}" ]; then
  base=${SITE_URL%/}
  cat > "$dist/sitemap.xml" <<XML
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>$base/</loc><lastmod>$updated</lastmod></url>
  <url><loc>$base/playground</loc><lastmod>$updated</lastmod></url>
  <url><loc>$base/reports/good.html</loc></url>
  <url><loc>$base/reports/spa-shell.html</loc></url>
  <url><loc>$base/reports/partial.html</loc></url>
</urlset>
XML
fi
echo "site built in $dist"
