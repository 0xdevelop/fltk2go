package releasetest

import (
	"os/exec"
	"strings"
	"testing"
)

// requeue runs requeue.sh the way requeue.yml does, after the first attempt of
// run 101. Later values in env win.
func (f *fixture) requeue(env ...string) (string, error) {
	cmd := exec.Command("/bin/bash", ".github/scripts/requeue.sh")
	cmd.Dir = f.work
	cmd.Env = append(append(append([]string{}, f.env...),
		"RUN_ID=101", "RUN_ATTEMPT=1", "RUN_WORKFLOW=FLTK_Prebuild", "RUN_SECONDS=900",
		"HEAD_REPO=owner/repo", "HEAD_BRANCH=main", "HEAD_SHA=new",
		"REQUEUE_API_WAIT=0", "REQUEUE_BACKOFF=0"), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestRequeue(t *testing.T) {
	const rerun = "rerun 101 --failed"
	for _, c := range []struct {
		name string
		env  []string
		log  string
		out  string
	}{
		{"queue failure", []string{"PLAN_101=queue"}, rerun, "attempt 2 of 40"},
		{"rejected right away", []string{"PLAN_101=queue", "RUN_SECONDS=5"}, rerun, "attempt 2 of 40"},
		{"real failure", []string{"PLAN_101=fail"}, "", "leaving it alone"},
		{"cancelled by a real failure", []string{"PLAN_101=failfast"}, "", "leaving it alone"},
		{"queue and real failure", []string{"PLAN_101=mixed"}, "", "leaving it alone"},
		{"release gives up", []string{"PLAN_101=queue", "RUN_ATTEMPT=40"}, "", "giving up"},
		{"already rerun", []string{"PLAN_101=queue", "RUN_ATTEMPT=2"}, "", "already running again"},
		{"tests", []string{"PLAN_101=queue", "RUN_WORKFLOW=Test"}, rerun, "attempt 2 of 4)"},
		{"tests give up", []string{"PLAN_101=queue", "RUN_WORKFLOW=Test", "RUN_ATTEMPT=4"}, "", "giving up"},
		{"tests of an old commit", []string{"PLAN_101=queue", "RUN_WORKFLOW=Test", "HEAD_SHA=old"}, "", "has moved on"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			out, err := f.requeue(c.env...)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if !strings.Contains(out, c.out) {
				t.Fatalf("output does not contain %q\n%s", c.out, out)
			}
			f.wantLog(c.log)
		})
	}
}

func TestRequeueReportsUnreadableRun(t *testing.T) {
	f := newFixture(t)
	if out, err := f.requeue("PLAN_101=unreadable"); err == nil || !strings.Contains(out, "cannot read the jobs") {
		t.Fatalf("err = %v\n%s", err, out)
	}
	f.wantLog("")
}

// requeue.yml normally reruns the jobs; release.sh must not do it again.
func TestReleaseLeavesRerunToWorkflow(t *testing.T) {
	f := newFixture(t)
	f.mustRelease([]string{"PLAN_101=queue success", "FAKE_REQUEUED=1", "FLTK2GO_RELEASE_QUEUE_WAIT=300"})
	f.wantLog("dispatch")
	f.wantReleased()
}
