package fltk2go

import "C"
import (
	"sync/atomic"

	"github.com/0xdevelop/fltk2go/config"
	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

var quitRequested atomic.Bool

func Run() int {
	return fltk_bridge.Run()
}

// RunUntilQuit runs the event loop until Quit is called or the system asks the
// program to quit. Unlike Run, it keeps running after the last window is hidden
// or closed. A Quit issued before the loop starts is kept. It can be called
// again after it returns.
//
// On macOS, a system quit ends the loop only after every window has closed.
func RunUntilQuit() int {
	for {
		if quitRequested.Swap(false) {
			fltk_bridge.SetProgramShouldQuit(false)
			return 0
		}
		if fltk_bridge.ProgramShouldQuit() {
			fltk_bridge.SetProgramShouldQuit(false)
			return 0
		}
		fltk_bridge.Wait(1e20)
	}
}

// Quit asks RunUntilQuit to return. It does not exit the process and may be
// called from any goroutine.
func Quit() {
	quitRequested.Store(true)
	fltk_bridge.AwakeNullMessage()
}

// RunOnMain runs fn on the UI thread and returns without waiting for it. It
// is the only safe way to change the interface from another goroutine. Call
// Lock once on the main thread before the event loop starts, or requests from
// other goroutines may not wake it. It returns false if the queue is full.
func RunOnMain(fn func()) bool {
	return fn != nil && fltk_bridge.Awake(fn)
}

// Lock prepares FLTK for requests from other goroutines.
func Lock() bool {
	return fltk_bridge.Lock()
}
func Unlock() {
	fltk_bridge.Unlock()
}

// FltkVersion returns the version of the bundled FLTK library.
func FltkVersion() string {
	return config.FLTKPreBuildVersion
}

// Version returns the version of fltk2go.
func Version() string {
	return config.ProjectVersion
}
