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
    [ "$SOURCE_SHA" = "$(git rev-parse origin/main)" ] || fail "local main is not origin/main"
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

wait_run() {
    local run_id="$1"
    gh run watch "$run_id" --exit-status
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
    local path
    local allowed='^(libs/fltk/include/|libs/fltk/darwin/universal/|libs/fltk/windows/amd64/|libs/fltk/linux/amd64/|libs/fltk/linux/arm64/|fltk_bridge/cgo_darwin_universal\.go$|fltk_bridge/cgo_windows_amd64\.go$|fltk_bridge/cgo_linux_amd64\.go$|fltk_bridge/cgo_linux_arm64\.go$)'
    while IFS= read -r path; do
        [ -n "$path" ] || continue
        printf '%s\n' "$path" | grep -Eq "$allowed" || fail "unexpected path between source and main: $path"
    done < <(git diff --no-renames --name-only "$SOURCE_SHA" "$FINAL_SHA")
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

need_cmd git
need_cmd gh
need_cmd go

gh auth status >/dev/null
require_clean_main
require_author

REQUEST_ID="$(date -u +%Y%m%d%H%M%S)-$$"

echo "[release] source ${SOURCE_SHA}"
echo "[release] request ${REQUEST_ID}"

gh workflow run "$WORKFLOW" --ref main -f "source_sha=${SOURCE_SHA}" -f "request_id=${REQUEST_ID}" -f "author_name=${AUTHOR_NAME}" -f "author_email=${AUTHOR_EMAIL}"
find_prebuild_run
echo "[release] prebuild run ${RUN_ID}"
wait_run "$RUN_ID"

require_verified_sha
require_local_unchanged
git fetch origin "$FINAL_SHA"
git merge-base --is-ancestor "$SOURCE_SHA" "$FINAL_SHA" || fail "prebuild commits are not based on ${SOURCE_SHA}"
require_only_fltk_paths
git fetch origin main
[ "$(git rev-parse origin/main)" = "$FINAL_SHA" ] || fail "origin/main moved after verify"
git merge --ff-only "$FINAL_SHA"
[ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main after prebuild"
[ -z "$(git status --porcelain)" ] || fail "worktree is not clean after prebuild"
[ "$(git rev-parse HEAD)" = "$FINAL_SHA" ] || fail "local main is not the verified commit"
require_committed_libs
require_previous_tag

git fetch origin main
[ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main before git_tag.sh"
[ -z "$(git status --porcelain)" ] || fail "worktree is not clean before git_tag.sh"
[ "$(git rev-parse HEAD)" = "$FINAL_SHA" ] || fail "local main is not the verified commit before git_tag.sh"
[ "$(git rev-parse origin/main)" = "$FINAL_SHA" ] || fail "origin/main moved after prebuild"

./git_tag.sh

TAG="$(grep ProjectVersion ./config/config.go | awk -F '"' '{print $2}')"
TAG_SHA="$(git rev-parse HEAD)"
REMOTE_TAG_SHA="$(git ls-remote origin "refs/tags/${TAG}" | awk '{print $1}')"
[ "$REMOTE_TAG_SHA" = "$TAG_SHA" ] || fail "remote tag ${TAG} does not point at ${TAG_SHA}"
echo "[release] tag ${TAG} ${TAG_SHA}"
RELEASE_RUN="$(find_release_run "$TAG" "$TAG_SHA")"
echo "[release] release run ${RELEASE_RUN}"
wait_run "$RELEASE_RUN"
echo "[release] completed ${TAG}"
