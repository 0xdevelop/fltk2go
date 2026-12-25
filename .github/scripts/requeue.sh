#!/bin/bash
# Called by requeue.yml after a run ended without success. Reruns only the jobs
# that no runner picked up; finished platforms are kept. GitHub gives up on a
# queued job after about 15 minutes, so this asks at most about 4 times an hour.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"

# Tests do not hold up a release, so they stop asking for a runner early.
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

# Rerunning the tests of an old commit would cancel those of the newer one.
if [ "$RUN_WORKFLOW" = Test ]; then
    head="$(gh api "repos/${HEAD_REPO}/git/ref/heads/${HEAD_BRANCH}" --jq .object.sha)" || head=""
    if [ "$head" != "$HEAD_SHA" ]; then
        echo "${HEAD_BRANCH} has moved on from ${HEAD_SHA}, not testing it again"
        exit 0
    fi
fi

# Slow down if GitHub ever starts to reject queued jobs right away.
if [ "$RUN_SECONDS" -lt 600 ]; then
    sleep "${REQUEUE_BACKOFF:-300}"
fi

# release.sh may have rerun it in the meantime.
if [ "$(gh api "repos/{owner}/{repo}/actions/runs/${RUN_ID}" --jq .run_attempt)" != "$RUN_ATTEMPT" ]; then
    echo "run ${RUN_ID} is already running again"
    exit 0
fi
gh run rerun "$RUN_ID" --failed
echo "::notice::no runner picked up a job of run ${RUN_ID}, queued it again (attempt $((RUN_ATTEMPT + 1)) of ${max_attempts})"
