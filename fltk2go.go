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

// RunUntilQuit runs the event loop until Quit or FLTK reports that the
// program should quit. Unlike Run, hiding or closing the last window does
// not end the loop. Applications that never call RunUntilQuit keep the
// existing Run behavior.
//
// On macOS, FLTK sets program_should_quit only after a system quit has
// closed every window. RunUntilQuit returns when that flag is set. A Quit
// issued before the loop starts is kept. The quit request is consumed when
// the loop returns so a later call can run again.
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

// Quit asks RunUntilQuit to return. It does not exit the process.
// The flag is atomic so Quit may be called from another goroutine.
// The wake only interrupts the FLTK wait; it does not carry the flag.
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

// FltkVersion [☑]Option
/*
	en: Get `fltk` binding version;
	zh-CN: 获取绑定的`fltk`版本;
	@return [☑]string en: version string;zh-CN: 版本字符串;
*/
func FltkVersion() string {
	return config.FLTKPreBuildVersion
}

// Version [☑]Option
/*
	en: Get `fltk_go` version;
	zh-CN: 获取`fltk_go`版本;
	@return [☑]string en: version string;zh-CN: 版本字符串;
*/
func Version() string {
	return config.ProjectVersion
}
