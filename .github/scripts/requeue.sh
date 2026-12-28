#!/bin/bash
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"

case "$RUN_WORKFLOW" in
    Test) max_attempts="${REQUEUE_TEST_ATTEMPTS:-4}" ;;
    *) max_attempts="${REQUEUE_RELEASE_ATTEMPTS:-40}" ;;
esac

status=2
for _ in 1 2 3; do
    status=0
    "$here/only_queue_failures.sh" "$RUN_ID" "$RUN_ATTEMPT" || status=$?
    [ "$status" -eq 2 ] || break
    sleep "${REQUEUE_API_WAIT:-10}"
done
case "$status" in
    0) ;;
    1)
        echo "run ${RUN_ID} did not fail because of the runner queue, leaving it alone"
        exit 0
        ;;
    *)
        echo "::error::cannot read the jobs of run ${RUN_ID}"
        exit 1
        ;;
esac

if [ "$RUN_ATTEMPT" -ge "$max_attempts" ]; then
    echo "::warning::no runner for run ${RUN_ID} after ${RUN_ATTEMPT} attempts, giving up"
    exit 0
fi

if [ "$RUN_WORKFLOW" = Test ]; then
    head="$(gh api "repos/${HEAD_REPO}/git/ref/heads/${HEAD_BRANCH}" --jq .object.sha)" || head=""
    if [ "$head" != "$HEAD_SHA" ]; then
        echo "${HEAD_BRANCH} has moved on from ${HEAD_SHA}, not testing it again"
        exit 0
    fi
fi

if [ "$RUN_SECONDS" -lt 600 ]; then
    sleep "${REQUEUE_BACKOFF:-300}"
fi

if [ "$(gh api "repos/{owner}/{repo}/actions/runs/${RUN_ID}" --jq .run_attempt)" != "$RUN_ATTEMPT" ]; then
    echo "run ${RUN_ID} is already running again"
    exit 0
fi
gh run rerun "$RUN_ID" --failed
echo "::notice::no runner picked up a job of run ${RUN_ID}, queued it again (attempt $((RUN_ATTEMPT + 1)) of ${max_attempts})"
