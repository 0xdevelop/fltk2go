package guitest

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

func TestMain(m *testing.M) { Main(m) }

// 主 goroutine 的编号固定为 1，并且在 init 中锁定在主线程上。
func onMainGoroutine() bool {
	buf := make([]byte, 64)
	return bytes.HasPrefix(buf[:runtime.Stack(buf, false)], []byte("goroutine 1 "))
}

func TestRunExecutesBodyOnMainThread(t *testing.T) {
	if onMainGoroutine() {
		t.Fatal("test goroutine is already the main goroutine")
	}
	ran := false
	Run(t, func(t *testing.T) {
		ran = true
		if !onMainGoroutine() {
			t.Error("body did not run on the main goroutine")
		}
	})
	if !ran {
		t.Fatal("Run returned before the body ran")
	}
}

func TestSkipInBodyEndsTestAndKeepsServing(t *testing.T) {
	continued := false
	var skipped bool
	t.Run("skip", func(t *testing.T) {
		defer func() { skipped = t.Skipped() }()
		Run(t, func(t *testing.T) { t.Skip("expected") })
		continued = true
	})
	if !skipped {
		t.Fatal("skip in the body was not reported on the test")
	}
	if continued {
		t.Fatal("test continued after the body was skipped")
	}
	TestRunExecutesBodyOnMainThread(t)
}

func TestPanicInBodyReachesTestAndKeepsServing(t *testing.T) {
	func() {
		defer func() {
			message, _ := recover().(string)
			if !strings.HasPrefix(message, "boom\n") || !strings.Contains(message, "guitest_test.go") {
				t.Fatalf("panic = %q, want the value and the body stack", message)
			}
		}()
		Run(t, func(*testing.T) { panic("boom") })
	}()
	TestRunExecutesBodyOnMainThread(t)
}
