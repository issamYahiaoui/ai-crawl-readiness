#!/usr/bin/env bash
# Fails when a commit subject in base..head is not a conventional commit.
set -euo pipefail
base=${1:?base sha}
head=${2:?head sha}
pattern='^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9._/-]+\))?!?: .+'
status=0
while IFS= read -r subject; do
  case "$subject" in Merge\ *) continue ;; esac
  if ! [[ $subject =~ $pattern ]]; then
    echo "not a conventional commit: $subject" >&2
    status=1
  fi
done < <(git log --format=%s "$base..$head")
exit $status
