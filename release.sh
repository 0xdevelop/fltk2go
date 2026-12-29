#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ ${1:-} != --resume ]]; then exec bash ./git_tag.sh "$@"; fi
[[ $# -le 2 ]] || exit 2
if ! command -v gh >/dev/null; then
    echo '在 Actions → Release_Build 打开原运行，选择 Re-run failed jobs。'
    exit 1
fi
run=${2:-}
if [[ -z $run ]]; then
    run=$(gh run list --workflow release.yml --branch main --event push --limit 1 --json databaseId --jq '.[0].databaseId')
fi
[[ $run =~ ^[0-9]+$ ]] || exit 2
source_sha=$(gh run view "$run" --json workflowName,headBranch,headSha,conclusion \
    --jq 'select(.workflowName=="Release_Build" and .headBranch=="main" and (.conclusion=="failure" or .conclusion=="cancelled")) | .headSha')
[[ $source_sha =~ ^[0-9a-f]{40}$ ]] || exit 1
git fetch --no-tags origin main
bash .github/scripts/fltk.sh guard "$source_sha" "$(git rev-parse FETCH_HEAD)"
gh run rerun "$run" --failed
