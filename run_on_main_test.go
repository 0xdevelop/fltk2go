package fltk2go

import (
	"testing"
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestRunOnMainFromGoroutines(t *testing.T) { guitest.Run(t, testRunOnMain) }

func testRunOnMain(t *testing.T) {
	if RunOnMain(nil) {
		t.Fatal("a nil function was accepted")
	}
	Lock()
	defer Unlock()
	const want = 50
	ran := 0 // only touched on the UI thread, so the race detector checks the claim
	for range want {
		go RunOnMain(func() { ran++ })
	}
	for end := time.Now().Add(5 * time.Second); ran < want && time.Now().Before(end); {
		fltk_bridge.Wait(0.05)
	}
	if ran != want {
		t.Fatalf("%d of %d functions ran", ran, want)
	}
}
