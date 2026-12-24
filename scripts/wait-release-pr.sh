#!/usr/bin/env bash
set -euo pipefail

: "${GH_REPO:?}" "${GITHUB_OUTPUT:?}"
wait_seconds="${WAIT_SECONDS:-3600}"
poll_seconds="${POLL_SECONDS:-30}"

candidates() {
    gh api "repos/$GH_REPO/pulls?state=open&base=main&per_page=100" --jq '
        sort_by(.number) | .[]
        | select(.head.repo.full_name == env.GH_REPO and .user.type == "Bot")
        | select(.head.ref | startswith("release-please--branches--main--components--"))
        | select(.head.ref | endswith("--components--docker-sandbox") | not)
        | "\(.number) \(.head.sha)"'
}

result() {
    gh api "repos/$GH_REPO/commits/$1/check-runs?check_name=CI%20Success&per_page=100" --jq '
        .check_runs | sort_by(.started_at) | last
        | if . == null or .status != "completed" then "pending" else .conclusion end'
}

deadline=$((SECONDS + wait_seconds))
while :; do
    open="$(candidates)"
    if [ -z "$open" ]; then
        echo "no release pull request is open"
        exit 0
    fi
    pending=0
    failed=""
    while read -r number sha; do
        state="$(result "$sha")"
        case "$state" in
        success)
            {
                echo "number=$number"
                echo "sha=$sha"
            } >>"$GITHUB_OUTPUT"
            exit 0
            ;;
        pending) pending=1 ;;
        *) failed="$failed #$number($state)" ;;
        esac
    done <<<"$open"
    if [ "$pending" = 0 ] || [ "$SECONDS" -ge "$deadline" ]; then
        break
    fi
    sleep "$poll_seconds"
done

echo "::error::no release pull request passed CI.${failed:+ Failed:$failed.} Re-run the failed CI jobs on the pull request, then re-run this job."
exit 1
