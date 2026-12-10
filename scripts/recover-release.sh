#!/usr/bin/env bash
# Publishes a version that was tagged but never released. semantic-release pushes the
# release commit and tag before it creates the GitHub Release; if the run stops in
# between (a failed push of its git note, a GitHub outage), the next run starts after
# that tag and the version is never published. The release job runs this first: when
# the newest version tag reachable from HEAD has no GitHub Release, it builds that
# tag's archives, publishes the release with its CHANGELOG section, and moves v0.
#
# Environment: GITHUB_REPOSITORY, GH_TOKEN; GITHUB_OUTPUT receives version=<version>
# when a release was published. DRY_RUN=1 prints what would be published instead.
set -euo pipefail

repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}
tag=$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' HEAD 2> /dev/null || true)
if [ -z "$tag" ] || [ "$tag" = v0.0.0 ]; then
  echo "no released version before HEAD"
  exit 0
fi
if lookup=$(gh api "repos/$repo/releases/tags/$tag" --jq .id 2>&1); then
  echo "$tag already has a GitHub Release"
  exit 0
elif ! grep -q 'HTTP 404' <<< "$lookup"; then
  echo "::error::could not look up the release of $tag: $lookup" >&2
  exit 1
fi
if ! git cat-file -e "$tag:scripts/build-release.sh" 2> /dev/null; then
  echo "::warning::$tag has no GitHub Release and predates release archives; publish it by hand"
  exit 0
fi

version=${tag#v}
work=$(mktemp -d)
cleanup() {
  git worktree remove --force "$work/src" > /dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

# The CHANGELOG section of this version: from its heading to the next version heading.
git show "$tag:CHANGELOG.md" | awk -v v="$version" '
  /^#+ \[/ { if (found) exit; if (index($0, "[" v "]")) { found = 1; next } }
  found { print }
' > "$work/notes.md"
[ -s "$work/notes.md" ] || echo "Release $tag." > "$work/notes.md"

git worktree add --detach "$work/src" "$tag" > /dev/null
"$work/src/scripts/build-release.sh" "$work/dist"

echo "::notice title=Recovering $tag::$tag was tagged without a GitHub Release; publishing it now"
if [ "${DRY_RUN:-}" = 1 ]; then
  echo "would publish $tag with:"
  ls "$work/dist"
  cat "$work/notes.md"
  exit 0
fi
gh release create "$tag" --repo "$repo" --verify-tag --title "$tag" \
  --notes-file "$work/notes.md" "$work"/dist/*
git tag -f v0 "$tag^{commit}"
git push -f origin v0
if [ -n "${GITHUB_OUTPUT:-}" ]; then echo "version=$version" >> "$GITHUB_OUTPUT"; fi
