// Package timer runs functions later on the UI thread, where they may change
// the interface directly. All functions must be called on the UI thread, and
// timers only fire while the event loop runs.
package timer

import (
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

// minInterval keeps a repeating timer from starving the event loop.
const minInterval = time.Millisecond

// Timer is a scheduled function.
type Timer struct {
	id       fltk_bridge.TimeoutID
	interval time.Duration // 0 for a one-shot timer
	active   bool
	fn       func()
}

// After calls fn once after d.
func After(d time.Duration, fn func()) *Timer {
	return start(&Timer{fn: fn}, d)
}

// Every calls fn each interval until Stop is called.
func Every(interval time.Duration, fn func()) *Timer {
	interval = max(interval, minInterval)
	return start(&Timer{fn: fn, interval: interval}, interval)
}

func start(t *Timer, d time.Duration) *Timer {
	if t.fn == nil {
		return t
	}
	t.active = true
	t.id = fltk_bridge.StartTimeout(max(d, 0).Seconds(), t.fire)
	return t
}

func (t *Timer) fire() {
	if t.interval == 0 {
		t.active = false
		t.fn()
		return
	}
	// Schedule first: fn may stop the timer, or block in a modal dialog.
	t.id = fltk_bridge.ContinueTimeout(t.interval.Seconds(), t.fire)
	t.fn()
}

// Stop cancels the timer. It may be called repeatedly, on a nil timer, and
// from the timer's own function.
func (t *Timer) Stop() {
	if t != nil && t.active {
		t.active = false
		fltk_bridge.RemoveTimeout(t.id)
	}
}

// Active reports whether the function will be called again.
func (t *Timer) Active() bool { return t != nil && t.active }
