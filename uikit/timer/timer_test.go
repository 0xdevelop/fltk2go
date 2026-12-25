package timer

import (
	"testing"
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func run(d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); {
		fltk_bridge.Wait(0.005)
	}
}

func TestTimers(t *testing.T) { guitest.Run(t, testTimers) }

func testTimers(t *testing.T) {
	once, cancelled, repeated, stoppedInside := 0, 0, 0, 0
	one := After(10*time.Millisecond, func() { once++ })
	After(10*time.Millisecond, func() { cancelled++ }).Stop()
	every := Every(10*time.Millisecond, func() { repeated++ })
	var self *Timer
	self = Every(10*time.Millisecond, func() {
		stoppedInside++
		self.Stop()
	})
	if !one.Active() || !every.Active() {
		t.Fatal("new timers are not active")
	}
	run(200 * time.Millisecond)
	if once != 1 || one.Active() {
		t.Errorf("one-shot timer ran %d times, active = %v", once, one.Active())
	}
	if cancelled != 0 {
		t.Error("a stopped timer ran")
	}
	if repeated < 3 {
		t.Errorf("repeating timer ran %d times, want at least 3", repeated)
	}
	if stoppedInside != 1 {
		t.Errorf("a timer that stops itself ran %d times", stoppedInside)
	}
	every.Stop()
	every.Stop()
	before := repeated
	run(50 * time.Millisecond)
	if repeated != before {
		t.Error("the repeating timer ran after Stop")
	}
	one.Stop() // already fired
	(*Timer)(nil).Stop()
	if After(0, nil).Active() {
		t.Error("a timer without a function is active")
	}
}
