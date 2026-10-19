#!/bin/bash

set -e

# 按库构建原生依赖。FLTK 仍由 build_fltk.sh 负责，这里只做分发，不重复实现它。
#
# Usage:
#   ./build_libs.sh fltk
#   ./build_libs.sh quickjs-ng
#   ./build_libs.sh all

project_path=$(cd "$(dirname "$0")" && pwd)
cd "${project_path}"

lib="${1:-}"

build_fltk() {
    ./build_fltk.sh
}

build_quickjs_ng() {
    go run ./libs_build/libs_build.go ./libs_build/lib_quickjs_ng.go -lib quickjs-ng
}

case "${lib}" in
fltk)
    build_fltk
    ;;
quickjs-ng)
    build_quickjs_ng
    ;;
all)
    build_fltk
    build_quickjs_ng
    ;;
*)
    echo "Usage: $0 {fltk|quickjs-ng|all}"
    exit 2
    ;;
esac
