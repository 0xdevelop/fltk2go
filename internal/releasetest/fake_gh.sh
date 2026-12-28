#!/bin/bash
set -euo pipefail
S="$FAKE_GH_STATE"
attempt() { cat "$S/attempt.$1" 2>/dev/null || echo 1; }
outcome() {
    local plan="PLAN_$1"
    echo "${!plan}" | awk -v n="${2:-$(attempt "$1")}" '{print (n <= NF) ? $n : $NF}'
}
log() { echo "$*" >> "$S/log"; }

args="$*"
case "$args" in
    "run list --workflow release.yml "*) echo 101 ;;
    "run view 101 "*) git --git-dir="$FAKE_ORIGIN" log -1 --format=%H --grep='^Release:--:' main ;;
    "run rerun "*) log "rerun $3 $4" ;;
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
        attempt "$id" ;;
    *) echo "fake gh: unexpected call: $args" >&2; exit 99 ;;
esac
