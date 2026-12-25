#!/bin/bash
# Stands in for gh. PLAN_101 is the prebuild run and PLAN_202 the release run;
# each word is the outcome of one attempt: queue, fail, failfast (cancelled by
# another job), mixed, unreadable or success. FAKE_REQUEUED reruns a failed run
# right after its state was read, as requeue.yml might.
set -euo pipefail
S="$FAKE_GH_STATE"
attempt() { cat "$S/attempt.$1" 2>/dev/null || echo 1; }
outcome() {
    local plan="PLAN_$1"
    echo "${!plan}" | awk -v n="${2:-$(attempt "$1")}" '{print (n <= NF) ? $n : $NF}'
}
push_lib() {
    [ ! -f "$S/lib.${1%/*}" ] || return 0
    touch "$S/lib.${1%/*}"
    rm -rf "$S/clone"
    git clone -q "$FAKE_ORIGIN" "$S/clone"
    mkdir -p "$S/clone/libs/fltk/$1"
    echo "$1" > "$S/clone/libs/fltk/$1/libfltk.a"
    git -C "$S/clone" add libs
    git -C "$S/clone" commit -qm "lib $1"
    git -C "$S/clone" push -q origin HEAD:main
}
log() { echo "$*" >> "$S/log"; }

args="$*"
case "$args" in
    "auth status") ;;
    "workflow run"*)
        log dispatch
        git -C "$FAKE_ORIGIN" rev-parse main > "$S/source"
        for a in "$@"; do case "$a" in request_id=*) echo "${a#*=}" > "$S/request" ;; esac; done
        push_lib linux/amd64
        ;;
    "run list --workflow fltk_prebuild.yml --limit 20"*) echo 101 ;;
    "run list --workflow release.yml --limit 20"*) touch "$S/released"; echo 202 ;;
    "run list --workflow fltk_prebuild.yml --event"*) echo "2026-01-01T00:00:00Z 101" ;;
    "run list --workflow release.yml --event"*) [ ! -f "$S/released" ] || echo "2026-01-02T00:00:00Z 202" ;;
    "run watch "*)
        [ "$(outcome "$3")" = success ] || exit 1
        [ "$3" != 101 ] || push_lib darwin/universal
        # A dropped connection must not be taken for a failed run.
        [ -z "${FAKE_WATCH_DROPS:-}" ] || exit 1
        ;;
    "run rerun "*)
        log "rerun $3 $4"
        echo $(($(attempt "$3") + 1)) > "$S/attempt.$3"
        ;;
    "run view 101 --json jobs"*)
        sha="$(git -C "$FAKE_ORIGIN" rev-parse main)"
        for p in darwin-universal windows-amd64 linux-amd64 linux-arm64; do echo "verify $p $sha"; done
        ;;
    api*/jobs\?*)
        id="$(echo "$2" | sed 's#.*/runs/\([0-9]*\)/.*#\1#')"
        nth="$(echo "$2" | sed -n 's#.*/attempts/\([0-9]*\)/.*#\1#p')"
        echo "1 success 11"
        case "$(outcome "$id" "$nth")" in
            queue) echo "2 cancelled 0" ;;
            mixed) echo "2 cancelled 0"; echo "3 failure 12" ;;
            unreadable) exit 1 ;;
            fail) echo "3 failure 12" ;;
            failfast) echo "4 cancelled 0"; echo "3 failure 12" ;;
        esac
        echo "5 skipped 0"
        ;;
    api*/check-runs/2/*) echo "The job was not acquired by Runner of type hosted even after multiple attempts" ;;
    api*/check-runs/*) echo "The strategy configuration was canceled" ;;
    api*/git/ref/heads/main*) echo new ;;
    api*/actions/runs/*)
        id="${2##*/}"
        case "$4" in
            .run_attempt) attempt "$id" ;;
            .path) [ "$id" = 101 ] && echo .github/workflows/fltk_prebuild.yml || echo .github/workflows/release.yml ;;
            .head_sha) cat "$S/source" ;;
            .head_branch) echo v0.0.3 ;;
            *) c=success; case "$(outcome "$id")" in queue) c=cancelled ;; fail | failfast) c=failure ;; esac
               echo "completed $c $(attempt "$id")"
               if [ "$c" = cancelled ] && [ -n "${FAKE_REQUEUED:-}" ]; then
                   echo $(($(attempt "$id") + 1)) > "$S/attempt.$id"
               fi ;;
        esac
        ;;
    *) echo "fake gh: unexpected call: $args" >&2; exit 99 ;;
esac
