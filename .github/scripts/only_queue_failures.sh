#!/bin/bash
# usage: only_queue_failures.sh <run-id> <attempt>
# Exit 0: every unfinished job of that attempt was never picked up by a
# runner. Exit 1: something else failed. Exit 2: GitHub could not be read.
set -euo pipefail

jobs="$(gh api "repos/{owner}/{repo}/actions/runs/$1/attempts/$2/jobs?per_page=100" --jq '.jobs[] | "\(.id) \(.conclusion) \(.runner_id // 0)"')" || exit 2
queued=0
while read -r id conclusion runner; do
    case "$conclusion" in
        success | skipped) continue ;;
    esac
    [ "$runner" = "0" ] || exit 1
    # Jobs cancelled by a person or by another job also have no runner, so the
    # annotation decides.
    notes="$(gh api "repos/{owner}/{repo}/check-runs/${id}/annotations" --jq '.[].message')" || exit 2
    case "$notes" in
        *"not acquired by Runner"*) queued=1 ;;
        *) exit 1 ;;
    esac
done <<< "$jobs"
[ "$queued" -eq 1 ]
