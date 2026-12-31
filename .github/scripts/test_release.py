"""用本地裸仓和模拟的 gh 检查 release.sh 与 git_tag.sh。用法：python3 .github/scripts/test_release.py"""
import os, pathlib, re, shutil, subprocess, tempfile, unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]

# Release 的状态存在 $STATE/<版本>：true 是草稿，false 已公开
GH = r'''#!/usr/bin/env bash
echo "$*" >> "$STATE/log"
case "$1 $2" in
    "release list") ls "$STATE" | grep '^v' ;;
    "release delete") rm "$STATE/$3" ;;
    "release create") [[ ! -e $STATE/$3 && $4 == --draft ]] && echo true > "$STATE/$3" && [[ -z ${FAIL_UPLOAD:-} ]] ;;
    "release edit")
        [[ -z ${FAIL_PUBLISH:-} && -e $STATE/$3 && $4 == --draft=false ]] && git ls-remote --exit-code origin "refs/tags/$3" >/dev/null &&
            echo false > "$STATE/$3" ;;
esac
'''
PLATFORM = r'''
case "$1" in
    sdk) mkdir -p libs/fltk/$TARGET_OS; echo "$LIB" > libs/fltk/$TARGET_OS/lib.a; echo "${HEADER:-same}" > libs/fltk/common.h; [[ -z ${STRAY:-} ]] || echo x > code.txt ;;
    package) grep -q "$VERSION" config/config.go && [[ -z ${FAIL_BUILD:-} ]] ;;
esac
'''


class Release(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = pathlib.Path(temp.name)
        for name, body in {"bin/gh": GH, "bin/sleep": "#!/bin/sh\n"}.items():
            self.write(self.root / name, body).chmod(0o755)
        self.state = self.root / "state"
        self.state.mkdir()
        self.remote = self.root / "o/r.git"
        self.env = {**os.environ, "PATH": f"{self.root}/bin:{os.environ['PATH']}", "STATE": str(self.state), "GITHUB_ACTIONS": "true",
                    "GITHUB_OUTPUT": str(self.root / "output"), "GIT_CONFIG_GLOBAL": os.devnull, "GIT_CONFIG_NOSYSTEM": "1",
                    **{f"GIT_{role}_{key}": "t@example.invalid" for role in ("AUTHOR", "COMMITTER") for key in ("NAME", "EMAIL")}}
        subprocess.run(["git", "init", "-q", "--bare", "-b", "main", self.remote], check=True, env=self.env)
        self.dev = self.clone()
        for name in ("release.sh", "git_tag.sh"):
            shutil.copy(ROOT / name, self.dev / name)
        self.write(self.dev / ".github/scripts/fltk.sh", PLATFORM)
        self.write(self.dev / "fltk_bridge/keep", "")
        self.write(self.dev / "config/config.go", 'const (\n\tProjectName    = "r"\n\tProjectVersion = "v0.0.9"\n)\n')
        self.push("first")
        self.git(self.dev, "push", "-q", "origin", "HEAD:refs/tags/v0.0.9", "HEAD:refs/tags/latest")
        self.push("feat: second")

    def write(self, path, body):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(body)
        return path

    def git(self, where, *args):
        place = [f"--git-dir={where}"] if where == self.remote else ["-C", str(where)]
        return subprocess.run(["git", *place, *args], check=True, text=True, capture_output=True, env=self.env).stdout.strip()

    def clone(self):
        where = pathlib.Path(tempfile.mkdtemp(dir=self.root))
        subprocess.run(["git", "clone", "-q", self.remote, where], check=True, env=self.env, capture_output=True)
        return where

    def push(self, message):
        self.write(self.dev / "code.txt", message)
        self.git(self.dev, "add", ".")
        self.git(self.dev, "commit", "-q", "-m", message)
        self.git(self.dev, "push", "-q", "origin", "HEAD:main")

    def refs(self):
        return self.git(self.remote, "show-ref")

    def run_step(self, where, *args, ok=True, script="./release.sh", **env):
        result = subprocess.run(["bash", script, *args], cwd=where, text=True, capture_output=True, env={**self.env, **env})
        self.assertEqual(result.returncode == 0, ok, result.stdout + result.stderr)
        return result.stdout + result.stderr

    def pin(self, **env):
        """相当于 Pin 任务，返回后面任务检出用的仓库和版本号"""
        job = self.clone()
        self.run_step(job, "pin", **env)
        self.git(job, "checkout", "-q", "--", ".")
        return job, (self.root / "output").read_text().split("version=")[-1].strip()

    def test_release(self):
        jobs = {name: self.clone() for name in ("linux", "darwin", "windows")}  # 同时开始，后推的要接在前面
        for name, job in jobs.items():
            self.run_step(job, "prebuild", TARGET_OS=name, TARGET_ARCH="x", LIB=name)
        job, version = self.pin()
        self.assertEqual(version, "v0.0.10")
        self.run_step(self.clone(), "build", VERSION=version)
        self.write(job / "dist/package.zip", "")
        self.run_step(job, "publish", VERSION=version)
        self.assertIn("dist/package.zip", (self.state / "log").read_text())
        subjects = self.git(self.remote, "log", "--format=%s", "v0.0.9..main").splitlines()
        self.assertRegex(subjects[0], r"^Release:--: v0\.0\.10_")
        self.assertEqual(sorted(subjects[1:]), sorted(["feat: second"] + [f"build: 更新 {name}/x 前置产物" for name in jobs]))
        self.assertEqual(len({self.git(self.remote, "rev-parse", ref) for ref in ("main", version, "latest")}), 1)
        self.assertIn("feat: second", self.git(self.remote, "show", f"main:changelog/{version}.md"))
        self.assertEqual((self.state / version).read_text().strip(), "false")

    def test_unchanged_prebuild_and_dry_run_commit_nothing(self):
        self.run_step(self.clone(), "prebuild", TARGET_OS="linux", TARGET_ARCH="x", LIB="1")
        before = self.refs()
        self.run_step(self.clone(), "prebuild", TARGET_OS="linux", TARGET_ARCH="x", LIB="1")
        self.run_step(self.clone(), "prebuild", TARGET_OS="linux", TARGET_ARCH="x", LIB="2", DRY_RUN="true")
        self.assertEqual(self.refs(), before)

    def test_prebuild_touching_other_files_stops_even_in_dry_run(self):
        output = self.run_step(self.clone(), "prebuild", ok=False, TARGET_OS="linux", TARGET_ARCH="x", LIB="1", STRAY="1", DRY_RUN="true")
        self.assertIn("以外的文件", output)

    def test_conflicting_prebuild_stops(self):
        first, second = self.clone(), self.clone()
        self.run_step(first, "prebuild", TARGET_OS="linux", TARGET_ARCH="x", LIB="1", HEADER="a")
        before = self.refs()
        self.assertIn("冲突", self.run_step(second, "prebuild", ok=False, TARGET_OS="darwin", TARGET_ARCH="x", LIB="1", HEADER="b"))
        self.assertEqual(self.refs(), before)

    def test_failed_build_keeps_version(self):
        before = self.refs()
        job, version = self.pin()
        self.run_step(job, "build", ok=False, VERSION=version, FAIL_BUILD="1")
        self.assertEqual((self.refs(), self.pin()[1]), (before, version))

    def test_new_commit_on_main_is_rejected(self):
        job, version = self.pin()
        self.push("feat: third")
        before = self.refs()
        self.assertIn("重新发版", self.run_step(job, "publish", ok=False, VERSION=version))
        self.assertEqual((self.refs(), (self.state / version).read_text().strip()), (before, "true"))

    def test_interrupted_release_can_be_rerun(self):
        before = self.refs()
        job, version = self.pin()
        self.run_step(job, "publish", ok=False, VERSION=version, FAIL_UPLOAD="1")
        self.assertEqual(self.refs(), before)  # 包没传完，什么都不写入
        self.run_step(job, "publish", ok=False, VERSION=version, FAIL_PUBLISH="1")
        before = self.refs()
        self.assertIn(f"refs/tags/{version}", before)
        self.run_step(self.clone(), "publish", VERSION=version)
        self.assertEqual((self.refs(), (self.state / version).read_text().strip()), (before, "false"))

    def test_first_release_lists_all_commits(self):
        self.git(self.dev, "push", "-q", "origin", ":refs/tags/latest", ":refs/tags/v0.0.9")
        job, version = self.pin()
        self.run_step(job, "publish", VERSION=version)
        self.assertRegex(self.git(self.remote, "show", f"main:changelog/{version}.md"), r"first\n.* feat: second")

    def test_old_version_is_rejected(self):
        for version in ("v0.0.9", "v0.0.8", "0.1"):
            self.run_step(self.clone(), "pin", ok=False, VERSION=version)

    def test_existing_tag_is_rejected_before_build(self):
        self.git(self.dev, "push", "-q", "origin", "HEAD:refs/tags/v0.0.10")
        self.assertIn("已有标签", self.run_step(self.clone(), "pin", ok=False))

    def test_cleanup_keeps_recent_or_all(self):
        script = (ROOT / "release.sh").read_text()
        self.assertIn("\nkeep=2 ", script)
        versions = ["v0.0.10", "v0.0.8", "v0.0.9"]
        for keep, left in (("", versions), ("0", versions), ("2", ["v0.0.10", "v0.0.9"])):
            for version in versions:
                self.write(self.state / version, "false")
            self.write(self.dev / "release.sh", script.replace("\nkeep=2 ", f"\nkeep={keep} "))
            self.run_step(self.dev, "cleanup")
            self.assertEqual(sorted(path.name for path in self.state.glob("v*")), left)

    def test_empty_build_is_skipped(self):
        job, version = self.pin()
        script = re.sub(r"(?m)^build='[^']*'", "build=''", (job / "release.sh").read_text())
        self.write(job / "release.sh", script)
        self.write(job / "input", "exit 9")
        with open(job / "input") as stdin:
            subprocess.run(["bash", "./release.sh", "build"], cwd=job, stdin=stdin, check=True, env={**self.env, "VERSION": version})

    def test_local_command_only_triggers(self):
        for args, version in (([], ""), (["auto"], ""), (["v1.0.0"], "v1.0.0")):
            self.run_step(self.dev, *args, script="./git_tag.sh", GITHUB_ACTIONS="")
            self.assertEqual((self.state / "log").read_text().splitlines()[-1],
                             f"workflow run release.yml -R o/r --ref main -f version={version}")
        self.assertEqual(self.git(self.dev, "status", "--porcelain"), "")


if __name__ == "__main__":
    unittest.main()
