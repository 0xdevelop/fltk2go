package releasetest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	releaseStamp = "_2026-01-02_03:04:05_UTC"
	releaseBot   = "github-actions[bot]"
)

var sdkTargets = []string{"darwin/universal", "windows/amd64", "linux/amd64", "linux/arm64"}

type releaseObject = map[string]any

// newWorkflowFixture adds the Actions release script and skips retry waits.
func newWorkflowFixture(t *testing.T) *fixture {
	f := newFixture(t)
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not installed")
	}
	f.copy("../../.github/release.sh", filepath.Join(f.work, ".github/release.sh"))
	if err := os.WriteFile(filepath.Join(f.root, "bin/sleep"), []byte("#!/bin/bash\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git("add", "--", ".github/release.sh")
	f.git("commit", "-qm", "workflow")
	f.git("push", "-q", "origin", "main")
	return f
}

func (f *fixture) commitFile(path, subject string) string {
	f.t.Helper()
	f.write(path, subject+f.git("rev-parse", "HEAD"))
	f.git("add", "--", path)
	f.git("commit", "-qm", subject)
	return f.git("rev-parse", "HEAD")
}

func (f *fixture) commitSDK(target string) string {
	f.t.Helper()
	return f.commitFile("libs/fltk/"+target+"/libfltk.a", "build(fltk): 更新 "+target+" 静态库")
}

func (f *fixture) commitBump(version, subject, notes string) string {
	f.t.Helper()
	f.write("config/config.go", "package config\n\nconst ProjectVersion = \""+version+"\"\n")
	f.write("changelog/"+version+".md", notes)
	f.git("add", "--", "config/config.go", "changelog/"+version+".md")
	f.git("commit", "-qm", subject)
	return f.git("rev-parse", "HEAD")
}

func (f *fixture) notes(version string) string {
	f.t.Helper()
	body, err := os.ReadFile(filepath.Join(f.work, "changelog", version+".md"))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(body)
}

func (f *fixture) workflow(step, operation string, env ...string) (string, error) {
	f.t.Helper()
	head := f.git("rev-parse", "HEAD")
	cmd := exec.Command("/bin/bash", ".github/release.sh", step)
	cmd.Dir = f.work
	cmd.Env = append(append([]string{}, f.env...),
		"OPERATION="+operation, "GITHUB_REF=refs/heads/main", "GITHUB_SHA="+head,
		"GITHUB_REPOSITORY=owner/repo", "GITHUB_RUN_ID=900", "RUNNER_TEMP="+f.root,
		"GITHUB_OUTPUT="+filepath.Join(f.root, "output"))
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (f *fixture) store(name string, value any) {
	f.t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.state, name), raw, 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func releaseAssets(version string) []releaseObject {
	var assets []releaseObject
	for _, target := range sdkTargets {
		ext := "zip"
		if strings.HasPrefix(target, "darwin") {
			ext = "dmg"
		}
		for _, mode := range []string{"release", "test"} {
			assets = append(assets, releaseObject{
				"id": len(assets) + 1, "state": "uploaded", "size": 8, "label": "",
				"name":     "fltk2go_examples_" + mode + "_" + version + "_" + strings.Replace(target, "/", "_", 1) + "." + ext,
				"digest":   "sha256:" + strings.Repeat("a", 64),
				"uploader": releaseObject{"login": releaseBot},
			})
		}
	}
	return assets
}

func (f *fixture) publish(id int, version string) releaseObject {
	f.t.Helper()
	head := f.git("rev-parse", "HEAD")
	f.git("tag", "-f", version)
	f.git("tag", "-f", "latest")
	f.git("push", "-q", "-f", "origin", "main", "--tags")
	release := releaseObject{
		"id": id, "tag_name": version, "name": version, "target_commitish": head,
		"draft": false, "prerelease": false, "published_at": "2026-01-02T00:00:00Z",
		"author": releaseObject{"login": releaseBot}, "assets": releaseAssets(version),
	}
	f.store(fmt.Sprintf("release.%d.json", id), release)
	f.store("latest.json", release)
	return release
}

// staleDraft stores a draft and its finished run, both numbered id.
func (f *fixture) staleDraft(id int, version, start, target string, edit func(draft, run releaseObject)) {
	f.t.Helper()
	draft := releaseObject{
		"id": id, "tag_name": fmt.Sprintf("draft-%d-%s", id, target), "name": version, "target_commitish": target,
		"draft": true, "prerelease": false, "published_at": nil, "body": f.notes(version),
		"updated_at": "2026-01-02T00:00:00Z", "author": releaseObject{"login": releaseBot},
		"assets": releaseAssets(version)[:2],
	}
	run := releaseObject{
		"id": id, "name": "Release_Build", "path": ".github/workflows/release.yml", "event": "push",
		"head_branch": "main", "head_sha": start, "status": "completed", "conclusion": "failure",
		"repository":      releaseObject{"full_name": "owner/repo"},
		"head_repository": releaseObject{"full_name": "owner/repo"},
	}
	if edit != nil {
		edit(draft, run)
	}
	f.store(fmt.Sprintf("release.%d.json", id), draft)
	f.store(fmt.Sprintf("run.%d.json", id), run)
}

func TestChangelogFromRemoteLatest(t *testing.T) {
	f := newFixture(t)
	released := f.commitFile("a", "already released")
	f.git("push", "-q", "origin", "main")
	// Only the remote knows the new latest.
	for _, tag := range []string{"v0.0.2", "latest"} {
		f.git("--git-dir", f.origin, "update-ref", "refs/tags/"+tag, released)
	}
	f.commitFile("a", "fix before failure")
	f.git("push", "-q", "origin", "main")

	f.mustRelease(nil)
	first := f.notes("v0.0.3")
	if msg := f.git("log", "-1", "--format=%s"); !regexp.MustCompile(`^Prepare release v0\.0\.3_\d{4}-\d\d-\d\d_\d\d:\d\d:\d\d_UTC$`).MatchString(msg) {
		t.Fatal(msg)
	}
	if !regexp.MustCompile(`^## v0\.0\.3 ChangeLog\n\n- \S+ \S+ fix before failure\n$`).MatchString(first) {
		t.Fatalf("changelog:\n%s", first)
	}

	kept := []string{
		"Prepare release v0.0.3" + releaseStamp + " 的对照",
		"Revert \"Release:--: v0.0.3" + releaseStamp + "\"",
		"Release:--: v0.0.3_later",
		"Prepare release v01.0.3" + releaseStamp,
		"fix:  两个空格 100% \\n",
	}
	f.commitSDK("linux/amd64")
	f.commitFile("b", "Release:--: v0.0.3"+releaseStamp)
	for _, subject := range kept {
		f.commitFile("b", subject)
	}
	f.git("push", "-q", "origin", "main")
	f.mustRelease(nil)

	lines := strings.Split(strings.TrimSuffix(f.notes("v0.0.4"), "\n"), "\n")
	want := append([]string{"fix before failure", "build(fltk): 更新 linux/amd64 静态库"}, kept...)
	if len(lines) != len(want)+2 || lines[0] != "## v0.0.4 ChangeLog" || lines[1] != "" {
		t.Fatalf("changelog:\n%s", strings.Join(lines, "\n"))
	}
	for i, subject := range want {
		if got := strings.SplitN(lines[i+2], " ", 4)[3]; got != subject {
			t.Errorf("line %d = %q, want %q", i, got, subject)
		}
	}
	if f.notes("v0.0.3") != first {
		t.Fatal("earlier changelog changed")
	}
}

func TestReleaseSourceMarkers(t *testing.T) {
	for _, c := range []struct {
		subject string
		ok      bool
	}{
		{"Prepare release v0.0.3" + releaseStamp, true},
		{"Release:--: v0.0.3" + releaseStamp, true},
		{"Prepare release v0.0.30" + releaseStamp, false},
		{"Release:--: v0.0.4" + releaseStamp, false},
		{"Prepare release v0.0.3" + releaseStamp + " again", false},
		{"Release:--: v0.0.3_later", false},
	} {
		t.Run(c.subject, func(t *testing.T) {
			f := newWorkflowFixture(t)
			base := f.commitBump("v0.0.3", c.subject, "## v0.0.3 ChangeLog\n\n")
			f.commitSDK("windows/amd64")
			f.git("push", "-q", "origin", "main")
			out, err := f.workflow("source", "full")
			if !c.ok {
				if err == nil || !strings.Contains(out, "升版标题不合格") {
					t.Fatalf("err = %v\n%s", err, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if got, _ := os.ReadFile(filepath.Join(f.root, "output")); string(got) != "base="+base+"\n" {
				t.Fatalf("output %q", got)
			}
			f.mustRelease(nil, "--resume", "101")
			f.wantLog("rerun 101 --failed")
		})
	}
}

func TestWorkflowsKnowBothMarkers(t *testing.T) {
	for file, count := range map[string]int{"release.yml": 2, "test.yml": 1, "requeue.yml": 1} {
		body, err := os.ReadFile("../../.github/workflows/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{"'Prepare release v')", "'Release:--: v')"} {
			if got := strings.Count(string(body), marker); got != count {
				t.Errorf("%s: %s appears %d times, want %d", file, marker, got, count)
			}
		}
		// run-name replaces the workflow name that requeue.sh reads.
		if file != "requeue.yml" && strings.Contains(string(body), "\nrun-name:") {
			t.Errorf("%s sets run-name", file)
		}
	}
}

func TestCleanupDropsOnlyStaleDrafts(t *testing.T) {
	f := newWorkflowFixture(t)
	f.publish(1, "v0.0.1")
	f.publish(2, "v0.0.2")

	old := "Release:--: v0.0.3" + releaseStamp
	base := f.commitBump("v0.0.3", old, "## v0.0.3 ChangeLog\n\n"+old+"\n\n- change\n")
	middle := f.commitSDK(sdkTargets[0])
	for _, target := range sdkTargets[1:] {
		f.commitSDK(target)
	}
	pinned := f.git("rev-parse", "HEAD")
	mixed := f.commitFile("fix", "fix after failure")

	f.git("checkout", "-q", "-b", "side", pinned)
	side := f.commitSDK("linux/amd64")
	f.git("checkout", "-q", "main")

	f.git("push", "-q", "origin", "main")
	f.mustRelease(nil)
	current := f.git("rev-parse", "HEAD")
	f.publish(3, "v0.0.4")

	dispatch := func(_, run releaseObject) { run["event"] = "workflow_dispatch" }
	f.staleDraft(11, "v0.0.3", base, pinned, nil)
	f.staleDraft(12, "v0.0.3", middle, pinned, dispatch)
	f.staleDraft(13, "v0.0.4", current, current, func(d, _ releaseObject) { d["assets"] = []releaseObject{} })

	user := releaseObject{"login": "someone"}
	other := releaseObject{"full_name": "fork/repo"}
	keep := []func(d, r releaseObject){
		func(d, _ releaseObject) { d["author"] = user },
		func(d, _ releaseObject) { d["author"] = nil },
		func(d, _ releaseObject) { d["name"] = nil },
		func(d, _ releaseObject) { d["name"] = "v0.0.9" },
		func(d, _ releaseObject) { d["name"] = "v0.0.2" },
		func(d, _ releaseObject) { d["name"] = "v0.0.4" },
		func(d, _ releaseObject) { d["tag_name"] = "untagged-1" },
		func(d, _ releaseObject) { d["target_commitish"] = middle },
		func(d, _ releaseObject) { d["body"] = "edited" },
		func(d, _ releaseObject) { d["prerelease"] = true },
		func(d, _ releaseObject) { d["updated_at"] = nil },
		func(d, _ releaseObject) { d["assets"].([]releaseObject)[0]["uploader"] = user },
		func(d, _ releaseObject) { d["assets"].([]releaseObject)[0]["name"] = "extra.zip" },
		func(_, r releaseObject) { r["status"], r["conclusion"] = "in_progress", nil },
		func(_, r releaseObject) { r["status"] = "queued" },
		func(_, r releaseObject) { r["conclusion"] = "skipped" },
		func(_, r releaseObject) { r["conclusion"] = "success" },
		func(d, _ releaseObject) { delete(d, "published_at") },
		func(_, r releaseObject) { r["id"] = 1 },
		func(_, r releaseObject) { r["path"] = ".github/workflows/other.yml" },
		func(_, r releaseObject) { r["event"] = "pull_request" },
		func(_, r releaseObject) { r["head_branch"] = "dev" },
		func(_, r releaseObject) { r["repository"] = other },
		func(_, r releaseObject) { r["head_repository"] = other },
		func(_, r releaseObject) { r["head_repository"] = nil },
		func(_, r releaseObject) { r["head_sha"] = middle },
		func(_, r releaseObject) { r["head_sha"] = current },
		func(d, r releaseObject) { dispatch(d, r); r["head_sha"] = f.git("rev-parse", base+"^") },
	}
	for i, edit := range keep {
		f.staleDraft(100+i, "v0.0.3", base, pinned, edit)
	}
	f.staleDraft(201, "v0.0.3", base, mixed, nil)
	f.staleDraft(202, "v0.0.3", mixed, mixed, dispatch)
	f.staleDraft(203, "v0.0.3", base, side, nil)
	f.staleDraft(204, "v0.0.3", base, strings.Repeat("0", 40), nil)
	f.staleDraft(900, "v0.0.4", current, current, nil)

	if out, err := f.workflow("cleanup", "full"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// keep=2 still rotates v0.0.1 out.
	f.wantLog("delete 1", "delete 11", "delete 12", "delete 13")
	if tags := f.git("--git-dir", f.origin, "tag"); tags != "latest\nv0.0.2\nv0.0.4" {
		t.Fatal(tags)
	}
	if out, err := f.workflow("cleanup", "cleanup"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	f.wantLog("delete 1", "delete 11", "delete 12", "delete 13")
}

func staleFixture(t *testing.T) (*fixture, releaseObject) {
	f := newWorkflowFixture(t)
	f.mustRelease(nil)
	base := f.git("rev-parse", "HEAD")
	pinned := f.commitSDK("linux/arm64")
	f.staleDraft(11, "v0.0.3", base, pinned, nil)
	f.git("push", "-q", "origin", "main")
	f.mustRelease(nil)
	return f, f.publish(4, "v0.0.4")
}

func TestCleanupRetriesStaleDraft(t *testing.T) {
	f, _ := staleFixture(t)
	mutate := filepath.Join(f.state, "mutate.11")
	for _, change := range []string{
		`.draft=false | .tag_name="v0.0.3"`,
		`.updated_at="2026-01-03T00:00:00Z"`,
		`.body+="\n"`,
		`.assets[0].digest="sha256:changed"`,
		`.assets[0].uploader.login="someone"`,
		`del(.assets[0])`,
	} {
		if err := os.WriteFile(mutate, []byte(change), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := f.workflow("cleanup", "full"); err == nil || !strings.Contains(out, "已变化") {
			t.Fatalf("%s: err = %v\n%s", change, err, out)
		}
	}
	if err := os.WriteFile(mutate, []byte(`error("unreadable")`), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := f.workflow("cleanup", "full"); err == nil || !strings.Contains(out, "回读草稿 11 失败") {
		t.Fatalf("err = %v\n%s", err, out)
	}
	os.Remove(mutate)
	if out, err := f.workflow("cleanup", "full", "DELETE_FAIL=11"); err == nil || !strings.Contains(out, "补跑") {
		t.Fatalf("err = %v\n%s", err, out)
	}
	run := filepath.Join(f.state, "run.11.json")
	os.Rename(run, run+".off")
	if out, err := f.workflow("cleanup", "cleanup"); err == nil || !strings.Contains(out, "读不到") {
		t.Fatalf("err = %v\n%s", err, out)
	}
	os.Rename(run+".off", run)
	f.wantLog("")
	if out, err := f.workflow("cleanup", "cleanup"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	f.wantLog("delete 11")
}

func TestCleanupNeedsVerifiedRelease(t *testing.T) {
	f, latest := staleFixture(t)
	head := f.git("rev-parse", "HEAD")
	refused := func(name string, env ...string) {
		t.Helper()
		if out, err := f.workflow("cleanup", "full", env...); err == nil {
			t.Fatalf("%s: cleanup ran\n%s", name, out)
		}
		f.wantLog("")
	}
	remote := func(args ...string) { f.git(append([]string{"--git-dir", f.origin}, args...)...) }

	refused("other commit", "TARGET_SHA="+f.git("rev-parse", "HEAD^"))
	remote("update-ref", "refs/tags/latest", f.git("rev-parse", "v0.0.2"))
	refused("latest tag")
	remote("update-ref", "refs/tags/latest", head)
	remote("update-ref", "refs/tags/v0.0.5", head)
	refused("highest tag")
	remote("update-ref", "-d", "refs/tags/v0.0.5")

	for key, value := range map[string]any{
		"tag_name": "v0.0.3", "assets": releaseAssets("v0.0.4")[:7], "draft": nil, "prerelease": nil,
	} {
		saved := latest[key]
		latest[key] = value
		f.store("latest.json", latest)
		refused(key)
		latest[key] = saved
	}
	f.store("latest.json", latest)
	if out, err := f.workflow("cleanup", "full"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	f.wantLog("delete 11")
}
