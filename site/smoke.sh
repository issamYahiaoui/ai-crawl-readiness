#!/usr/bin/env bash
# Smoke test of the deployed site: the page serves the released version, the media
# is there, and crawl-ready itself rates the live page at 80 or more.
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
for path in demo.gif walkthrough.mp4 reports/good.html llms.txt robots.txt; do
  curl -fsS -o /dev/null "$url/$path" || fail "$url/$path is missing"
done
make build >/dev/null
./bin/crawl-ready --min-score 80 "$url/" || fail "crawl-ready scored $url/ below 80"
echo "smoke test passed for $url"
