#!/bin/bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

WORKFLOW="fltk_prebuild.yml"
RELEASE_WORKFLOW="release.yml"
SOURCE_SHA=""
REQUEST_ID=""
RUN_ID=""
BACKUP_DIR=""
OVERLAID=0
COMMITTED=0

fail() {
    echo "[err] $*" >&2
    exit 1
}

need_cmd() {
    command -v "$1" >/dev/null 2>&1 || fail "missing command: $1"
}

restore_overlay() {
    if [ "$OVERLAID" -ne 1 ] || [ "$COMMITTED" -eq 1 ]; then
        return 0
    fi
    if [ -z "$BACKUP_DIR" ] || [ ! -d "$BACKUP_DIR" ]; then
        return 0
    fi
    echo "[release] restore libs after failed overlay"
    rm -rf libs/fltk/include libs/fltk/darwin/universal libs/fltk/windows/amd64 libs/fltk/linux/amd64 libs/fltk/linux/arm64
    mkdir -p libs/fltk/darwin libs/fltk/windows libs/fltk/linux
    if [ -d "$BACKUP_DIR/include" ]; then
        cp -R "$BACKUP_DIR/include" libs/fltk/include
    fi
    if [ -d "$BACKUP_DIR/darwin-universal" ]; then
        cp -R "$BACKUP_DIR/darwin-universal" libs/fltk/darwin/universal
    fi
    if [ -d "$BACKUP_DIR/windows-amd64" ]; then
        cp -R "$BACKUP_DIR/windows-amd64" libs/fltk/windows/amd64
    fi
    if [ -d "$BACKUP_DIR/linux-amd64" ]; then
        cp -R "$BACKUP_DIR/linux-amd64" libs/fltk/linux/amd64
    fi
    if [ -d "$BACKUP_DIR/linux-arm64" ]; then
        cp -R "$BACKUP_DIR/linux-arm64" libs/fltk/linux/arm64
    fi
    for cgo in cgo_darwin_universal.go cgo_windows_amd64.go cgo_linux_amd64.go cgo_linux_arm64.go; do
        if [ -f "$BACKUP_DIR/$cgo" ]; then
            cp "$BACKUP_DIR/$cgo" "fltk_bridge/$cgo"
        elif [ "$cgo" = "cgo_linux_arm64.go" ]; then
            rm -f "fltk_bridge/$cgo"
        fi
    done
    git restore --staged -- libs/fltk/include libs/fltk/darwin/universal libs/fltk/windows/amd64 libs/fltk/linux/amd64 libs/fltk/linux/arm64 fltk_bridge/cgo_darwin_universal.go fltk_bridge/cgo_windows_amd64.go fltk_bridge/cgo_linux_amd64.go fltk_bridge/cgo_linux_arm64.go || true
    OVERLAID=0
}

trap restore_overlay EXIT

require_clean_main() {
    local branch
    branch="$(git rev-parse --abbrev-ref HEAD)"
    [ "$branch" = "main" ] || fail "release requires branch main, got $branch"
    [ -z "$(git status --porcelain)" ] || fail "worktree is not clean"
    git fetch origin main
    SOURCE_SHA="$(git rev-parse HEAD)"
    [ "$SOURCE_SHA" = "$(git rev-parse origin/main)" ] || fail "local main is not origin/main"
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

require_bundle() {
    local bundle="$1"
    go run ./fltk_build/check_prebuild.go bundle "$bundle" "$SOURCE_SHA"
}

require_unchanged_main() {
    [ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main"
    [ "$(git rev-parse HEAD)" = "$SOURCE_SHA" ] || fail "local main moved during prebuild"
    git fetch origin main
    [ "$(git rev-parse origin/main)" = "$SOURCE_SHA" ] || fail "origin/main moved during prebuild"
    [ -z "$(git status --porcelain)" ] || fail "worktree changed during prebuild"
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

overlay_bundle() {
    local bundle="$1"
    BACKUP_DIR="$ROOT/tmp/release-${REQUEST_ID}/backup"
    mkdir -p "$BACKUP_DIR"
    [ -d libs/fltk/include ] && cp -R libs/fltk/include "$BACKUP_DIR/include"
    [ -d libs/fltk/darwin/universal ] && cp -R libs/fltk/darwin/universal "$BACKUP_DIR/darwin-universal"
    [ -d libs/fltk/windows/amd64 ] && cp -R libs/fltk/windows/amd64 "$BACKUP_DIR/windows-amd64"
    [ -d libs/fltk/linux/amd64 ] && cp -R libs/fltk/linux/amd64 "$BACKUP_DIR/linux-amd64"
    [ -d libs/fltk/linux/arm64 ] && cp -R libs/fltk/linux/arm64 "$BACKUP_DIR/linux-arm64"
    for cgo in cgo_darwin_universal.go cgo_windows_amd64.go cgo_linux_amd64.go cgo_linux_arm64.go; do
        if [ -f "fltk_bridge/$cgo" ]; then
            cp "fltk_bridge/$cgo" "$BACKUP_DIR/$cgo"
        fi
    done

    OVERLAID=1
    rm -rf libs/fltk/include libs/fltk/darwin/universal libs/fltk/windows/amd64 libs/fltk/linux/amd64 libs/fltk/linux/arm64
    mkdir -p libs/fltk/darwin libs/fltk/windows libs/fltk/linux
    cp -R "$bundle/libs/fltk/include" libs/fltk/include
    cp -R "$bundle/libs/fltk/darwin/universal" libs/fltk/darwin/universal
    cp -R "$bundle/libs/fltk/windows/amd64" libs/fltk/windows/amd64
    cp -R "$bundle/libs/fltk/linux/amd64" libs/fltk/linux/amd64
    cp -R "$bundle/libs/fltk/linux/arm64" libs/fltk/linux/arm64
    cp "$bundle/fltk_bridge/cgo_darwin_universal.go" fltk_bridge/cgo_darwin_universal.go
    cp "$bundle/fltk_bridge/cgo_windows_amd64.go" fltk_bridge/cgo_windows_amd64.go
    cp "$bundle/fltk_bridge/cgo_linux_amd64.go" fltk_bridge/cgo_linux_amd64.go
    cp "$bundle/fltk_bridge/cgo_linux_arm64.go" fltk_bridge/cgo_linux_arm64.go
}

commit_and_push_libs() {
    git add libs/fltk/include libs/fltk/darwin/universal libs/fltk/windows/amd64 libs/fltk/linux/amd64 libs/fltk/linux/arm64 fltk_bridge/cgo_darwin_universal.go fltk_bridge/cgo_windows_amd64.go fltk_bridge/cgo_linux_amd64.go fltk_bridge/cgo_linux_arm64.go
    if git diff --cached --quiet; then
        echo "[release] fltk artifacts unchanged"
        OVERLAID=0
        return 0
    fi
    git commit -m "build(fltk): 发版前覆盖各平台 FLTK 静态库"
    COMMITTED=1
    OVERLAID=0
    if git log -1 --format=%B | grep -E 'Co-authored-by:|Signed-off-by:' >/dev/null; then
        fail "commit message contains a trailer"
    fi
    git push origin main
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

REQUEST_ID="$(date -u +%Y%m%d%H%M%S)-$$"
WORKDIR="$ROOT/tmp/release-${REQUEST_ID}"
mkdir -p "$WORKDIR"

echo "[release] source ${SOURCE_SHA}"
echo "[release] request ${REQUEST_ID}"

gh workflow run "$WORKFLOW" --ref main -f "source_sha=${SOURCE_SHA}" -f "request_id=${REQUEST_ID}"
find_prebuild_run
echo "[release] prebuild run ${RUN_ID}"
wait_run "$RUN_ID"

require_unchanged_main
gh run download "$RUN_ID" -n fltk-prebuild-bundle -D "$WORKDIR/bundle"
require_bundle "$WORKDIR/bundle"
require_unchanged_main

overlay_bundle "$WORKDIR/bundle"
commit_and_push_libs

git fetch origin main
[ "$(git rev-parse --abbrev-ref HEAD)" = "main" ] || fail "release requires branch main before git_tag.sh"
[ -z "$(git status --porcelain)" ] || fail "worktree is not clean before git_tag.sh"
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || fail "local main is not origin/main before git_tag.sh"
require_previous_tag

./git_tag.sh

TAG="$(grep ProjectVersion ./config/config.go | awk -F '"' '{print $2}')"
TAG_SHA="$(git rev-parse HEAD)"
REMOTE_TAG_SHA="$(git ls-remote origin "refs/tags/${TAG}" | awk '{print $1}')"
[ "$REMOTE_TAG_SHA" = "$TAG_SHA" ] || fail "remote tag ${TAG} does not point at ${TAG_SHA}"
echo "[release] tag ${TAG} ${TAG_SHA}"
RELEASE_RUN="$(find_release_run "$TAG" "$TAG_SHA")"
echo "[release] release run ${RELEASE_RUN}"
wait_run "$RELEASE_RUN"
rm -rf "$WORKDIR"
echo "[release] completed ${TAG}"
