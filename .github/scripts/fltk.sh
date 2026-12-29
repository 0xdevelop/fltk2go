#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
source ./git_tag.sh
check=(go run ./fltk_build/check_prebuild.go ./fltk_build/include_hash.go)

fltk_dependencies() {
    case $RUNNER_OS in
        Linux)
            release_retry sudo apt-get update
            release_retry sudo apt-get install -y xvfb openbox build-essential cmake zip libgl1-mesa-dev libglu1-mesa-dev \
                libx11-dev libxext-dev libxinerama-dev libxfixes-dev libxcursor-dev libxft-dev libxrender-dev libfontconfig1-dev ;;
        Windows)
            release_retry /c/msys64/usr/bin/pacman.exe -Sy --needed --noconfirm \
                mingw-w64-x86_64-gcc mingw-w64-x86_64-make mingw-w64-x86_64-cmake
            export PATH="/c/msys64/mingw64/bin:$PATH"
            cygpath -w /c/msys64/mingw64/bin >> "$GITHUB_PATH" ;;
        macOS)
            if [[ $1 == prebuild ]] && ! command -v create-dmg >/dev/null; then
                release_retry brew install create-dmg
            fi ;;
        *) exit 2 ;;
    esac
}

fltk_guard() {
    local base=$1 head=$2 commit subject target changes
    git merge-base --is-ancestor "$base" "$head"
    changes=$(git rev-list "$base..$head")
    for commit in $changes; do
        [[ $(git rev-list --parents -1 "$commit" | wc -w) -eq 2 ]] || return 1
        subject=$(git log -1 --format=%s "$commit")
        target=${subject#build(fltk): 更新 }
        target=${target% 静态库}
        [[ $subject == "build(fltk): 更新 $target 静态库" ]] || return 1
        case $target in darwin/universal|windows/amd64|linux/amd64|linux/arm64) ;; *) exit 1 ;; esac
        git diff --quiet --no-renames "$commit^" "$commit" -- . \
            ":(exclude)libs/fltk/$target/" ':(exclude)libs/fltk/include/' \
            ":(exclude)fltk_bridge/cgo_${target/\//_}.go" || { echo "发现其他提交 $commit" >&2; exit 1; }
    done
}

fltk_commit() {
    local lib="libs/fltk/$TARGET_OS/$TARGET_ARCH" cgo="fltk_bridge/cgo_${TARGET_OS}_${TARGET_ARCH}.go"
    local author email head tree commit attempt index_dir
    "${check[@]}" platform . "$TARGET_OS" "$TARGET_ARCH"
    author=$(git log -1 --format=%an "$SOURCE_SHA")
    email=$(git log -1 --format=%ae "$SOURCE_SHA")
    [[ -n $author && -n $email && -s $lib/libfltk.a && -s $cgo ]]
    if grep -Eq '/Users/|/home/|D:/a/|C:/msys64|C:\\msys64' "$cgo"; then exit 1; fi
    index_dir=$(mktemp -d "$RUNNER_TEMP/fltk-index.XXXXXX")
    export GIT_INDEX_FILE="$index_dir/index"
    for attempt in 1 2 3 4 5 6 7 8; do
        release_retry git fetch --quiet --no-tags origin "$branch"
        head=$(git rev-parse FETCH_HEAD)
        fltk_guard "$SOURCE_SHA" "$head"
        git read-tree "$head"
        git add -- "$lib" "$cgo" libs/fltk/include
        if ! git diff --cached --quiet "$head" -- libs/fltk/include &&
           ! git diff --quiet "$SOURCE_SHA" "$head" -- libs/fltk/include; then
            echo '共享头文件不一致' >&2
            exit 1
        fi
        tree=$(git write-tree)
        if [[ $tree == "$(git rev-parse "$head^{tree}")" ]]; then return 0; fi
        commit=$(git -c user.name="$author" -c user.email="$email" commit-tree "$tree" -p "$head" \
            -m "build(fltk): 更新 $TARGET_OS/$TARGET_ARCH 静态库")
        git show -s --format=fuller "$commit"
        if git push --no-follow-tags origin "$commit:refs/heads/$branch"; then return 0; fi
        sleep $((attempt * 2))
    done
    return 1
}

fltk_binary() {
    local metadata
    metadata=$(go version -m "$1")
    grep -Fq "GOARCH=$2" <<< "$metadata"
    grep -Fq "GOOS=$TARGET_OS" <<< "$metadata"
    grep -Fq "vcs.revision=$(git rev-parse HEAD)" <<< "$metadata"
    if [[ $3 == release ]]; then
        grep -Fq -- '-tags=release' <<< "$metadata"
    elif grep -Fq -- '-tags=release' <<< "$metadata"; then
        exit 1
    fi
}

case "$1" in
    sdk)
        fltk_dependencies sdk
        bash ./build_fltk.sh
        "${check[@]}" platform . "$TARGET_OS" "$TARGET_ARCH" ;;
    guard) fltk_guard "$2" "$3" ;;
    commit) fltk_commit ;;
    pin)
        fltk_guard "$2" "$3"
        "${check[@]}" revisions . ;;
    prebuild|test)
        fltk_dependencies "$1"
        if [[ $1 == prebuild ]]; then "${check[@]}" platform . "$TARGET_OS" "$TARGET_ARCH"; fi
        if [[ $RUNNER_OS == Linux ]]; then
            xvfb-run -a -s '-screen 0 1280x1024x24' bash ./build.sh
        else
            bash ./build.sh
        fi ;;
    build) cd examples; bash ./build_example.sh "$2" ;;
    verify)
        [[ -s $3 ]]
        case "$3" in
            *.dmg)
                hdiutil verify "$3"
                mount=$(mktemp -d "$RUNNER_TEMP/fltk.XXXXXX")
                hdiutil attach -readonly -nobrowse -noautoopen -mountpoint "$mount" "$3"
                trap 'hdiutil detach "$mount"' EXIT
                app="$mount/fltk2go_examples.app/Contents/MacOS/fltk2go_examples"
                for arch in arm64 x86_64; do
                    lipo "$app" -thin "$arch" -output "$RUNNER_TEMP/fltk-$arch"
                    fltk_binary "$RUNNER_TEMP/fltk-$arch" "${arch/x86_64/amd64}" "$2"
                done ;;
            *.zip)
                exe=fltk2go_examples/fltk2go_examples
                if [[ $TARGET_OS == windows ]]; then exe+=.exe; fi
                if command -v unzip >/dev/null; then
                    unzip -tq "$3"
                    unzip -p "$3" "$exe" > "$RUNNER_TEMP/fltk.bin"
                else
                    7z t "$3"
                    7z x -so "$3" "$exe" > "$RUNNER_TEMP/fltk.bin"
                fi
                fltk_binary "$RUNNER_TEMP/fltk.bin" "$TARGET_ARCH" "$2" ;;
            *) exit 2 ;;
        esac ;;
    *) exit 2 ;;
esac
