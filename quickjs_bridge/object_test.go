//go:build cgo && ((darwin && (amd64 || arm64)) || fltk2go_quickjs)

package quickjs_bridge

import (
	"errors"
	"strings"
	"testing"
)

// 建一个最小的"控件"类：JS 侧拿到句柄对象并调它的方法，Go 侧只见句柄号。
func TestHandleObjectMethodsReachGo(t *testing.T) {
	_, ctx := newTestContext(t)

	class, err := ctx.DefineClass("TestWidget")
	if err != nil {
		t.Fatalf("DefineClass: %v", err)
	}

	var (
		gotHandle HandleID
		gotText   string
	)
	if err := ctx.DefineMethod(class, "setText", 1, func(handle HandleID, args *Args) error {
		text, ok := args.String(0)
		if !ok {
			return errors.New("setText expects a string")
		}
		gotHandle = handle
		gotText = text
		return nil
	}); err != nil {
		t.Fatalf("DefineMethod: %v", err)
	}

	if err := ctx.DefineFunction("makeWidget", 1, func(args *Args) (*Value, error) {
		return ctx.NewHandle(class, HandleID(42))
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	if _, err := ctx.EvalScript(`const w = makeWidget(); w.setText("hello");`, "handle.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	if gotHandle != 42 {
		t.Errorf("handle = %d, want 42", gotHandle)
	}
	if gotText != "hello" {
		t.Errorf("text = %q, want %q", gotText, "hello")
	}
}

// 构造函数收一个 options 对象：这是 TS 侧声明控件的形态。
func TestOptionsObjectIsReadableByKey(t *testing.T) {
	_, ctx := newTestContext(t)

	type captured struct {
		id       string
		x        float64
		fontSize float64
		hasFont  bool
		enabled  bool
		options  []string
	}
	var got captured

	if err := ctx.DefineFunction("declare", 1, func(args *Args) (*Value, error) {
		options, ok := args.Object(0)
		if !ok {
			return nil, errors.New("declare expects an options object")
		}
		defer options.Release()

		got.id, _ = options.String("id")
		got.x, _ = options.Number("x")
		got.fontSize, got.hasFont = options.Number("fontSize")
		got.enabled, _ = options.Bool("enabled")
		got.options, _ = options.StringSlice("items")
		return nil, nil
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	script := `declare({ id: "title", x: 20.5, enabled: true, items: ["a", "b"] });`
	if _, err := ctx.EvalScript(script, "options.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	if got.id != "title" {
		t.Errorf("id = %q, want %q", got.id, "title")
	}
	if got.x != 20.5 {
		t.Errorf("x = %v, want 20.5", got.x)
	}
	if got.hasFont {
		t.Error("fontSize reported as present although the declaration omits it")
	}
	if !got.enabled {
		t.Error("enabled = false, want true")
	}
	if strings.Join(got.options, ",") != "a,b" {
		t.Errorf("items = %v, want [a b]", got.options)
	}
}

// 事件回调：TS 侧把函数写在 options 里，Go 侧在事件发生时触发它。
func TestCallbackFromGoReachesJS(t *testing.T) {
	_, ctx := newTestContext(t)

	var stored *Value
	t.Cleanup(func() { stored.Release() })

	if err := ctx.DefineFunction("declare", 1, func(args *Args) (*Value, error) {
		options, ok := args.Object(0)
		if !ok {
			return nil, errors.New("declare expects an options object")
		}
		defer options.Release()

		callback, ok := options.Function("onChange")
		if !ok {
			return nil, errors.New("declare expects onChange")
		}
		stored = callback
		return nil, nil
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	script := `
		globalThis.seen = [];
		declare({ onChange: (value) => { globalThis.seen.push(value); } });
		"ok"`
	if _, err := ctx.EvalScript(script, "callback.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	if err := stored.CallNumber(12.5); err != nil {
		t.Fatalf("CallNumber: %v", err)
	}
	if err := stored.CallNumber(13); err != nil {
		t.Fatalf("CallNumber: %v", err)
	}

	got, err := ctx.EvalScript(`globalThis.seen.join(",")`, "read.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if got != "12.5,13" {
		t.Fatalf("seen = %q, want %q", got, "12.5,13")
	}
}

// 回调里 JS 抛异常必须回到 Go，不能被静默吞掉。
func TestCallbackExceptionSurfacesToGo(t *testing.T) {
	_, ctx := newTestContext(t)

	var stored *Value
	t.Cleanup(func() { stored.Release() })

	if err := ctx.DefineFunction("declare", 1, func(args *Args) (*Value, error) {
		options, _ := args.Object(0)
		defer options.Release()
		stored, _ = options.Function("onChange")
		return nil, nil
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	if _, err := ctx.EvalScript(`declare({ onChange: () => { throw new Error("callback blew up"); } });`, "throw.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	err := stored.CallVoid()
	if err == nil {
		t.Fatal("CallVoid returned nil, want the JS exception")
	}
	if !strings.Contains(err.Error(), "callback blew up") {
		t.Fatalf("error = %q, want it to mention the JS exception", err.Error())
	}
}

// Go 侧方法返回 error 必须变成 JS 异常，让脚本能 catch 到，而不是当作成功。
func TestMethodErrorBecomesJSException(t *testing.T) {
	_, ctx := newTestContext(t)

	class, err := ctx.DefineClass("FailingWidget")
	if err != nil {
		t.Fatalf("DefineClass: %v", err)
	}

	if err := ctx.DefineMethod(class, "boom", 0, func(HandleID, *Args) error {
		return errors.New("native side refused")
	}); err != nil {
		t.Fatalf("DefineMethod: %v", err)
	}

	if err := ctx.DefineFunction("makeWidget", 0, func(*Args) (*Value, error) {
		return ctx.NewHandle(class, HandleID(1))
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	got, err := ctx.EvalScript(`
		let message = "no exception";
		try { makeWidget().boom(); } catch (e) { message = e.message; }
		message`, "error.js")
	if err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	if !strings.Contains(got, "native side refused") {
		t.Fatalf("message = %q, want it to contain the Go error", got)
	}
}

// 子控件数组：容器声明里 children 传的是句柄对象。
func TestChildrenArrayYieldsHandles(t *testing.T) {
	_, ctx := newTestContext(t)

	class, err := ctx.DefineClass("ChildWidget")
	if err != nil {
		t.Fatalf("DefineClass: %v", err)
	}

	nextHandle := HandleID(0)
	if err := ctx.DefineFunction("child", 0, func(*Args) (*Value, error) {
		nextHandle++
		return ctx.NewHandle(class, nextHandle)
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	var collected []HandleID
	if err := ctx.DefineFunction("container", 1, func(args *Args) (*Value, error) {
		children, ok := args.Array(0)
		if !ok {
			return nil, errors.New("container expects an array")
		}
		defer children.Release()

		for i := 0; i < children.Length(); i++ {
			collected = append(collected, children.HandleAt(i, class))
		}
		return nil, nil
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	if _, err := ctx.EvalScript(`container([child(), child(), child()]);`, "children.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	if len(collected) != 3 {
		t.Fatalf("collected %d handles, want 3", len(collected))
	}
	for i, handle := range collected {
		if handle != HandleID(i+1) {
			t.Errorf("handle[%d] = %d, want %d", i, handle, i+1)
		}
	}
}

// 非句柄对象混进 children 时必须能识别出来，不能当成合法句柄用。
func TestNonHandleInChildrenIsRejected(t *testing.T) {
	_, ctx := newTestContext(t)

	class, err := ctx.DefineClass("StrictWidget")
	if err != nil {
		t.Fatalf("DefineClass: %v", err)
	}

	var got HandleID
	if err := ctx.DefineFunction("container", 1, func(args *Args) (*Value, error) {
		children, _ := args.Array(0)
		defer children.Release()
		got = children.HandleAt(0, class)
		return nil, nil
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	if _, err := ctx.EvalScript(`container([{ pretending: "to be a widget" }]);`, "bogus.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}

	if got != -1 {
		t.Fatalf("handle = %d, want -1 for a non-handle object", got)
	}
}

// 反复建句柄、传 options、注册回调后，JS 堆不应该持续增长。
// 绑定层最容易在引用计数上出错，这条测试盯的就是那个。
func TestRepeatedDeclarationsDoNotLeak(t *testing.T) {
	rt, ctx := newTestContext(t)

	class, err := ctx.DefineClass("LeakWidget")
	if err != nil {
		t.Fatalf("DefineClass: %v", err)
	}

	if err := ctx.DefineFunction("declare", 2, func(args *Args) (*Value, error) {
		options, ok := args.Object(0)
		if !ok {
			return nil, errors.New("declare expects options")
		}
		defer options.Release()

		if callback, ok := options.Function("onChange"); ok {
			callback.Release()
		}
		if children, ok := args.Array(1); ok {
			children.Release()
		}
		return ctx.NewHandle(class, HandleID(1))
	}); err != nil {
		t.Fatalf("DefineFunction: %v", err)
	}

	script := `
		for (let i = 0; i < 2000; i++) {
			declare({ id: "x" + i, text: "hello", onChange: () => {} }, []);
		}
		"done"`

	if _, err := ctx.EvalScript(script, "warmup.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	rt.RunGC()
	before := rt.MemoryUsedBytes()

	if _, err := ctx.EvalScript(script, "measure.js"); err != nil {
		t.Fatalf("EvalScript: %v", err)
	}
	rt.RunGC()
	after := rt.MemoryUsedBytes()

	growth := after - before
	if growth > 64*1024 {
		t.Fatalf("JS heap grew %d bytes across 2000 declarations, want it to stay flat", growth)
	}
	t.Logf("heap after warmup %d bytes, after another 2000 declarations %d bytes (growth %d)", before, after, growth)
}
