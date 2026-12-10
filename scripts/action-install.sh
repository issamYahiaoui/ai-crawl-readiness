#!/usr/bin/env bash
# Downloads the prebuilt crawl-ready for this runner from a GitHub Release, checks it
# against the release's checksums.txt and unpacks it. The Action runs this instead of
# installing Go and building from source.
#
# Environment:
#   VERSION      release to download, without the "v" (default: internal/version/VERSION
#                next to this script, which is the release the Action's ref points at)
#   RELEASE_URL  base URL; archives are read from $RELEASE_URL/v$VERSION/
#   RUNNER_OS    Linux, macOS or Windows (set by GitHub Actions)
#   RUNNER_ARCH  X64 or ARM64 (set by GitHub Actions)
#   DEST         directory to unpack into
# Prints the path of the binary on stdout.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
version=${VERSION:-}
[ -n "$version" ] || version=$(tr -d '[:space:]' < "$root/internal/version/VERSION")
version=${version#v}
release_url=${RELEASE_URL:-https://github.com/issamYahiaoui/ai-crawl-readiness/releases/download}
dest=${DEST:?DEST is required}

case "${RUNNER_OS:-}" in
  Linux) goos=linux ;;
  macOS) goos=darwin ;;
  Windows) goos=windows ;;
  *) echo "::error::crawl-ready has no release build for runner OS '${RUNNER_OS:-}'" >&2; exit 1 ;;
esac
case "${RUNNER_ARCH:-}" in
  X64) goarch=amd64 ;;
  ARM64) goarch=arm64 ;;
  *) echo "::error::crawl-ready has no release build for runner arch '${RUNNER_ARCH:-}'" >&2; exit 1 ;;
esac

ext=tar.gz exe=crawl-ready
if [ "$goos" = windows ]; then ext=zip exe=crawl-ready.exe; fi
archive="crawl-ready_${version}_${goos}_${goarch}.$ext"
base="$release_url/v$version"

mkdir -p "$dest"
cd "$dest"
fetch() { curl -fsSL --retry 3 --retry-delay 2 -o "$2" "$1"; }
fetch "$base/$archive" "$archive" || {
  echo "::error::could not download $base/$archive" >&2
  exit 1
}
fetch "$base/checksums.txt" checksums.txt || {
  echo "::error::could not download $base/checksums.txt" >&2
  exit 1
}

want=$(awk -v f="$archive" '$2 == f || $2 == "*" f { print $1 }' checksums.txt)
if [ -z "$want" ]; then
  echo "::error::checksums.txt has no entry for $archive" >&2
  exit 1
fi
if command -v sha256sum > /dev/null; then
  got=$(sha256sum "$archive" | awk '{ print $1 }')
else
  got=$(shasum -a 256 "$archive" | awk '{ print $1 }')
fi
if [ "$got" != "$want" ]; then
  echo "::error::checksum mismatch for $archive: expected $want, got $got" >&2
  exit 1
fi

if [ "$ext" = zip ]; then
  if command -v unzip > /dev/null; then
    unzip -q -o "$archive" "$exe"
  else
    pwsh -NoProfile -Command "Expand-Archive -Force -Path '$archive' -DestinationPath '.'"
  fi
else
  tar -xzf "$archive" "$exe"
fi
chmod +x "$exe"
rm -f "$archive" checksums.txt
echo "$dest/$exe"
