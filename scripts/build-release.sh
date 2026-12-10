#!/usr/bin/env bash
# Cross-compiles crawl-ready for the six release targets and writes one archive per target
# plus checksums.txt (SHA-256) into OUT_DIR. semantic-release runs it after it has written
# the new version to internal/version/VERSION, and uploads OUT_DIR to the GitHub Release;
# the Action downloads the archive that matches its runner and checks it against
# checksums.txt.
#
# Usage: scripts/build-release.sh [OUT_DIR]   (default: dist)
set -euo pipefail

out=${1:-dist}
root=$(cd "$(dirname "$0")/.." && pwd)
version=$(tr -d '[:space:]' < "$root/internal/version/VERSION")
targets="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"

command -v zip > /dev/null || { echo "build-release: zip is required" >&2; exit 1; }

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for target in $targets; do
  goos=${target%/*}
  goarch=${target#*/}
  name="crawl-ready_${version}_${goos}_${goarch}"
  exe=crawl-ready
  [ "$goos" = windows ] && exe=crawl-ready.exe
  mkdir -p "$work/$name"
  (cd "$root" && CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch \
    go build -trimpath -ldflags "-s -w" -o "$work/$name/$exe" ./cmd/crawl-ready)
  cp "$root/LICENSE" "$root/README.md" "$work/$name/"
  if [ "$goos" = windows ]; then
    (cd "$work/$name" && zip -q -X "$out/$name.zip" "$exe" LICENSE README.md)
  else
    tar -C "$work/$name" -czf "$out/$name.tar.gz" "$exe" LICENSE README.md
  fi
  echo "built $name"
done

(cd "$out" && sha256sum -- *.tar.gz *.zip > checksums.txt)
echo "wrote $(wc -l < "$out/checksums.txt") archives and checksums.txt to $out"
