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

for attempt in 1 2 3 4 5 6; do
  if curl -fsS "$url/" -o /tmp/index.html; then break; fi
  [ "$attempt" = 6 ] && fail "$url/ did not answer"
  sleep 10
done
grep -q "open-door/$version" /tmp/index.html || fail "$url/ does not show version $version"
for path in demo.gif walkthrough.mp4 reports/good.html llms.txt robots.txt playground playground/crawl-ready.wasm playground/presets.json; do
  curl -fsS -o /dev/null "$url/$path" || fail "$url/$path is missing"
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
