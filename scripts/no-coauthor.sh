#!/usr/bin/env bash
# Fails when a commit has a co-author, or an AI assistant as author or committer.
#
#   scripts/no-coauthor.sh                check every commit reachable from HEAD
#   scripts/no-coauthor.sh <range>        check a range, e.g. origin/master..HEAD
#   scripts/no-coauthor.sh --msg <file>   check one commit message (the commit-msg hook)
set -euo pipefail

trailer='^[[:space:]]*co-?authored-?by[[:space:]]*:'
ai='^(author|committer): .*(claude|anthropic|copilot|openai|codex|cursor|gemini)'

if [ "${1:-}" = --msg ]; then
  if grep -Eiq "$trailer" "$2"; then
    echo "Commits in this repository have no co-authors. Remove the Co-authored-by line and commit again." >&2
    exit 1
  fi
  exit 0
fi

fail=0
while IFS= read -r -d '' rec; do
  if grep -Eiq "$trailer|$ai" <<<"${rec#*$'\n'}"; then
    echo "${rec%%$'\n'*}: has a co-author, or an AI assistant as author or committer" >&2
    fail=1
  fi
done < <(git log -z --format='%H%nauthor: %an <%ae>%ncommitter: %cn <%ce>%n%B' "${1:-HEAD}")
if [ "$fail" -ne 0 ]; then
  echo "Rewrite these commits (see CONTRIBUTING.md)." >&2
  exit 1
fi
echo "no commit has a co-author"
