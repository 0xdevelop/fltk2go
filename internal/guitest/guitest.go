// Package guitest 让 GUI 测试在进程主线程上执行。macOS 只允许在主线程处理事件和
// 创建窗口，在测试里调用 runtime.LockOSThread 不能换到主线程。
//
// 用法：在包内声明 TestMain 并调用 Main，GUI 测试用 Run 执行测试体。
package guitest

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"testing"
)

var (
	calls   = make(chan func())
	serving atomic.Bool
)

// init 在主 goroutine 上执行，此时它就在进程主线程上。
func init() {
	runtime.LockOSThread()
}

// Main 供 TestMain 调用。它占用主线程执行 Run 提交的测试体，测试结束后退出进程。
func Main(m *testing.M) {
	serving.Store(true)
	go func() { os.Exit(m.Run()) }()
	serve()
}

// serve 依次执行测试体。测试体用 t.FailNow 或 t.Skip 结束时，继续执行后面的测试。
func serve() {
	defer serve()
	for call := range calls {
		call()
	}
}

// Run 在主线程上执行 body，并等待它结束。body 里可以照常使用 t.Fatal、t.Skip
// 和 recover。body 内不能再次调用 Run，也不能用 t.Run 启动会调用 Run 的子测试，
// 否则会互相等待。
func Run(t *testing.T, body func(t *testing.T)) {
	t.Helper()
	if !serving.Load() {
		t.Fatal("guitest: TestMain must call guitest.Main")
	}

	var (
		returned bool
		panicked any
		stack    []byte
	)
	done := make(chan struct{})
	calls <- func() {
		defer close(done)
		defer func() {
			if returned {
				return
			}
			if panicked = recover(); panicked != nil {
				stack = debug.Stack()
			}
		}()
		body(t)
		returned = true
	}
	<-done

	if panicked != nil {
		panic(fmt.Sprintf("%v\n\nmain thread stack:\n%s", panicked, stack))
	}
	if !returned {
		runtime.Goexit()
	}
}
