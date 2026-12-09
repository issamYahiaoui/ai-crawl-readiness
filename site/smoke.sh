#!/usr/bin/env bash
# Smoke test of the deployed site: the page serves the released version, the media
# is there, crawl-ready itself rates the live page at 80 or more, the fetch
# endpoint refuses private addresses and reads public ones, and the playground
# works in a browser.
set -euo pipefail
url=${1:?site URL}
version=${2:?released version}
url=${url%/}
fail() { echo "::error title=Smoke test failed::$*"; exit 1; }
[ -n "$url" ] || fail "no deploy URL"

# A new deploy takes a little while to reach every edge location, so wait until
# the page answers with the released version, for up to three minutes.
for attempt in $(seq 1 18); do
  if curl -fsS -H 'cache-control: no-cache' "$url/" -o /tmp/index.html && grep -q "open-door/$version" /tmp/index.html; then break; fi
  [ "$attempt" = 18 ] && fail "$url/ does not show version $version after three minutes"
  sleep 10
done
# A file added in this release can reach an edge location after the page does, so
# each one gets up to a minute before it counts as missing.
for path in demo.gif walkthrough.mp4 reports/good.html reports/site.html llms.txt robots.txt playground playground/crawl-ready.wasm playground/presets.json; do
  for attempt in $(seq 1 6); do
    if curl -fsSL -H 'cache-control: no-cache' -o /dev/null "$url/$path"; then break; fi
    [ "$attempt" = 6 ] && fail "$url/$path is missing after a minute"
    sleep 10
  done
done
make build >/dev/null
./bin/crawl-ready --min-score 80 "$url/" || fail "crawl-ready scored $url/ below 80"
api() { curl -sS -X POST -H 'content-type: application/json' -d "{\"url\": \"$1\"}" "$url/api/fetch"; }
api "http://169.254.169.254/latest/meta-data/" | grep -q "private or internal" || fail "/api/fetch did not refuse the metadata address"
api "http://127.0.0.1/" | grep -q "private or internal" || fail "/api/fetch did not refuse loopback"
api "https://example.com/" | grep -q '"status":200' || fail "/api/fetch could not read https://example.com/"
(cd site && pnpm exec playwright install --with-deps chromium >/dev/null && BASE_URL="$url" pnpm e2e --trace off --project desktop) ||
  fail "the live playground failed its browser test"
echo "smoke test passed for $url"
