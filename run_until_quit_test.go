package fltk2go

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestRunUntilQuit(t *testing.T) { guitest.Run(t, testRunUntilQuit) }

func testRunUntilQuit(t *testing.T) {
	if !Lock() {
		t.Fatal("FLTK lock failed")
	}
	defer Unlock()

	runUntilQuitOrTimeout(t, "Quit", func() {
		time.Sleep(200 * time.Millisecond)
		Quit()
	})

	Quit()
	runUntilQuitOrTimeout(t, "Quit issued before the loop", nil)

	var quitSent atomic.Bool
	runUntilQuitOrTimeout(t, "the next Quit", func() {
		time.Sleep(200 * time.Millisecond)
		quitSent.Store(true)
		Quit()
	})
	if !quitSent.Load() {
		t.Fatal("second RunUntilQuit returned before the next Quit")
	}

	fltk_bridge.SetProgramShouldQuit(true)
	runUntilQuitOrTimeout(t, "program_should_quit", nil)
	if fltk_bridge.ProgramShouldQuit() {
		t.Fatal("program_should_quit stayed set after RunUntilQuit")
	}
}

func runUntilQuitOrTimeout(t *testing.T, reason string, before func()) {
	t.Helper()
	var timedOut atomic.Bool
	finished := make(chan struct{})
	go func() {
		if before != nil {
			before()
		}
		select {
		case <-finished:
		case <-time.After(3 * time.Second):
			timedOut.Store(true)
			Quit()
		}
	}()
	code := RunUntilQuit()
	close(finished)
	if timedOut.Load() {
		t.Fatalf("RunUntilQuit did not return after %s", reason)
	}
	if code != 0 {
		t.Fatalf("RunUntilQuit = %d", code)
	}
}
