#!/usr/bin/env bash
# Tests scripts/action-install.sh against a fake release on disk (file:// URLs): the
# archive for each runner is picked and unpacked, and a bad checksum, a missing entry,
# a missing release and an unknown runner all fail.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
install="$here/action-install.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0

# A fake release v1.2.3 with a script standing in for the binary.
rel="$work/release/v1.2.3"
mkdir -p "$rel" "$work/pkg"
printf '#!/bin/sh\necho fake crawl-ready\n' > "$work/pkg/crawl-ready"
cp "$work/pkg/crawl-ready" "$work/pkg/crawl-ready.exe"
for t in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64; do
  tar -C "$work/pkg" -czf "$rel/crawl-ready_1.2.3_$t.tar.gz" crawl-ready
done
for t in windows_amd64 windows_arm64; do
  (cd "$work/pkg" && zip -q "$rel/crawl-ready_1.2.3_$t.zip" crawl-ready.exe)
done
(cd "$rel" && sha256sum -- *.tar.gz *.zip > checksums.txt)

run() { # os arch version dest
  RUNNER_OS=$1 RUNNER_ARCH=$2 VERSION=$3 DEST="$work/$4" \
    RELEASE_URL="file://$work/release" bash "$install" 2> "$work/stderr"
}
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1" >&2; sed 's/^/     /' "$work/stderr" >&2; fails=$((fails + 1)); }

expect_binary() { # name os arch version exe
  local bin
  if bin=$(run "$2" "$3" "$4" "$1") && [ "$bin" = "$work/$1/$5" ] &&
    [ "$("$bin")" = "fake crawl-ready" ]; then ok "$1"; else bad "$1"; fi
}
expect_error() { # name message os arch version
  if run "$3" "$4" "$5" "$1" > /dev/null; then
    bad "$1 (succeeded)"
  elif grep -qF "$2" "$work/stderr"; then ok "$1"; else bad "$1 (wrong message)"; fi
}

expect_binary linux-x64 Linux X64 1.2.3 crawl-ready
expect_binary linux-arm64 Linux ARM64 1.2.3 crawl-ready
expect_binary macos-arm64 macOS ARM64 1.2.3 crawl-ready
expect_binary windows-x64 Windows X64 1.2.3 crawl-ready.exe
expect_binary v-prefix Linux X64 v1.2.3 crawl-ready

expect_error missing-release "could not download" Linux X64 9.9.9
expect_error unknown-os "no release build for runner OS" FreeBSD X64 1.2.3
expect_error unknown-arch "no release build for runner arch" Linux ARM 1.2.3

# The default version is the one in internal/version/VERSION; it is not in the fake release.
want=$(tr -d '[:space:]' < "$here/../internal/version/VERSION")
expect_error default-version "crawl-ready_${want}_linux_amd64.tar.gz" Linux X64 ""

cp "$rel/checksums.txt" "$work/checksums.bak"
grep -v linux_amd64 "$work/checksums.bak" > "$rel/checksums.txt"
expect_error missing-entry "checksums.txt has no entry" Linux X64 1.2.3
cp "$work/checksums.bak" "$rel/checksums.txt"

echo tampered >> "$rel/crawl-ready_1.2.3_linux_amd64.tar.gz"
expect_error tampered-archive "checksum mismatch" Linux X64 1.2.3

if [ "$fails" -ne 0 ]; then
  echo "$fails failed" >&2
  exit 1
fi
echo "all action-install tests passed"
