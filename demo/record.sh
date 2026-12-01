#!/usr/bin/env bash
# Regenerates assets/demo.gif, assets/demo.png and docs/walkthrough.mp4 from the
# tapes in this directory. Needs vhs, ttyd, ffmpeg and jq; run through `make demo`.
set -euo pipefail
cd "$(dirname "$0")/.."

go build -o bin/fixtureserve ./tools/fixtureserve
export PATH="$PWD/bin:$PATH"

pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true; rm -f report.html' EXIT
port=8081
for site in good spa-shell partial blocked; do
  fixtureserve -site "$site" -addr "127.0.0.1:$port" 2>/dev/null &
  pids+=($!)
  port=$((port + 1))
done
for port in 8081 8082 8083 8084; do
  until fixtureserve -check "http://127.0.0.1:$port/"; do sleep 0.2; done
done

mkdir -p demo/out docs
vhs demo/demo.tape
vhs demo/walkthrough.tape
# Re-encode for browsers and GitHub: H.264, yuv420p, moov atom first.
ffmpeg -y -loglevel error -i demo/out/walkthrough.mp4 -c:v libx264 -pix_fmt yuv420p -crf 28 -preset slow -movflags +faststart docs/walkthrough.mp4
ls -la assets/demo.gif assets/demo.png docs/walkthrough.mp4
