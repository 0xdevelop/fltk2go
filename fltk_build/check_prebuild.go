//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/0xdevelop/fltk2go/config"
)

type prebuildManifest struct {
	FLTKVersion string `json:"fltk_version"`
	Target      struct {
		GOOS    string `json:"goos"`
		OutArch string `json:"out_arch"`
	} `json:"target"`
	Build struct {
		GitRev string `json:"git_rev"`
	} `json:"build"`
	Artifacts struct {
		Libs          []string `json:"libs"`
		HasFlConfig   bool     `json:"has_fl_config"`
		IncludeSHA256 string   `json:"include_sha256"`
	} `json:"artifacts"`
}

type prebuildTarget struct {
	goos    string
	arch    string
	cgo     string
	build   string
	cgoTag  string
	libPath string
}

var prebuildTargets = []prebuildTarget{
	{goos: "darwin", arch: "universal", cgo: "cgo_darwin_universal.go", build: "//go:build darwin && (amd64 || arm64)", cgoTag: "#cgo darwin ", libPath: "libs/fltk/darwin/universal"},
	{goos: "windows", arch: "amd64", cgo: "cgo_windows_amd64.go", build: "//go:build windows && amd64", cgoTag: "#cgo windows,amd64 ", libPath: "libs/fltk/windows/amd64"},
	{goos: "linux", arch: "amd64", cgo: "cgo_linux_amd64.go", build: "//go:build linux && amd64", cgoTag: "#cgo linux,amd64 ", libPath: "libs/fltk/linux/amd64"},
	{goos: "linux", arch: "arm64", cgo: "cgo_linux_arm64.go", build: "//go:build linux && arm64", cgoTag: "#cgo linux,arm64 ", libPath: "libs/fltk/linux/arm64"},
}

func main() {
	if len(os.Args) < 2 {
		fail("usage: check_prebuild.go platform <root> <goos> <arch> | revisions <root>")
	}
	switch os.Args[1] {
	case "platform":
		if len(os.Args) != 5 {
			fail("usage: check_prebuild.go platform <root> <goos> <arch>")
		}
		target := mustTarget(os.Args[3], os.Args[4])
		checkPlatform(os.Args[2], target, true)
	case "revisions":
		if len(os.Args) != 3 {
			fail("usage: check_prebuild.go revisions <root>")
		}
		checkRevisions(os.Args[2])
	default:
		fail("unknown command: " + os.Args[1])
	}
}

func checkRevisions(root string) {
	includeDir := filepath.Join(root, "libs", "fltk", "include")
	if !isDir(includeDir) {
		fail("missing shared headers")
	}
	entries, err := os.ReadDir(includeDir)
	if err != nil || len(entries) == 0 {
		fail("shared headers are empty")
	}
	rev := ""
	for _, target := range prebuildTargets {
		thisRev := checkPlatform(root, target, false)
		if rev == "" {
			rev = thisRev
		} else if rev != thisRev {
			fail("fltk git_rev differs for " + target.goos + "/" + target.arch)
		}
	}
	fmt.Println("revisions ok")
}

func checkPlatform(root string, target prebuildTarget, checkArch bool) string {
	libDir := filepath.Join(root, "libs", "fltk", target.goos, target.arch)
	manifestPath := filepath.Join(libDir, "fltk2go.manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		fail("missing manifest for " + target.goos + "/" + target.arch)
	}
	var manifest prebuildManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		fail("invalid manifest for " + target.goos + "/" + target.arch)
	}
	if manifest.FLTKVersion != config.FLTKPreBuildVersion {
		fail("unexpected fltk version for " + target.goos + "/" + target.arch + ": " + manifest.FLTKVersion)
	}
	if manifest.Target.GOOS != target.goos || manifest.Target.OutArch != target.arch {
		fail("manifest target mismatch for " + target.goos + "/" + target.arch)
	}
	if manifest.Build.GitRev == "" {
		fail("empty fltk git_rev for " + target.goos + "/" + target.arch)
	}
	if manifest.Artifacts.IncludeSHA256 == "" {
		fail("missing include_sha256 for " + target.goos + "/" + target.arch)
	}
	if manifest.Artifacts.IncludeSHA256 != hashSharedInclude(root) {
		fail("include_sha256 differs for " + target.goos + "/" + target.arch)
	}
	if !manifest.Artifacts.HasFlConfig {
		fail("manifest missing fl_config for " + target.goos + "/" + target.arch)
	}
	if len(manifest.Artifacts.Libs) == 0 {
		fail("manifest lists no libs for " + target.goos + "/" + target.arch)
	}
	for _, lib := range manifest.Artifacts.Libs {
		libPath := filepath.Join(libDir, lib)
		if !isFile(libPath) {
			fail("missing " + lib + " for " + target.goos + "/" + target.arch)
		}
		if checkArch {
			checkLibraryArch(libPath, target)
		}
	}
	if !isFile(filepath.Join(libDir, "FL", "fl_config.h")) {
		fail("missing fl_config.h for " + target.goos + "/" + target.arch)
	}
	cgoPath := filepath.Join(root, "fltk_bridge", target.cgo)
	cgo, err := os.ReadFile(cgoPath)
	if err != nil {
		fail("missing " + target.cgo)
	}
	text := string(cgo)
	if !strings.Contains(text, target.build) {
		fail(target.cgo + " build tag mismatch")
	}
	if !strings.Contains(text, target.cgoTag) {
		fail(target.cgo + " cgo constraint mismatch")
	}
	if !strings.Contains(text, target.libPath) {
		fail(target.cgo + " library path mismatch")
	}
	for _, bad := range []string{"/home/runner", "/Users/runner", "D:/a/", "C:/msys64", `C:\msys64`} {
		if strings.Contains(text, bad) {
			fail(target.cgo + " contains a runner path")
		}
	}
	fmt.Printf("platform ok %s/%s\n", target.goos, target.arch)
	return manifest.Build.GitRev
}

func checkLibraryArch(lib string, target prebuildTarget) {
	if target.goos == "darwin" {
		out := run("lipo", "-info", lib)
		if !strings.Contains(out, "x86_64") || !strings.Contains(out, "arm64") {
			fail("darwin library is not universal: " + strings.TrimSpace(out))
		}
		return
	}
	out := run("objdump", "-f", lib)
	switch {
	case target.goos == "linux" && target.arch == "amd64":
		if !strings.Contains(out, "elf64-x86-64") {
			fail("linux amd64 library architecture mismatch")
		}
	case target.goos == "linux" && target.arch == "arm64":
		if !strings.Contains(out, "elf64-littleaarch64") && !strings.Contains(out, "architecture: aarch64") {
			fail("linux arm64 library architecture mismatch")
		}
	case target.goos == "windows" && target.arch == "amd64":
		if !strings.Contains(out, "coff-x86-64") && !strings.Contains(out, "pe-x86-64") {
			fail("windows amd64 library architecture mismatch")
		}
	default:
		fail("unsupported architecture check")
	}
}

func mustTarget(goos, arch string) prebuildTarget {
	for _, target := range prebuildTargets {
		if target.goos == goos && target.arch == arch {
			return target
		}
	}
	fail("unsupported target " + goos + "/" + arch)
	return prebuildTarget{}
}

func run(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		fail(name + " failed: " + strings.TrimSpace(string(out)))
	}
	return string(out)
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "[err] "+msg)
	os.Exit(1)
}
