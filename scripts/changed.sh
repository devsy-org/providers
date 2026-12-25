#!/usr/bin/env bash
set -euo pipefail
base="${1:-}"
cd "$(dirname "$0")/.."
all="$(for f in */go.mod; do echo "${f%/go.mod}"; done)"
if [[ -z "$base" ]] || ! git cat-file -e "$base^{commit}" 2>/dev/null; then
    selected="$all"
else
    changed="$(git diff --name-only "$base"...HEAD)"
    if grep -qE '^(\.github/(workflows|actions)/|scripts/|lib/|\.golangci\.yaml)' <<<"$changed"; then
        selected="$all"
    else
        selected="$(for p in $all; do if grep -q "^$p/" <<<"$changed"; then echo "$p"; fi; done)"
    fi
fi
jq -R . <<<"$selected" | jq -cs 'map(select(length > 0))'
