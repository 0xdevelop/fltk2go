#!/bin/bash
# 0 仅排队失败，1 确有其他失败，2 接口不可读。
set -euo pipefail

jobs="$(gh api "repos/{owner}/{repo}/actions/runs/$1/attempts/$2/jobs?per_page=100" --jq '.jobs[] | "\(.id) \(.conclusion) \(.runner_id // 0)"')" || exit 2
queued=0
while read -r id conclusion runner; do
    case "$conclusion" in
        success | skipped) continue ;;
    esac
    [ "$runner" = "0" ] || exit 1
    notes="$(gh api "repos/{owner}/{repo}/check-runs/${id}/annotations" --jq '.[].message')" || exit 2
    case "$notes" in
        *"not acquired by Runner"*) queued=1 ;;
        *) exit 1 ;;
    esac
done <<< "$jobs"
[ "$queued" -eq 1 ]
