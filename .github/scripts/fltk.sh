#!/usr/bin/env bash
# fltk2go 的平台步骤，由 release.sh 和 test.yml 调用。
#   fltk.sh sdk        编译本平台的 FLTK 静态库
#   fltk.sh revisions  核对四个平台的静态库来自同一份 FLTK
#   fltk.sh test       安装依赖并运行测试
#   fltk.sh package    测试后打正式包和测试包，并检查包内容
set -euo pipefail
cd "$(dirname "$0")/../.."
check=(go run ./fltk_build/check_prebuild.go ./fltk_build/include_hash.go)

retry() {
    local delay
    for delay in 0 3 10 20; do
        sleep "$delay"
        if "$@"; then return 0; fi
    done
    return 1
}

dependencies() {
    local tool
    case $RUNNER_OS in
        Linux)
            retry sudo apt-get update
            retry sudo apt-get install -y xvfb openbox build-essential cmake zip libgl1-mesa-dev libglu1-mesa-dev \
                libx11-dev libxext-dev libxinerama-dev libxfixes-dev libxcursor-dev libxft-dev libxrender-dev libfontconfig1-dev ;;
        Windows)
            retry /c/msys64/usr/bin/pacman.exe -Sy --needed --noconfirm \
                mingw-w64-x86_64-gcc mingw-w64-x86_64-make mingw-w64-x86_64-cmake
            export PATH="/c/msys64/mingw64/bin:$PATH"
            cygpath -w /c/msys64/mingw64/bin >> "$GITHUB_PATH" ;;
        macOS)
            case $1 in sdk) tool=cmake ;; package) tool=create-dmg ;; *) return 0 ;; esac
            command -v "$tool" >/dev/null || retry brew install "$tool" ||
                { echo "缺少 ${tool}，自动安装没有成功，请在这台机器上装好后重跑" >&2; exit 1; } ;;
    esac
}

run_tests() {
    if [[ $RUNNER_OS == Linux ]]; then
        # -noreset：测试程序都退出时虚拟屏幕不重置，免得下一个程序正好连不上
        xvfb-run -a -s '-screen 0 1280x1024x24 -noreset' bash ./build.sh
    else
        bash ./build.sh
    fi
}

check_binary() {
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

check_package() {
    local package=$1 mode=$2 mount app arch exe
    case "$package" in
        *.dmg)
            hdiutil verify "$package"
            mount=$(mktemp -d "$RUNNER_TEMP/fltk.XXXXXX")
            hdiutil attach -readonly -nobrowse -noautoopen -mountpoint "$mount" "$package"
            app="$mount/fltk2go_examples.app/Contents/MacOS/fltk2go_examples"
            for arch in arm64 x86_64; do
                lipo "$app" -thin "$arch" -output "$RUNNER_TEMP/fltk-$arch"
                check_binary "$RUNNER_TEMP/fltk-$arch" "${arch/x86_64/amd64}" "$mode"
            done
            hdiutil detach "$mount" ;;
        *.zip)
            exe=fltk2go_examples/fltk2go_examples
            if [[ $TARGET_OS == windows ]]; then exe+=.exe; fi
            if command -v unzip >/dev/null; then
                unzip -p "$package" "$exe" > "$RUNNER_TEMP/fltk.bin"
            else
                7z x -so "$package" "$exe" > "$RUNNER_TEMP/fltk.bin"
            fi
            check_binary "$RUNNER_TEMP/fltk.bin" "$TARGET_ARCH" "$mode" ;;
    esac
}

case "${1:-}" in
    sdk)
        dependencies sdk
        bash ./build_fltk.sh
        "${check[@]}" platform . "$TARGET_OS" "$TARGET_ARCH"
        if grep -EH '/Users/|/home/|D:/a/|C:/msys64|C:\\msys64' "fltk_bridge/cgo_${TARGET_OS}_${TARGET_ARCH}.go"; then
            echo '链接参数里有构建机的路径' >&2
            exit 1
        fi ;;
    revisions) "${check[@]}" revisions . ;;
    test) dependencies test; run_tests ;;
    package)
        dependencies package
        "${check[@]}" platform . "$TARGET_OS" "$TARGET_ARCH"
        run_tests
        for mode in release test; do
            (cd examples && bash ./build_example.sh "$mode")
            packages=(examples/build/upload_tmp_dir/*_"${mode}"_*)
            [[ ${#packages[@]} == 1 && -s ${packages[0]} ]]
            check_package "${packages[0]}" "$mode"
        done ;;
    *) echo 'Usage: fltk.sh sdk|revisions|test|package' >&2; exit 2 ;;
esac
