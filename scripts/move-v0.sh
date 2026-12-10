#!/usr/bin/env bash
# Points the moving v0 tag, which workflows pin with @v0, at a release tag.
#
# GitHub refuses to let the workflow token update a ref when the update changes files
# under .github/workflows, but it lets it create a ref at a commit already on main. So
# when the forced update is refused, v0 is deleted and created again; if creating it
# fails, it is restored where it was. Either way the release stays published: at worst
# v0 keeps pointing at the previous release, which still works, and the run warns.
#
# Usage: scripts/move-v0.sh <release tag>
set -uo pipefail

tag=${1:?release tag}
new=$(git rev-parse "$tag^{commit}") || exit 1
old=$(git ls-remote origin refs/tags/v0 | cut -f1)

if git push -f origin "$new:refs/tags/v0"; then
  echo "v0 now points at $tag"
  exit 0
fi
if [ -n "$old" ] && ! git push origin :refs/tags/v0; then
  echo "::warning title=v0 not moved::could not move v0 to $tag; it still points at $old"
  exit 0
fi
if git push origin "$new:refs/tags/v0"; then
  echo "v0 recreated at $tag"
  exit 0
fi
if [ -n "$old" ] && git push origin "$old:refs/tags/v0"; then
  echo "::warning title=v0 not moved::could not move v0 to $tag; restored it at $old"
  exit 0
fi
echo "::error title=v0 missing::v0 could not be recreated; push it at $tag by hand"
exit 1
