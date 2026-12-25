// Package releasetest runs release.sh and git_tag.sh against a throwaway local
// remote, with gh replaced by fake_gh.sh.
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
	for _, name := range []string{"only_queue_failures.sh", "requeue.sh"} {
		f.copy("../../.github/scripts/"+name, filepath.Join(scripts, name))
	}
	f.write("go.mod", "module example\n\ngo 1.26\n")
	f.write("config/config.go", "package config\n\nconst (\n\tProjectName    = \"demo\"\n\tProjectVersion = \"v0.0.2\"\n)\n")
	f.write("fltk_build/check_prebuild.go", "//go:build ignore\n\npackage main\n\nfunc main() { hash() }\n")
	f.write("fltk_build/include_hash.go", "//go:build ignore\n\npackage main\n\nfunc hash() {}\n")

	gitConfig := filepath.Join(root, "gitconfig")
	if err := os.WriteFile(gitConfig, []byte("[user]\n\tname = tester\n\temail = tester@example.invalid\n[init]\n\tdefaultBranch = main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL="+gitConfig, "GIT_CONFIG_NOSYSTEM=1",
		"FAKE_GH_STATE="+f.state, "FAKE_ORIGIN="+f.origin,
		"FLTK2GO_RELEASE_QUEUE_WAIT=0", "FLTK2GO_RELEASE_POLL_WAIT=0",
		"PLAN_101=success", "PLAN_202=success",
	)
	f.git("init", "-q", "--bare", f.origin)
	f.git("init", "-q")
	f.git("add", ".")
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

// wantReleased checks that exactly one release commit was tagged and that it
// contains the libraries of both platforms.
func (f *fixture) wantReleased() {
	f.t.Helper()
	if n := f.git("rev-list", "--count", "--grep=Release:--:", "origin/main"); n != "1" {
		f.t.Fatalf("release commits = %s, want 1", n)
	}
	if tags := f.git("ls-remote", "--tags", "origin", "v0.0.4"); tags != "" {
		f.t.Fatalf("tagged twice: %s", tags)
	}
	tagged := f.git("--git-dir", f.origin, "ls-tree", "-r", "--name-only", "v0.0.3")
	for _, lib := range []string{"linux/amd64", "darwin/universal"} {
		if !strings.Contains(tagged, "libs/fltk/"+lib+"/libfltk.a") {
			f.t.Fatalf("v0.0.3 lacks %s:\n%s", lib, tagged)
		}
	}
}

func (f *fixture) wantNotReleased() {
	f.t.Helper()
	if tags := f.git("ls-remote", "--tags", "origin", "v0.0.3"); tags != "" {
		f.t.Fatalf("unexpected tag: %s", tags)
	}
}

func TestReleaseWithoutFailures(t *testing.T) {
	f := newFixture(t)
	f.mustRelease(nil)
	f.wantLog("dispatch")
	f.wantReleased()
}

func TestQueueFailureRerunsOnlyFailedJobs(t *testing.T) {
	f := newFixture(t)
	f.mustRelease([]string{"PLAN_101=queue queue success", "PLAN_202=queue success"})
	f.wantLog("dispatch", "rerun 101 --failed", "rerun 101 --failed", "rerun 202 --failed")
	f.wantReleased()
}

func TestRealFailureStopsWithoutRetry(t *testing.T) {
	for _, outcome := range []string{"fail", "failfast"} {
		t.Run(outcome, func(t *testing.T) {
			f := newFixture(t)
			f.mustFail("./release.sh --resume 101", []string{"PLAN_101=" + outcome})
			f.wantLog("dispatch")
			f.wantNotReleased()
		})
	}
}

func TestResumeAfterRetriesRunOut(t *testing.T) {
	for _, args := range [][]string{{"--resume"}, {"--resume", "101"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			f := newFixture(t)
			f.mustFail("no runner available after 1 retries", []string{"PLAN_101=queue", "FLTK2GO_RELEASE_QUEUE_RETRIES=1"})
			f.wantNotReleased()
			// Starting over is refused because other platforms already pushed.
			f.mustFail("./release.sh --resume", nil)
			f.mustRelease([]string{"PLAN_101=queue queue success"}, args...)
			f.wantLog("dispatch", "rerun 101 --failed", "rerun 101 --failed")
			f.wantReleased()
		})
	}
}

func TestResumeAfterPullingLibraryCommits(t *testing.T) {
	f := newFixture(t)
	f.mustFail("--resume 101", []string{"PLAN_101=fail"})
	f.git("pull", "-q", "--ff-only")
	f.mustRelease([]string{"PLAN_101=fail success"}, "--resume")
	f.wantLog("dispatch", "rerun 101 --failed")
	f.wantReleased()
}

func TestResumeAfterTagDoesNotTagAgain(t *testing.T) {
	f := newFixture(t)
	f.mustFail("--resume 202", []string{"PLAN_202=fail"})
	f.wantReleased()
	f.mustRelease([]string{"PLAN_202=fail success"}, "--resume")
	f.wantLog("dispatch", "rerun 202 --failed")
	f.wantReleased()
}

func TestResumeRefusesUnrelatedCommits(t *testing.T) {
	f := newFixture(t)
	f.mustFail("--resume 101", []string{"PLAN_101=fail"})
	f.git("pull", "-q", "--ff-only")
	f.write("other.txt", "other\n")
	f.git("add", "other.txt")
	f.git("commit", "-qm", "other")

	f.mustFail("commits that are not on origin/main", []string{"PLAN_101=fail success"}, "--resume")
	f.git("push", "-q")
	f.mustFail("unexpected path between source and main: other.txt", []string{"PLAN_101=fail success"}, "--resume")
	f.wantLog("dispatch")
	f.wantNotReleased()
}

func TestDroppedWatchIsNotAFailure(t *testing.T) {
	f := newFixture(t)
	f.mustRelease([]string{"FAKE_WATCH_DROPS=1"})
	f.wantLog("dispatch")
	f.wantReleased()
}

func TestInvalidArguments(t *testing.T) {
	f := newFixture(t)
	f.mustFail("usage:", nil, "--unknown")
	f.mustFail("run id must be a number", nil, "--resume", "abc")
	f.wantLog("")
}
