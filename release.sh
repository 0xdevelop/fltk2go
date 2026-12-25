#!/bin/bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

WORKFLOW="fltk_prebuild.yml"
RELEASE_WORKFLOW="release.yml"
SOURCE_SHA=""
REQUEST_ID=""
RUN_ID=""
FINAL_SHA=""
AUTHOR_NAME=""
AUTHOR_EMAIL=""
RESUME=0
RESUME_RUN_ID=""

# A hosted runner that never picks up a job is cancelled by GitHub after about
# 15 minutes. Only that case is retried automatically.
QUEUE_RETRIES="${FLTK2GO_RELEASE_QUEUE_RETRIES:-6}"
QUEUE_WAIT="${FLTK2GO_RELEASE_QUEUE_WAIT:-300}"
POLL_WAIT="${FLTK2GO_RELEASE_POLL_WAIT:-2}"

usage() {
    cat <<'EOF'
usage:
  ./release.sh                    start a new release
  ./release.sh --resume [run-id]  continue an interrupted release; only failed jobs run again
EOF
}

fail() {
    echo "[err] $*" >&2
    exit 1
}

need_cmd() {
    command -v "$1" >/dev/null 2>&1 || fail "missing command: $1"
}

require_clean_main() {
    local branch
    branch="$(git rev-parse --abbrev-ref HEAD)"
    [ "$branch" = "main" ] || fail "release requires branch main, got $branch"
    [ -z "$(git status --porcelain)" ] || fail "worktree is not clean"
    git fetch origin main
    SOURCE_SHA="$(git rev-parse HEAD)"
    [ "$SOURCE_SHA" = "$(git rev-parse origin/main)" ] || fail "local main is not origin/main; to continue an interrupted release run ./release.sh --resume"
}

require_author() {
    AUTHOR_NAME="$(git config --get user.name || true)"
    AUTHOR_EMAIL="$(git config --get user.email || true)"
    [ -n "$AUTHOR_NAME" ] || fail "git user.name is required"
    [ -n "$AUTHOR_EMAIL" ] || fail "git user.email is required"
}

find_prebuild_run() {
    local attempt=0
    local found=""
    while [ "$attempt" -lt 30 ]; do
        found="$(gh run list --workflow "$WORKFLOW" --limit 20 --json databaseId,displayTitle,headSha,event --jq ".[] | select(.displayTitle == \"fltk-prebuild ${REQUEST_ID}\" and .headSha == \"${SOURCE_SHA}\" and .event == \"workflow_dispatch\") | .databaseId" | head -n 1)"
        if [ -n "$found" ]; then
            RUN_ID="$found"
            return 0
        fi
        attempt=$((attempt + 1))
        sleep 2
    done
    fail "prebuild run not found for ${REQUEST_ID}"
}

run_api() {
    gh api "repos/{owner}/{repo}/actions/runs/$1" --jq "$2"
}

# Succeeds only when every unfinished job was never picked up by a runner.
# Jobs cancelled by a real failure also have no runner, so the annotation decides.
only_queue_failures() {
    local jobs id conclusion runner notes
    local queued=0
    jobs="$(gh api "repos/{owner}/{repo}/actions/runs/$1/jobs?filter=latest&per_page=100" --jq '.jobs[] | "\(.id) \(.conclusion) \(.runner_id // 0)"')" || return 1
    while read -r id conclusion runner; do
        case "$conclusion" in
            success | skipped) continue ;;
        esac
        [ "$runner" = "0" ] || return 1
        notes="$(gh api "repos/{owner}/{repo}/check-runs/${id}/annotations" --jq '.[].message')" || return 1
        case "$notes" in
            *"not acquired by Runner"*) queued=1 ;;
            *) return 1 ;;
        esac
    done <<< "$jobs"
    [ "$queued" -eq 1 ]
}

# Reruns failed jobs of the given attempt, then waits for the next attempt to
# appear. Does nothing if someone already reran it.
rerun_failed() {
    local run_id="$1"
    local attempt="$2"
    local tries=0
    local now
    now="$(run_api "$run_id" .run_attempt)" || fail_resumable "$run_id" "cannot read the run"
    if [ "$now" = "$attempt" ]; then
        gh run rerun "$run_id" --failed || fail_resumable "$run_id" "cannot rerun failed jobs"
    fi
    while [ "$tries" -lt 30 ]; do
        now="$(run_api "$run_id" .run_attempt)" || now="$attempt"
        [ "$now" = "$attempt" ] || return 0
        tries=$((tries + 1))
        sleep "$POLL_WAIT"
    done
    fail_resumable "$run_id" "rerun did not start"
}

fail_resumable() {
    echo "[release] continue with: ./release.sh --resume $1" >&2
    fail "$2"
}

wait_run() {
    local run_id="$1"
    local retries=0
    local errors=0
    local state attempt
    while true; do
        # The watch may also stop on a network error, so its result is not used.
        gh run watch "$run_id" --exit-status || true
        if ! state="$(run_api "$run_id" '"\(.status) \(.conclusion) \(.run_attempt)"')"; then
            errors=$((errors + 1))
            [ "$errors" -lt 30 ] || fail_resumable "$run_id" "cannot read run ${run_id}"
            sleep "$POLL_WAIT"
            continue
        fi
        errors=0
        attempt="${state##* }"
        case "$state" in
            "completed success "*) return 0 ;;
            "completed "*) ;;
            *)
                sleep "$POLL_WAIT"
                continue
                ;;
        esac
        only_queue_failures "$run_id" || fail_resumable "$run_id" "run ${run_id} failed, see: gh run view ${run_id} --log-failed"
        [ "$retries" -lt "$QUEUE_RETRIES" ] || fail_resumable "$run_id" "no runner available after ${retries} retries"
        retries=$((retries + 1))
        echo "[release] no runner picked up the job, retry ${retries}/${QUEUE_RETRIES} in ${QUEUE_WAIT}s"
        sleep "$QUEUE_WAIT"
        rerun_failed "$run_id" "$attempt"
    done
}

require_previous_tag() {
    local tag
    tag="$(./git_tag.sh -get_pre_del_tag_name | awk '{print $NF}')"
    [ -n "$tag" ] || fail "cannot read previous tag name"
    case "$tag" in
        v*) ;;
        *) tag="v${tag}" ;;
    esac
    if git rev-parse -q --verify "refs/tags/${tag}" >/dev/null; then
        return 0
    fi
    git fetch origin "refs/tags/${tag}:refs/tags/${tag}" || fail "local tag ${tag} is missing; git_tag.sh deletes it after push"
}

require_only_fltk_paths() {
    local target="$1"
    local path
    local allowed='^(libs/fltk/include/|libs/fltk/darwin/universal/|libs/fltk/windows/amd64/|libs/fltk/linux/amd64/|libs/fltk/linux/arm64/|fltk_bridge/cgo_darwin_universal\.go$|fltk_bridge/cgo_windows_amd64\.go$|fltk_bridge/cgo_linux_amd64\.go$|fltk_bridge/cgo_linux_arm64\.go$)'
    while IFS= read -r path; do
        [ -n "$path" ] || continue
        printf '%s\n' "$path" | grep -Eq "$allowed" || fail "unexpected path between source and main: $path"
    done < <(git diff --no-renames --name-only "$SOURCE_SHA" "$target")
}

require_committed_libs() {
    go run ./fltk_build/check_prebuild.go ./fltk_build/include_hash.go revisions .
}

require_verified_sha() {
    local names
    local sha=""
    local name
    local platform
    local this
    local seen_darwin=0
    local seen_windows=0
    local seen_linux_amd64=0
    local seen_linux_arm64=0
    names="$(gh run view "$RUN_ID" --json jobs --jq '.jobs[] | select(.conclusion == "success") | .name')"
    while IFS= read -r name; do
        case "$name" in
            verify\ * )
                platform="${name#verify }"
                platform="${platform% *}"
                this="${name##* }"
                printf '%s\n' "$this" | grep -Eq '^[0-9a-f]{40}$' || fail "verified sha is not a commit id: ${name}"
                case "$platform" in
                    darwin-universal)
                        [ "$seen_darwin" -eq 0 ] || fail "duplicate verify job for darwin-universal"
                        seen_darwin=1
                        ;;
                    windows-amd64)
                        [ "$seen_windows" -eq 0 ] || fail "duplicate verify job for windows-amd64"
                        seen_windows=1
                        ;;
                    linux-amd64)
                        [ "$seen_linux_amd64" -eq 0 ] || fail "duplicate verify job for linux-amd64"
                        seen_linux_amd64=1
                        ;;
                    linux-arm64)
                        [ "$seen_linux_arm64" -eq 0 ] || fail "duplicate verify job for linux-arm64"
                        seen_linux_arm64=1
                        ;;
                    *)
                        fail "unexpected verify job: ${name}"
                        ;;
                esac
                if [ -z "$sha" ]; then
                    sha="$this"
                elif [ "$sha" != "$this" ]; then
                    fail "verify jobs did not use the same commit"
                fi
                ;;
        esac
    done <<< "$names"
    [ "$seen_darwin" -eq 1 ] && [ "$seen_windows" -eq 1 ] && [ "$seen_linux_amd64" -eq 1 ] && [ "$seen_linux_arm64" -eq 1 ] || fail "verify jobs are incomplete"
    FINAL_SHA="$sha"
}

require_local_unchanged() {
    [ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main"
    [ -z "$(git status --porcelain)" ] || fail "worktree is not clean"
    if [ "$RESUME" -eq 1 ]; then
        # Library commits may already have been pulled.
        git merge-base --is-ancestor "$SOURCE_SHA" HEAD || fail "local main is older than ${SOURCE_SHA}"
        git merge-base --is-ancestor HEAD origin/main || fail "local main has commits that are not on origin/main"
        return 0
    fi
    [ "$(git rev-parse HEAD)" = "$SOURCE_SHA" ] || fail "local main moved during prebuild"
}

find_release_run() {
    local tag="$1"
    local sha="$2"
    local attempt=0
    local found=""
    while [ "$attempt" -lt 30 ]; do
        found="$(gh run list --workflow "$RELEASE_WORKFLOW" --limit 20 --json databaseId,headBranch,headSha,event --jq ".[] | select(.headBranch == \"${tag}\" and .headSha == \"${sha}\" and .event == \"push\") | .databaseId" | head -n 1)"
        if [ -n "$found" ]; then
            echo "$found"
            return 0
        fi
        attempt=$((attempt + 1))
        sleep 2
    done
    fail "release run not found for ${tag}"
}

start_prebuild() {
    require_clean_main
    require_author
    REQUEST_ID="$(date -u +%Y%m%d%H%M%S)-$$"
    echo "[release] source ${SOURCE_SHA}"
    echo "[release] request ${REQUEST_ID}"
    gh workflow run "$WORKFLOW" --ref main -f "source_sha=${SOURCE_SHA}" -f "request_id=${REQUEST_ID}" -f "author_name=${AUTHOR_NAME}" -f "author_email=${AUTHOR_EMAIL}"
    find_prebuild_run
    echo "[release] prebuild run ${RUN_ID}"
}

latest_run() {
    local prebuild release
    prebuild="$(gh run list --workflow "$WORKFLOW" --event workflow_dispatch --limit 1 --json databaseId,createdAt --jq '.[] | "\(.createdAt) \(.databaseId)"')" || return 1
    release="$(gh run list --workflow "$RELEASE_WORKFLOW" --event push --limit 1 --json databaseId,createdAt --jq '.[] | "\(.createdAt) \(.databaseId)"')" || return 1
    printf '%s\n%s\n' "$prebuild" "$release" | sort | tail -n 1 | awk '{print $2}'
}

# An explicit resume reruns failed jobs whatever the reason was.
resume_run() {
    local run_id="$1"
    local state
    state="$(run_api "$run_id" '"\(.status) \(.conclusion) \(.run_attempt)"')" || fail "cannot read run ${run_id}"
    case "$state" in
        "completed success "*) ;;
        "completed "*) rerun_failed "$run_id" "${state##* }" ;;
    esac
}

wait_release() {
    local run_id="$1"
    local tag="$2"
    echo "[release] release run ${run_id}"
    wait_run "$run_id"
    echo "[release] completed ${tag}"
}

finish_prebuild() {
    wait_run "$RUN_ID"

    require_verified_sha
    git fetch origin main
    require_local_unchanged
    git fetch origin "$FINAL_SHA"
    git merge-base --is-ancestor "$SOURCE_SHA" "$FINAL_SHA" || fail "prebuild commits are not based on ${SOURCE_SHA}"
    require_only_fltk_paths "$FINAL_SHA"
    [ "$(git rev-parse origin/main)" = "$FINAL_SHA" ] || fail "origin/main moved after verify"
    git merge --ff-only "$FINAL_SHA"
    [ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main after prebuild"
    [ -z "$(git status --porcelain)" ] || fail "worktree is not clean after prebuild"
    [ "$(git rev-parse HEAD)" = "$FINAL_SHA" ] || fail "local main is not the verified commit"
    require_committed_libs
    require_previous_tag
}

tag_and_release() {
    local tag tag_sha remote_tag_sha release_run
    git fetch origin main
    [ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main before git_tag.sh"
    [ -z "$(git status --porcelain)" ] || fail "worktree is not clean before git_tag.sh"
    [ "$(git rev-parse HEAD)" = "$FINAL_SHA" ] || fail "local main is not the verified commit before git_tag.sh"
    [ "$(git rev-parse origin/main)" = "$FINAL_SHA" ] || fail "origin/main moved after prebuild"

    ./git_tag.sh

    tag="$(grep ProjectVersion ./config/config.go | awk -F '"' '{print $2}')"
    tag_sha="$(git rev-parse HEAD)"
    remote_tag_sha="$(git ls-remote origin "refs/tags/${tag}" | awk '{print $1}')"
    [ "$remote_tag_sha" = "$tag_sha" ] || fail "remote tag ${tag} does not point at ${tag_sha}"
    echo "[release] tag ${tag} ${tag_sha}"
    release_run="$(find_release_run "$tag" "$tag_sha")"
    wait_release "$release_run" "$tag"
}

resume_release() {
    local path tag
    RUN_ID="$RESUME_RUN_ID"
    if [ -z "$RUN_ID" ]; then
        RUN_ID="$(latest_run)" || fail "cannot list runs"
        [ -n "$RUN_ID" ] || fail "no run to resume"
    fi
    path="$(run_api "$RUN_ID" '.path')" || fail "cannot read run ${RUN_ID}"
    path="${path%%@*}"
    case "${path##*/}" in
        "$RELEASE_WORKFLOW")
            # The tag is already pushed; only its release run is left.
            tag="$(run_api "$RUN_ID" .head_branch)" || fail "cannot read run ${RUN_ID}"
            resume_run "$RUN_ID"
            wait_release "$RUN_ID" "$tag"
            ;;
        "$WORKFLOW")
            SOURCE_SHA="$(run_api "$RUN_ID" .head_sha)" || fail "cannot read run ${RUN_ID}"
            echo "[release] resume prebuild run ${RUN_ID}, source ${SOURCE_SHA}"
            git fetch origin main
            require_local_unchanged
            require_only_fltk_paths origin/main
            resume_run "$RUN_ID"
            finish_prebuild
            tag_and_release
            ;;
        *)
            fail "run ${RUN_ID} is not a release run"
            ;;
    esac
}

case "${1:-}" in
    "") [ "$#" -eq 0 ] || { usage >&2; exit 2; } ;;
    --resume)
        [ "$#" -le 2 ] || { usage >&2; exit 2; }
        RESUME=1
        RESUME_RUN_ID="${2:-}"
        case "$RESUME_RUN_ID" in
            *[!0-9]*) fail "run id must be a number: ${RESUME_RUN_ID}" ;;
        esac
        ;;
    -h | --help)
        usage
        exit 0
        ;;
    *)
        usage >&2
        exit 2
        ;;
esac

need_cmd git
need_cmd gh
need_cmd go

gh auth status >/dev/null
if [ "$RESUME" -eq 1 ]; then
    resume_release
else
    start_prebuild
    finish_prebuild
    tag_and_release
fi
