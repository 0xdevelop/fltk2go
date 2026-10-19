//go:build ignore

package main

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/0xdevelop/fltk2go/config"
)

// QuickJS-ng 是 JS 解释器，由 quickjs_bridge 以 cgo 方式使用。
// 这里只构建静态库本体：不带它自己的 libc 模块（文件 IO、Worker 由宿主决定是否提供），
// 不带 CLI 与示例。
const (
	quickJSNGLibrary    = "quickjs-ng"
	quickJSNGArchive    = "libqjs.a"
	quickJSNGBridgeDir  = "quickjs_bridge"
	quickJSNGBridgePkg  = "quickjs_bridge"
	quickJSNGPublicHead = "quickjs.h"
)

func quickJSNGCMakeArgs() []string {
	return []string{
		"-DQJS_BUILD_LIBC=OFF",
		"-DQJS_BUILD_EXAMPLES=OFF",
		"-DQJS_BUILD_CLI_STATIC=OFF",
		"-DQJS_ENABLE_INSTALL=ON",
	}
}

func buildQuickJSNGTarget(goarch, outArch string) *libBuildTarget {
	t := newLibBuildTarget(quickJSNGLibrary, goarch, outArch)

	ensureSourceCheckout(t, config.QuickJSNGSourceRepo, config.QuickJSNGPreBuildVersion)
	cmakeBuildAndInstall(t, quickJSNGCMakeArgs())
	syncStagedArtifacts(t)

	mustFileExist(filepath.Join(t.finalRoot, t.goos, t.outArch, quickJSNGArchive))
	mustFileExist(filepath.Join(t.finalRoot, "include", quickJSNGPublicHead))

	return t
}

func buildQuickJSNG() {
	if runtime.GOOS == "darwin" {
		mustCheckTool("lipo")

		buildQuickJSNGTarget("arm64", "arm64")
		buildQuickJSNGTarget("amd64", "amd64")

		universal := newLibBuildTarget(quickJSNGLibrary, "arm64", "universal")
		mergeDarwinUniversal(universal, quickJSNGArchive)
		writeLibManifest(universal, config.QuickJSNGSourceRepo, config.QuickJSNGPreBuildVersion)
		writeQuickJSNGCgoFlags(universal)

		fmt.Println("Successfully built quickjs-ng darwin universal")
		return
	}

	t := buildQuickJSNGTarget(runtime.GOARCH, runtime.GOARCH)
	writeLibManifest(t, config.QuickJSNGSourceRepo, config.QuickJSNGPreBuildVersion)
	writeQuickJSNGCgoFlags(t)

	fmt.Printf("Successfully built quickjs-ng %s %s\n", t.goos, t.outArch)
}

// writeQuickJSNGCgoFlags 生成 quickjs_bridge 的平台 cgo 指令文件。
// 与 fltk_bridge 的 cgo_*.go 同样由构建工具生成，不手写。
func writeQuickJSNGCgoFlags(t *libBuildTarget) {
	archivePath := fmt.Sprintf("${SRCDIR}/../libs/%s/%s/%s/%s",
		quickJSNGLibrary, t.goos, t.outArch, quickJSNGArchive)
	includePath := fmt.Sprintf("${SRCDIR}/../libs/%s/include", quickJSNGLibrary)

	switch t.goos {
	case "darwin":
		writeGeneratedGoFile(
			filepath.Join(quickJSNGBridgeDir, "cgo_darwin_universal.go"),
			[]string{
				"//go:build darwin && (amd64 || arm64)",
				"",
				"package " + quickJSNGBridgePkg,
				"",
				"// #cgo darwin CFLAGS: -I" + includePath + " -isysroot /Library/Developer/CommandLineTools/SDKs/MacOSX.sdk -mmacosx-version-min=12.0",
				"// #cgo darwin LDFLAGS: " + archivePath + " -lm -lpthread",
				`import "C"`,
			})
	case "linux":
		writeGeneratedGoFile(
			filepath.Join(quickJSNGBridgeDir, "cgo_linux_amd64.go"),
			[]string{
				"//go:build linux && amd64 && fltk2go_quickjs",
				"",
				"package " + quickJSNGBridgePkg,
				"",
				"// #cgo linux CFLAGS: -I" + includePath,
				"// #cgo linux LDFLAGS: " + archivePath + " -lm -lpthread -ldl",
				`import "C"`,
			})
	case "windows":
		writeGeneratedGoFile(
			filepath.Join(quickJSNGBridgeDir, "cgo_windows_amd64.go"),
			[]string{
				"//go:build windows && amd64 && fltk2go_quickjs",
				"",
				"package " + quickJSNGBridgePkg,
				"",
				"// #cgo windows CFLAGS: -I" + includePath,
				"// #cgo windows LDFLAGS: " + archivePath + " -lm -lpthread",
				`import "C"`,
			})
	default:
		failf("Unsupported GOOS for quickjs-ng cgo flags: %s", t.goos)
	}
}
