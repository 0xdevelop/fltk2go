//go:build cgo && ((darwin && (amd64 || arm64)) || fltk2go_quickjs)

package quickjs_bridge

import (
	"runtime"
	"strings"
	"testing"
)

// newTestContext 建运行时与上下文，并保证测试在单一 OS 线程上跑。
func newTestContext(t *testing.T) (*JSRuntime, *JSContext) {
	t.Helper()
	runtime.LockOSThread()

	rt, err := NewJSRuntime()
	if err != nil {
		t.Fatalf("NewJSRuntime: %v", err)
	}

	ctx, err := rt.NewContext()
	if err != nil {
		rt.Close()
		t.Fatalf("NewContext: %v", err)
	}

	t.Cleanup(func() {
		ctx.Close()
		rt.Close()
		runtime.UnlockOSThread()
	})

	return rt, ctx
}

func TestEvalScriptReturnsValue(t *testing.T) {
	_, ctx := newTestContext(t)

	got, err := ctx.EvalScript("const a = 2; const b = 3; `${a * b}`", "test.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if got != "6" {
		t.Fatalf("EvalScript = %q, want %q", got, "6")
	}
}

func TestEvalScriptReportsException(t *testing.T) {
	_, ctx := newTestContext(t)

	_, err := ctx.EvalScript("throw new Error('boom')", "test.js")
	if err == nil {
		t.Fatal("EvalScript succeeded, want exception")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Fatalf("exception text = %q, want it to contain %q", err.Error(), "boom")
	}
}

func TestBytecodeRoundTrip(t *testing.T) {
	_, ctx := newTestContext(t)

	bytecode, err := ctx.CompileToBytecode("const values = [1, 2, 3]; `${values.reduce((a, b) => a + b, 0)}`", "sum.js")
	if err != nil {
		t.Fatalf("CompileToBytecode: %v", err)
	}
	if len(bytecode) == 0 {
		t.Fatal("CompileToBytecode returned empty bytecode")
	}

	got, err := ctx.EvalBytecode(bytecode)
	if err != nil {
		t.Fatalf("EvalBytecode: %v", err)
	}
	if got != "6" {
		t.Fatalf("EvalBytecode = %q, want %q", got, "6")
	}
}

func TestHostFunctionsAreCallableFromJS(t *testing.T) {
	_, ctx := newTestContext(t)

	if err := ctx.RegisterNumberFunction("hostAdd", 2, func(args []float64) float64 {
		var sum float64
		for _, v := range args {
			sum += v
		}
		return sum
	}); err != nil {
		t.Fatalf("RegisterNumberFunction: %v", err)
	}

	var received string
	if err := ctx.RegisterStringFunction("hostRecord", func(text string) {
		received = text
	}); err != nil {
		t.Fatalf("RegisterStringFunction: %v", err)
	}

	got, err := ctx.EvalScript("hostRecord('from js'); `${hostAdd(20, 22)}`", "host.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if got != "42" {
		t.Fatalf("hostAdd result = %q, want %q", got, "42")
	}
	if received != "from js" {
		t.Fatalf("hostRecord received %q, want %q", received, "from js")
	}
}

// 宿主回调里的 panic 必须在边界被拦住，不能穿过 QuickJS 的 C 栈帧。
func TestHostPanicDoesNotCrossCStack(t *testing.T) {
	_, ctx := newTestContext(t)

	if err := ctx.RegisterNumberFunction("hostBoom", 0, func([]float64) float64 {
		panic("host handler failure")
	}); err != nil {
		t.Fatalf("RegisterNumberFunction: %v", err)
	}

	got, err := ctx.EvalScript("`${hostBoom()}`", "panic.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if got != "0" {
		t.Fatalf("hostBoom result = %q, want %q", got, "0")
	}
}

// await 依赖宿主清空微任务队列，不清空就永远停在那里。
func TestPendingJobsDrivePromises(t *testing.T) {
	rt, ctx := newTestContext(t)

	if err := ctx.RegisterStringFunction("hostDone", func(string) {}); err != nil {
		t.Fatalf("RegisterStringFunction: %v", err)
	}

	if _, err := ctx.EvalScript("globalThis.resolved = 'pending'; Promise.resolve('ok').then(v => { globalThis.resolved = v; });", "promise.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	before, err := ctx.EvalScript("globalThis.resolved", "read.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if before != "pending" {
		t.Fatalf("before pump = %q, want %q", before, "pending")
	}

	executed, err := rt.ExecutePendingJobs()
	if err != nil {
		t.Fatalf("ExecutePendingJobs: %v", err)
	}
	if executed == 0 {
		t.Fatal("ExecutePendingJobs ran no jobs, want at least one")
	}

	after, err := ctx.EvalScript("globalThis.resolved", "read.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if after != "ok" {
		t.Fatalf("after pump = %q, want %q", after, "ok")
	}
}
