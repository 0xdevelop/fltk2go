//go:build ignore

// libs_build 构建 FLTK 之外的原生依赖库，产物写入 libs/<库名>/。
//
// FLTK 仍由既有的 fltk_build 构建，本工具不重复实现它；build_libs.sh 负责按库分发调用。
// 因为 fltk_build 的文件带 //go:build ignore，无法被 import，这里的进程辅助函数是本工具自有的。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/0xdevelop/fltk2go/libs_manifest"
)

const manifestModule = "github.com/0xdevelop/fltk2go"

// libBuildTarget 描述一次「某个库、某个编译目标」的构建。
type libBuildTarget struct {
	library   string // libs/<library>
	goos      string
	goarch    string // 实际编译架构：amd64 / arm64
	outArch   string // 产物目录名：amd64 / arm64 / universal
	buildRoot string // 源码与 cmake 中间目录的根
	stageRoot string // cmake --install 的暂存目录
	finalRoot string // libs/<library>
	sourceDir string // 上游源码目录
	cmakeDir  string // cmake 构建目录
	env       []string
}

func newLibBuildTarget(library, goarch, outArch string) *libBuildTarget {
	buildRoot := filepath.Clean(getEnvOrDefault("LIBS_BUILD_ROOT", "build"))
	goos := runtime.GOOS

	t := &libBuildTarget{
		library:   library,
		goos:      goos,
		goarch:    goarch,
		outArch:   outArch,
		buildRoot: buildRoot,
		stageRoot: filepath.Join(buildRoot, "_install_"+library),
		finalRoot: filepath.Join("libs", library),
		sourceDir: filepath.Join(buildRoot, library),
		cmakeDir:  filepath.Join(buildRoot, fmt.Sprintf("%s-cmake-%s-%s", library, goos, outArch)),
	}

	if goos == "windows" {
		t.env = windowsMinGWEnv()
	}

	return t
}

// windowsMinGWEnv 让 cmake 走 MSYS2 的 MinGW 工具链，与 cgo 在 Windows 上使用的编译器一致。
func windowsMinGWEnv() []string {
	msys := os.Getenv("MSYS2_ROOT")
	if msys == "" {
		msys = `C:\msys64`
	}

	mingwBin := filepath.Join(msys, "mingw64", "bin")
	usrBin := filepath.Join(msys, "usr", "bin")

	mustFileExist(filepath.Join(mingwBin, "gcc.exe"))
	mustFileExist(filepath.Join(mingwBin, "mingw32-make.exe"))
	mustFileExist(filepath.Join(mingwBin, "cmake.exe"))

	return append(os.Environ(),
		"PATH="+mingwBin+";"+usrBin+";"+os.Getenv("PATH"),
		"MSYSTEM=MINGW64",
		"CHERE_INVOKING=1",
	)
}

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func failf(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
	os.Exit(1)
}

func mustCheckTool(tool string) {
	if _, err := exec.LookPath(tool); err != nil {
		failf("Required tool not found in PATH: %s", tool)
	}
}

func mustMkdirAll(path string) {
	if err := os.MkdirAll(path, 0750); err != nil {
		failf("Error creating dir %s, %v", path, err)
	}
}

func mustFileExist(path string) {
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		failf("Required file missing: %s", path)
	}
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func runCmd(t *libBuildTarget, dir, name string, args ...string) {
	fmt.Printf("+ %s %s\n", name, strings.Join(args, " "))

	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if t != nil && t.env != nil {
		cmd.Env = t.env
	}

	if err := cmd.Run(); err != nil {
		failf("Command failed: %s %s, %v", name, strings.Join(args, " "), err)
	}
}

func outputCmd(t *libBuildTarget, dir, name string, args ...string) string {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if t != nil && t.env != nil {
		cmd.Env = t.env
	}

	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ensureSourceCheckout 把上游源码检出到 t.sourceDir 的指定 ref。
func ensureSourceCheckout(t *libBuildTarget, repo, ref string) {
	mustMkdirAll(t.buildRoot)

	stat, err := os.Stat(t.sourceDir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Printf("Cloning %s into %s\n", repo, t.sourceDir)
		runCmd(t, t.buildRoot, "git", "clone", repo, filepath.Base(t.sourceDir))
	case err != nil:
		failf("Error stating source dir %s, %v", t.sourceDir, err)
	case !stat.IsDir():
		failf("Source path is not a directory: %s", t.sourceDir)
	default:
		runCmd(t, t.sourceDir, "git", "fetch", "--tags")
	}

	runCmd(t, t.sourceDir, "git", "checkout", "--force", ref)
}

func cmakeGenerator(goos string) string {
	if goos == "windows" {
		return "MinGW Makefiles"
	}
	return "Unix Makefiles"
}

// cmakeBuildAndInstall 执行 configure、build、install 三步，install 落到 t.stageRoot。
func cmakeBuildAndInstall(t *libBuildTarget, extraArgs []string) {
	if err := os.RemoveAll(t.cmakeDir); err != nil {
		failf("Error clearing cmake dir %s, %v", t.cmakeDir, err)
	}
	if err := os.RemoveAll(t.stageRoot); err != nil {
		failf("Error clearing staging dir %s, %v", t.stageRoot, err)
	}

	args := []string{
		"-G", cmakeGenerator(t.goos),
		"-S", t.sourceDir,
		"-B", t.cmakeDir,
		"-DCMAKE_BUILD_TYPE=Release",
		"-DBUILD_SHARED_LIBS=OFF",
		"-DCMAKE_INSTALL_PREFIX=" + t.stageRoot,
		"-DCMAKE_INSTALL_INCLUDEDIR=include",
		"-DCMAKE_INSTALL_LIBDIR=" + filepath.Join("lib", t.goos, t.outArch),
	}
	args = append(args, darwinArchArgs(t)...)
	args = append(args, extraArgs...)

	runCmd(t, "", "cmake", args...)

	buildArgs := []string{"--build", t.cmakeDir}
	if t.goos != "windows" {
		buildArgs = append(buildArgs, "--parallel")
	} else {
		buildArgs = append(buildArgs, "--parallel", "1")
	}
	runCmd(t, "", "cmake", buildArgs...)

	runCmd(t, "", "cmake", "--install", t.cmakeDir)
}

// darwinArchArgs 与 fltk_build 使用同一组 macOS 目标参数，保证两边产物可以链接进同一个二进制。
func darwinArchArgs(t *libBuildTarget) []string {
	if t.goos != "darwin" {
		return nil
	}

	args := []string{
		"-DCMAKE_OSX_DEPLOYMENT_TARGET=12.0",
		"-DCMAKE_OSX_SYSROOT=/Library/Developer/CommandLineTools/SDKs/MacOSX.sdk",
	}

	switch t.goarch {
	case "amd64":
		return append(args, "-DCMAKE_OSX_ARCHITECTURES=x86_64")
	case "arm64":
		return append(args, "-DCMAKE_OSX_ARCHITECTURES=arm64")
	default:
		failf("Unsupported macOS architecture: %s", t.goarch)
		return nil
	}
}

// syncStagedArtifacts 把暂存目录里的静态库和头文件搬到 libs/<库名>/ 下。
// 静态库按 <goos>/<arch>/ 分目录，头文件与架构无关，统一放 include/。
func syncStagedArtifacts(t *libBuildTarget) {
	libSrc := filepath.Join(t.stageRoot, "lib", t.goos, t.outArch)
	libDst := filepath.Join(t.finalRoot, t.goos, t.outArch)
	includeSrc := filepath.Join(t.stageRoot, "include")
	includeDst := filepath.Join(t.finalRoot, "include")

	mustMkdirAll(libDst)
	for _, name := range listArchiveNames(libSrc) {
		copyFile(filepath.Join(libSrc, name), filepath.Join(libDst, name))
	}

	mustMkdirAll(includeDst)
	copyDirFiles(includeSrc, includeDst)
}

func listArchiveNames(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		failf("Error reading dir %s, %v", dir, err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".a") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	if len(names) == 0 {
		failf("No static libraries produced in %s", dir)
	}
	return names
}

func copyFile(src, dst string) {
	in, err := os.Open(src)
	if err != nil {
		failf("Error opening %s, %v", src, err)
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		failf("Error creating %s, %v", dst, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		failf("Error copying %s -> %s, %v", src, dst, err)
	}
}

// copyDirFiles 只复制头文件，不递归子目录；上游安装超出一层时应显式扩展本函数。
func copyDirFiles(srcDir, dstDir string) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		failf("Error reading dir %s, %v", srcDir, err)
	}

	for _, e := range entries {
		if e.IsDir() {
			failf("Unexpected nested include dir %s, extend copyDirFiles before shipping it", filepath.Join(srcDir, e.Name()))
		}
		copyFile(filepath.Join(srcDir, e.Name()), filepath.Join(dstDir, e.Name()))
	}
}

// mergeDarwinUniversal 把 arm64 与 amd64 产物合并成 universal，并删除两份单架构产物。
func mergeDarwinUniversal(t *libBuildTarget, requiredLib string) {
	base := filepath.Join(t.finalRoot, "darwin")
	arm64Dir := filepath.Join(base, "arm64")
	amd64Dir := filepath.Join(base, "amd64")
	universalDir := filepath.Join(base, "universal")

	for _, dir := range []string{arm64Dir, amd64Dir} {
		if _, err := os.Stat(dir); err != nil {
			failf("Thin libs not found: %s", dir)
		}
	}

	mustMkdirAll(universalDir)
	for _, name := range listArchiveNames(arm64Dir) {
		amdLib := filepath.Join(amd64Dir, name)
		mustFileExist(amdLib)
		runCmd(t, "", "lipo", "-create",
			filepath.Join(arm64Dir, name), amdLib,
			"-output", filepath.Join(universalDir, name))
	}

	mustFileExist(filepath.Join(universalDir, requiredLib))

	if err := os.RemoveAll(arm64Dir); err != nil {
		failf("Error removing %s, %v", arm64Dir, err)
	}
	if err := os.RemoveAll(amd64Dir); err != nil {
		failf("Error removing %s, %v", amd64Dir, err)
	}
}

// writeLibManifest 写 libs/<库名>/<goos>/<arch>/fltk2go.manifest.json。
func writeLibManifest(t *libBuildTarget, repo, version string) {
	targetDir := filepath.Join(t.finalRoot, t.goos, t.outArch)

	m := libs_manifest.Manifest{
		Module:        manifestModule,
		Library:       t.library,
		SourceRepo:    repo,
		SourceVersion: version,
	}
	m.Target.GOOS = t.goos
	m.Target.OutArch = t.outArch
	m.Build.Toolchain = inferToolchain(t.goos)
	m.Build.Date = time.Now().UTC().Format(time.RFC3339)
	m.Build.GitRev = outputCmd(t, t.sourceDir, "git", "rev-parse", "HEAD")
	m.Artifacts.Libs = listArchiveNames(targetDir)
	m.Artifacts.Headers = listIncludeHeaders(t)

	dst := filepath.Join(targetDir, libs_manifest.FileName)
	if err := os.WriteFile(dst, libs_manifest.MustMarshal(&m), 0644); err != nil {
		failf("Error writing %s, %v", dst, err)
	}

	fmt.Printf("Wrote manifest: %s\n", dst)
}

func listIncludeHeaders(t *libBuildTarget) []string {
	includeDir := filepath.Join(t.finalRoot, "include")
	entries, err := os.ReadDir(includeDir)
	if err != nil {
		failf("Error reading dir %s, %v", includeDir, err)
	}

	var headers []string
	for _, e := range entries {
		if !e.IsDir() {
			headers = append(headers, filepath.ToSlash(filepath.Join("include", e.Name())))
		}
	}
	sort.Strings(headers)
	return headers
}

func inferToolchain(goos string) string {
	switch goos {
	case "windows":
		return "cmake+mingw"
	case "darwin":
		return "cmake+clang"
	default:
		return "cmake"
	}
}

// writeGeneratedGoFile 写构建工具生成的 Go 文件，内容按行给出，便于逐库生成 cgo 指令。
func writeGeneratedGoFile(path string, lines []string) {
	mustMkdirAll(filepath.Dir(path))

	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		failf("Error writing %s, %v", path, err)
	}

	fmt.Printf("Wrote cgo flags: %s\n", path)
}

func main() {
	library := flag.String("lib", "", "库名，目前支持：quickjs-ng")
	flag.Parse()

	mustCheckTool("git")
	mustCheckTool("cmake")

	switch *library {
	case "quickjs-ng":
		buildQuickJSNG()
	case "":
		failf("Missing -lib, supported: quickjs-ng")
	default:
		failf("Unsupported -lib %q, supported: quickjs-ng", *library)
	}
}
