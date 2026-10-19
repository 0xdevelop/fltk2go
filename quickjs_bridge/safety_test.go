//go:build cgo && ((darwin && (amd64 || arm64)) || fltk2go_quickjs)

package quickjs_bridge

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

// 独立运行时分别绑定自己的线程，同时注册、调用和关闭宿主函数。
func TestIndependentRuntimesRegisterAndCallConcurrently(t *testing.T) {
	const workers = 4
	start := make(chan struct{})
	results := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			<-start
			results <- exerciseHostFunctions()
		}()
	}
	close(start)
	for worker := 0; worker < workers; worker++ {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
}

func exerciseHostFunctions() error {
	rt, err := NewJSRuntime()
	if err != nil {
		return err
	}
	defer rt.Close()
	ctx, err := rt.NewContext()
	if err != nil {
		return err
	}
	defer ctx.Close()
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("host%d", i)
		if err := ctx.RegisterNumberFunction(name, 1, func(args []float64) float64 {
			return args[0] + 1
		}); err != nil {
			return err
		}
		got, err := ctx.EvalScript(name+"(41)", "concurrent.js")
		if err != nil {
			return err
		}
		if got != "42" {
			return fmt.Errorf("%s(41) = %s, want 42", name, got)
		}
	}
	return nil
}

// 宿主函数可以在回调过程中再次注册函数，查表锁不能跨过回调。
func TestHostCallbackCanRegisterAnotherFunction(t *testing.T) {
	_, ctx := newTestContext(t)
	if err := ctx.DefineFunction("registerMore", 0, func(*Args) (*Value, error) {
		return nil, ctx.RegisterNumberFunction("added", 0, func([]float64) float64 { return 7 })
	}); err != nil {
		t.Fatal(err)
	}
	got, err := ctx.EvalScript("registerMore(); added()", "register.js")
	if err != nil || got != "7" {
		t.Fatalf("nested registration = (%q, %v), want (7, nil)", got, err)
	}
}

type safetyOperation struct {
	name string
	call func()
}

func recoveredPanic(call func()) (message string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message = fmt.Sprint(recovered)
		}
	}()
	call()
	return ""
}

func valueOperations(value *Value) []safetyOperation {
	return []safetyOperation{
		{"Has", func() { value.Has("x") }},
		{"Number", func() { value.Number("x") }},
		{"Bool", func() { value.Bool("x") }},
		{"String", func() { value.String("x") }},
		{"StringSlice", func() { value.StringSlice("x") }},
		{"Function", func() { value.Function("x") }},
		{"Length", func() { value.Length() }},
		{"HandleAt", func() { value.HandleAt(0, 0) }},
		{"CallVoid", func() { _ = value.CallVoid() }},
		{"CallBool", func() { _ = value.CallBool(true) }},
		{"CallNumber", func() { _ = value.CallNumber(1) }},
		{"CallIndexString", func() { _ = value.CallIndexString(0, "x") }},
	}
}

func argsOperations(args *Args) []safetyOperation {
	return []safetyOperation{
		{"Count", func() { args.Count() }},
		{"Number", func() { args.Number(0) }},
		{"Bool", func() { args.Bool(0) }},
		{"String", func() { args.String(0) }},
		{"Object", func() { args.Object(0) }},
		{"Array", func() { args.Array(0) }},
	}
}

func checkOperationsPanic(t *testing.T, operations []safetyOperation, expected string) {
	t.Helper()
	for _, operation := range operations {
		if message := recoveredPanic(operation.call); !strings.Contains(message, expected) {
			t.Errorf("%s panic = %q, want %q", operation.name, message, expected)
		}
	}
}

func checkOperationsOnAnotherThread(t *testing.T, operations []safetyOperation) {
	t.Helper()
	results := make(chan []string)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		messages := make([]string, len(operations))
		for i, operation := range operations {
			messages[i] = recoveredPanic(operation.call)
		}
		results <- messages
	}()
	for i, message := range <-results {
		if !strings.Contains(message, "another OS thread") {
			t.Errorf("%s panic = %q, want a thread violation", operations[i].name, message)
		}
	}
}

// callback 被保留后，只能由创建它的线程触发；失败不能进入原生引擎。
func TestValueOperationsRejectAnotherThread(t *testing.T) {
	_, ctx := newTestContext(t)
	var stored *Value
	t.Cleanup(func() { stored.Release() })
	if err := ctx.DefineFunction("capture", 1, func(args *Args) (*Value, error) {
		object, _ := args.Object(0)
		defer object.Release()
		stored, _ = object.Function("callback")
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.EvalScript(`globalThis.called = false; capture({callback: () => { called = true; }});`, "capture.js"); err != nil {
		t.Fatal(err)
	}
	operations := append(valueOperations(stored), safetyOperation{"Release", stored.Release})
	checkOperationsOnAnotherThread(t, operations)
	got, err := ctx.EvalScript("called", "read.js")
	if err != nil || got != "false" {
		t.Fatalf("callback ran on another thread: called=%q, error=%v", got, err)
	}
}

func TestReleasedValueOperationsAreRejected(t *testing.T) {
	_, ctx := newTestContext(t)
	class, err := ctx.DefineClass("ReleasedWidget")
	if err != nil {
		t.Fatal(err)
	}
	value, err := ctx.NewHandle(class, 1)
	if err != nil {
		t.Fatal(err)
	}
	value.Release()
	value.Release()
	checkOperationsPanic(t, valueOperations(value), "released value")
}

// 实参在回调内拒绝跨线程读取，回调返回后拒绝使用已失效的 C 参数区。
func TestArgumentsRejectAnotherThreadAndExpireAfterCallback(t *testing.T) {
	_, ctx := newTestContext(t)
	var functionArgs, methodArgs *Args
	if err := ctx.DefineFunction("capture", 1, func(args *Args) (*Value, error) {
		functionArgs = args
		checkOperationsOnAnotherThread(t, argsOperations(args))
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	class, err := ctx.DefineClass("ArgumentWidget")
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.DefineMethod(class, "capture", 1, func(_ HandleID, args *Args) error {
		methodArgs = args
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := ctx.DefineFunction("widget", 0, func(*Args) (*Value, error) {
		return ctx.NewHandle(class, 1)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.EvalScript("capture(1); widget().capture(2);", "arguments.js"); err != nil {
		t.Fatal(err)
	}
	checkOperationsPanic(t, argsOperations(functionArgs), "expired arguments")
	checkOperationsPanic(t, argsOperations(methodArgs), "expired arguments")
}

func TestClosedContextOperationsAreRejected(t *testing.T) {
	_, ctx := newTestContext(t)
	ctx.Close()
	operations := []safetyOperation{
		{"EvalScript", func() { _, _ = ctx.EvalScript("1", "closed.js") }},
		{"CompileToBytecode", func() { _, _ = ctx.CompileToBytecode("1", "closed.js") }},
		{"EvalBytecode", func() { _, _ = ctx.EvalBytecode(nil) }},
		{"RegisterNumberFunction", func() { _ = ctx.RegisterNumberFunction("f", 0, func([]float64) float64 { return 0 }) }},
		{"RegisterStringFunction", func() { _ = ctx.RegisterStringFunction("f", func(string) {}) }},
		{"DefineClass", func() { _, _ = ctx.DefineClass("Closed") }},
		{"DefineMethod", func() { _ = ctx.DefineMethod(0, "f", 0, func(HandleID, *Args) error { return nil }) }},
		{"NewHandle", func() { _, _ = ctx.NewHandle(0, 1) }},
		{"DefineFunction", func() { _ = ctx.DefineFunction("f", 0, func(*Args) (*Value, error) { return nil, nil }) }},
	}
	checkOperationsPanic(t, operations, "closed context")
}

func TestNewHandleRejectsNonpositiveIDs(t *testing.T) {
	_, ctx := newTestContext(t)
	class, err := ctx.DefineClass("PositiveWidget")
	if err != nil {
		t.Fatal(err)
	}
	for _, handle := range []HandleID{0, -1, -2147483648} {
		value, err := ctx.NewHandle(class, handle)
		if value != nil {
			value.Release()
			t.Errorf("NewHandle(%d) returned a value", handle)
		}
		if err == nil || !strings.Contains(err.Error(), "greater than zero") {
			t.Errorf("NewHandle(%d) error = %v, want an invalid ID error", handle, err)
		}
	}
}

// 其他运行时的值不能转移进当前引擎，失败时其所有权仍留给原调用方。
func TestCallFunctionRejectsForeignValues(t *testing.T) {
	_, ctx := newTestContext(t)
	otherRuntime, err := NewJSRuntime()
	if err != nil {
		t.Fatal(err)
	}
	defer otherRuntime.Close()
	otherContext, err := otherRuntime.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	defer otherContext.Close()
	class, err := otherContext.DefineClass("ForeignWidget")
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := otherContext.NewHandle(class, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer foreign.Release()
	for _, withError := range []bool{false, true} {
		if err := ctx.DefineFunction("foreign", 0, func(*Args) (*Value, error) {
			if withError {
				return foreign, errors.New("callback failed")
			}
			return foreign, nil
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := ctx.EvalScript("foreign()", "foreign.js"); err == nil || !strings.Contains(err.Error(), "another context") {
			t.Fatalf("foreign return error = %v, want a context error", err)
		}
		foreign.Has("still owned")
	}
}

// 非法返回值应成为 JS 异常，不能让检查或错误清理的 panic 穿过 C 栈。
func TestCallFunctionRejectsReleasedValues(t *testing.T) {
	_, ctx := newTestContext(t)
	class, err := ctx.DefineClass("ReturnedWidget")
	if err != nil {
		t.Fatal(err)
	}
	released, err := ctx.NewHandle(class, 1)
	if err != nil {
		t.Fatal(err)
	}
	released.Release()
	for _, withError := range []bool{false, true} {
		if err := ctx.DefineFunction("released", 0, func(*Args) (*Value, error) {
			if withError {
				return released, errors.New("callback failed")
			}
			return released, nil
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := ctx.EvalScript("released()", "released.js"); err == nil || !strings.Contains(err.Error(), "released value") {
			t.Fatalf("released return error = %v, want a value error", err)
		}
	}
	got, err := ctx.EvalScript("1 + 1", "alive.js")
	if err != nil || got != "2" {
		t.Fatalf("engine after rejected values = (%q, %v), want (2, nil)", got, err)
	}
}

func TestCallFunctionReleasesOwnedValueOnError(t *testing.T) {
	_, ctx := newTestContext(t)
	class, err := ctx.DefineClass("ErrorWidget")
	if err != nil {
		t.Fatal(err)
	}
	value, err := ctx.NewHandle(class, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer value.Release()
	if err := ctx.DefineFunction("fail", 0, func(*Args) (*Value, error) {
		return value, errors.New("callback failed")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.EvalScript("fail()", "failure.js"); err == nil || !strings.Contains(err.Error(), "callback failed") {
		t.Fatalf("function error = %v, want the callback error", err)
	}
	checkOperationsPanic(t, valueOperations(value), "released value")
}
