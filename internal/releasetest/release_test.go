// Package releasetest 在本地裸仓和模拟的 GitHub 接口上检查发版。
package releasetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type fixture struct {
	t                         *testing.T
	root, work, origin, state string
	env                       []string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("release.sh is run from macOS or Linux")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Parallel()
	root := t.TempDir()
	f := &fixture{t: t, root: root, work: filepath.Join(root, "work"), origin: filepath.Join(root, "origin.git"), state: filepath.Join(root, "state")}
	bin := filepath.Join(root, "bin")
	for _, dir := range []string{f.work, f.state, bin} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.copy("fake_gh.sh", filepath.Join(bin, "gh"))
	f.copy("../../release.sh", filepath.Join(f.work, "release.sh"))
	f.copy("../../git_tag.sh", filepath.Join(f.work, "git_tag.sh"))
	scripts := filepath.Join(f.work, ".github/scripts")
	if err := os.MkdirAll(scripts, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"only_queue_failures.sh", "requeue.sh", "fltk.sh"} {
		f.copy("../../.github/scripts/"+name, filepath.Join(scripts, name))
	}
	f.write("go.mod", "module example\n\ngo 1.26\n")
	f.write("config/config.go", "package config\n\nconst (\n\tProjectName    = \"demo\"\n\tProjectVersion = \"v0.0.2\"\n)\n")
	f.write("build.sh", "test \"${FAIL_CHECK:-}\" != yes\n")

	gitConfig := filepath.Join(root, "gitconfig")
	if err := os.WriteFile(gitConfig, []byte("[user]\n\tname = tester\n\temail = tester@example.invalid\n[init]\n\tdefaultBranch = main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL="+gitConfig, "GIT_CONFIG_NOSYSTEM=1",
		"FAKE_GH_STATE="+f.state, "FAKE_ORIGIN="+f.origin,
		"PLAN_101=success",
	)
	f.git("init", "-q", "--bare", f.origin)
	f.git("init", "-q")
	f.git("add", "--", ".github", "release.sh", "git_tag.sh", "build.sh", "go.mod", "config")
	f.git("commit", "-qm", "source")
	for _, tag := range []string{"v0.0.1", "v0.0.2", "latest"} {
		f.git("tag", tag)
	}
	f.git("remote", "add", "origin", f.origin)
	f.git("push", "-q", "-u", "origin", "main", "--tags")
	return f
}

func (f *fixture) copy(from, to string) {
	f.t.Helper()
	body, err := os.ReadFile(from)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(to, body, 0o755); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) write(name, body string) {
	f.t.Helper()
	path := filepath.Join(f.work, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) git(args ...string) string {
	f.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = f.work, f.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		f.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (f *fixture) release(env []string, args ...string) (string, error) {
	cmd := exec.Command("/bin/bash", append([]string{"./release.sh"}, args...)...)
	cmd.Dir, cmd.Env = f.work, append(append([]string{}, f.env...), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (f *fixture) mustRelease(env []string, args ...string) {
	f.t.Helper()
	if out, err := f.release(env, args...); err != nil {
		f.t.Fatalf("release.sh %v: %v\n%s", args, err, out)
	}
}

func (f *fixture) mustFail(want string, env []string, args ...string) {
	f.t.Helper()
	out, err := f.release(env, args...)
	if err == nil {
		f.t.Fatalf("release.sh %v succeeded, want failure\n%s", args, out)
	}
	if !strings.Contains(out, want) {
		f.t.Fatalf("output does not contain %q\n%s", want, out)
	}
}

func (f *fixture) wantLog(want ...string) {
	f.t.Helper()
	body, _ := os.ReadFile(filepath.Join(f.state, "log"))
	if got := strings.TrimSpace(string(body)); got != strings.Join(want, "\n") {
		f.t.Fatalf("gh actions:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

func TestReleaseOnlyPushesVersionCommit(t *testing.T) {
	f := newFixture(t)
	before := f.git("rev-parse", "HEAD")
	f.mustRelease(nil)
	f.wantLog("")
	if msg := f.git("log", "-1", "--format=%s", "origin/main"); !strings.HasPrefix(msg, "Prepare release v0.0.3_") {
		t.Fatal(msg)
	}
	if paths := f.git("diff", "--name-only", before, "origin/main"); paths != "changelog/v0.0.3.md\nconfig/config.go" {
		t.Fatal(paths)
	}
	if f.git("ls-remote", "--tags", "origin", "v0.0.3") != "" ||
		f.git("--git-dir", f.origin, "rev-parse", "latest") != before {
		t.Fatal("local script moved a release tag")
	}
}

func TestReleaseRequiresCleanMainAndSuccessfulCheck(t *testing.T) {
	f := newFixture(t)
	before := f.git("rev-parse", "HEAD")
	f.mustFail("Usage", nil, "typo")
	f.mustFail("高于", nil, "custom", "0.0.1")
	f.write("dirty", "x")
	f.mustFail("干净", nil)
	f.git("add", "--", "dirty")
	f.git("commit", "-qm", "local change")
	f.mustFail("同步", nil)
	f.git("push", "-q", "origin", "main")
	if _, err := f.release([]string{"FAIL_CHECK=yes"}); err == nil {
		t.Fatal("failed build should block push")
	}
	if f.git("rev-parse", "origin/main^") != before || !strings.Contains(f.git("diff", "--", "config/config.go"), "v0.0.3") {
		t.Fatal("unexpected push or version rollback")
	}
}

func TestReleaseResume(t *testing.T) {
	f := newFixture(t)
	f.mustRelease(nil)
	f.write("libs/fltk/linux/amd64/libfltk.a", "new")
	f.git("add", "--", "libs/fltk/linux/amd64")
	f.git("commit", "-qm", "build(fltk): 更新 linux/amd64 静态库")
	f.git("push", "-q", "origin", "main")
	f.mustRelease(nil, "--resume")
	f.wantLog("rerun 101 --failed")
	f.write("other", "different")
	f.git("add", "--", "other")
	f.git("commit", "-qm", "build(fltk): 更新 darwin/universal 静态库")
	f.git("push", "-q", "origin", "main")
	f.mustFail("发现其他提交", nil, "--resume", "101")
	f.wantLog("rerun 101 --failed")
}
