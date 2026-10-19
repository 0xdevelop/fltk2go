//go:build cgo && ((darwin && (amd64 || arm64)) || fltk2go_quickjs)

package quickjs_bridge

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

// 跨界调用开销决定哪些路径允许经过 JS：
// 用户操作级调用可以，逐帧或逐单元格的调用不行。
func BenchmarkHostNumberCallFromJS(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	rt, _ := NewJSRuntime()
	defer rt.Close()
	ctx, _ := rt.NewContext()
	defer ctx.Close()

	if err := ctx.RegisterNumberFunction("hostAdd", 2, func(args []float64) float64 {
		return args[0] + args[1]
	}); err != nil {
		b.Fatalf("RegisterNumberFunction: %v", err)
	}

	script := fmt.Sprintf(`
		let total = 0;
		for (let i = 0; i < %d; i++) { total = hostAdd(total, 1); }
		`+"`${total}`", b.N)

	b.ResetTimer()
	got, err := ctx.EvalScript(script, "bench_host.js")
	b.StopTimer()

	if err != nil {
		b.Fatalf("EvalScript: %v", err)
	}
	if got != fmt.Sprintf("%d", b.N) {
		b.Fatalf("total = %q, want %d", got, b.N)
	}
}

// 同一循环不跨界的基线，两者相减就是跨界本身的成本。
func BenchmarkPureJSLoopBaseline(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	rt, _ := NewJSRuntime()
	defer rt.Close()
	ctx, _ := rt.NewContext()
	defer ctx.Close()

	script := fmt.Sprintf(`
		let total = 0;
		const add = (a, b) => a + b;
		for (let i = 0; i < %d; i++) { total = add(total, 1); }
		`+"`${total}`", b.N)

	b.ResetTimer()
	if _, err := ctx.EvalScript(script, "bench_pure.js"); err != nil {
		b.Fatalf("EvalScript: %v", err)
	}
	b.StopTimer()
}

// GC 是整轮同步执行的，停顿长度决定它能不能放在帧间隙里跑。
func TestGCPauseAtObjectCounts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped in short mode")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for _, objects := range []int{10_000, 100_000, 500_000} {
		rt, _ := NewJSRuntime()
		ctx, _ := rt.NewContext()

		script := fmt.Sprintf(`
			globalThis.kept = [];
			for (let i = 0; i < %d; i++) { globalThis.kept.push({ i, tag: 'node' }); }
			'ok'`, objects)
		if _, err := ctx.EvalScript(script, "gc_setup.js"); err != nil {
			t.Fatalf("EvalScript: %v", err)
		}

		start := time.Now()
		rt.RunGC()
		elapsed := time.Since(start)

		t.Logf("RunGC with %d live objects: %v", objects, elapsed)

		ctx.Close()
		rt.Close()
	}
}
