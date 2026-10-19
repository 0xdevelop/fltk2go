//go:build cgo && ((darwin && (amd64 || arm64)) || fltk2go_quickjs)

// Package quickjs_bridge 以 cgo 封装 QuickJS-ng 的 C API。
//
// 边界：本包只做 cgo 与 C 类型转换，不含任何 uikit 语义，也不认识 JS 之外的业务概念。
// 一个 JSRuntime 及其派生对象只能在创建它的那个 OS 线程上使用，与 FLTK 事件循环同线程。
package quickjs_bridge

/*
#include <stdlib.h>
#include "qjs_shim.h"
*/
import "C"

import (
	"errors"
	"unsafe"
)

// JSError 是 JS 侧抛出的异常，Message 含异常文本与可得的调用栈。
type JSError struct {
	Message string
}

func (e *JSError) Error() string {
	return e.Message
}

// JSRuntime 对应 QuickJS 的 JSRuntime，持有堆与 GC。
type JSRuntime struct {
	ptr      *C.JSRuntime
	threadID uint64
}

// JSContext 对应 QuickJS 的 JSContext，持有全局对象与内建对象。
type JSContext struct {
	runtime *JSRuntime
	ptr     *C.JSContext
}

// NewJSRuntime 创建运行时。调用方必须已经 runtime.LockOSThread。
func NewJSRuntime() (*JSRuntime, error) {
	ptr := C.JS_NewRuntime()
	if ptr == nil {
		return nil, errors.New("quickjs_bridge: JS_NewRuntime failed")
	}
	return &JSRuntime{ptr: ptr, threadID: currentThreadID()}, nil
}

// Close 释放运行时。必须在所有 JSContext 关闭之后调用。
func (rt *JSRuntime) Close() {
	if rt == nil || rt.ptr == nil {
		return
	}
	rt.assertThread()
	C.JS_FreeRuntime(rt.ptr)
	rt.ptr = nil
}

// SetGCThreshold 设置触发循环回收的堆增长阈值，单位字节。
// 传负数表示关闭自动回收，由调用方自己在空闲帧调用 RunGC。
func (rt *JSRuntime) SetGCThreshold(bytes int) {
	rt.assertThread()
	C.JS_SetGCThreshold(rt.ptr, C.size_t(bytes))
}

// RunGC 立即执行一次完整的循环回收，是同步阻塞的。
func (rt *JSRuntime) RunGC() {
	rt.assertThread()
	C.JS_RunGC(rt.ptr)
}

// MemoryUsedBytes 返回 JS 堆当前占用的字节数。
// 用来判断绑定层有没有漏引用：反复建对象再回收后，这个值应当回到原位。
func (rt *JSRuntime) MemoryUsedBytes() int64 {
	rt.assertThread()

	var usage C.JSMemoryUsage
	C.JS_ComputeMemoryUsage(rt.ptr, &usage)
	return int64(usage.memory_used_size)
}

// ExecutePendingJobs 清空微任务队列，返回执行的任务数。
// Promise 的后续回调靠它推进，宿主必须在每次回到事件循环前调用。
func (rt *JSRuntime) ExecutePendingJobs() (int, error) {
	rt.assertThread()

	executed := 0
	for {
		var pctx *C.JSContext
		rc := C.JS_ExecutePendingJob(rt.ptr, &pctx)
		if rc < 0 {
			return executed, takeContextException(pctx)
		}
		if rc == 0 {
			return executed, nil
		}
		executed++
	}
}

// NewContext 创建上下文，带标准内建对象。
func (rt *JSRuntime) NewContext() (*JSContext, error) {
	rt.assertThread()

	ptr := C.JS_NewContext(rt.ptr)
	if ptr == nil {
		return nil, errors.New("quickjs_bridge: JS_NewContext failed")
	}
	return &JSContext{runtime: rt, ptr: ptr}, nil
}

// Close 释放上下文。必须先释放该上下文产生的所有 Value。
func (c *JSContext) Close() {
	if c == nil || c.ptr == nil {
		return
	}
	c.runtime.assertThread()
	unregisterHandlersForContext(c)
	C.JS_FreeContext(c.ptr)
	c.ptr = nil
}

// EvalScript 求值一段源码，返回结果的字符串表示。
func (c *JSContext) EvalScript(code, filename string) (string, error) {
	c.assertUsable()

	cCode := C.CString(code)
	defer C.free(unsafe.Pointer(cCode))
	cFilename := C.CString(filename)
	defer C.free(unsafe.Pointer(cFilename))

	var cErr *C.char
	cResult := C.qjs_eval_script(c.ptr, cCode, cFilename, &cErr)
	if cResult == nil {
		return "", takeShimError(cErr)
	}
	defer C.qjs_free_result(cResult)

	return C.GoString(cResult), nil
}

// CompileToBytecode 把源码编译成字节码，不执行。
// 字节码与编译它的 QuickJS 版本强绑定，只能由同版本的运行时加载。
func (c *JSContext) CompileToBytecode(code, filename string) ([]byte, error) {
	c.assertUsable()

	cCode := C.CString(code)
	defer C.free(unsafe.Pointer(cCode))
	cFilename := C.CString(filename)
	defer C.free(unsafe.Pointer(cFilename))

	var cErr *C.char
	var length C.size_t
	cBuf := C.qjs_compile_to_bytecode(c.ptr, cCode, cFilename, &length, &cErr)
	if cBuf == nil {
		return nil, takeShimError(cErr)
	}
	defer C.qjs_free_bytecode(c.ptr, cBuf)

	return C.GoBytes(unsafe.Pointer(cBuf), C.int(length)), nil
}

// EvalBytecode 执行 CompileToBytecode 产出的字节码。
func (c *JSContext) EvalBytecode(bytecode []byte) (string, error) {
	c.assertUsable()

	if len(bytecode) == 0 {
		return "", errors.New("quickjs_bridge: empty bytecode")
	}

	var cErr *C.char
	cResult := C.qjs_eval_bytecode(c.ptr,
		(*C.uint8_t)(unsafe.Pointer(&bytecode[0])),
		C.size_t(len(bytecode)), &cErr)
	if cResult == nil {
		return "", takeShimError(cErr)
	}
	defer C.qjs_free_result(cResult)

	return C.GoString(cResult), nil
}

// RegisterNumberFunction 注册全局函数，JS 侧参数与返回值都是 number。
func (c *JSContext) RegisterNumberFunction(name string, argCount int, fn func(args []float64) float64) error {
	c.assertUsable()

	if fn == nil {
		return errors.New("quickjs_bridge: nil handler for " + name)
	}

	id := registerNumberHandler(c, fn)

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	if C.qjs_register_number_function(c.ptr, cName, C.int32_t(id), C.int(argCount)) != 0 {
		unregisterHandler(id)
		return errors.New("quickjs_bridge: register number function failed: " + name)
	}
	return nil
}

// RegisterStringFunction 注册全局函数，JS 侧接收一个 string 参数，无返回值。
func (c *JSContext) RegisterStringFunction(name string, fn func(text string)) error {
	c.assertUsable()

	if fn == nil {
		return errors.New("quickjs_bridge: nil handler for " + name)
	}

	id := registerStringHandler(c, fn)

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	if C.qjs_register_string_function(c.ptr, cName, C.int32_t(id)) != 0 {
		unregisterHandler(id)
		return errors.New("quickjs_bridge: register string function failed: " + name)
	}
	return nil
}

func takeShimError(cErr *C.char) error {
	if cErr == nil {
		return errors.New("quickjs_bridge: unknown failure")
	}
	defer C.qjs_free_result(cErr)
	return &JSError{Message: C.GoString(cErr)}
}

// takeContextException 取出失败任务留在上下文里的异常文本。
func takeContextException(ctx *C.JSContext) error {
	if ctx == nil {
		return &JSError{Message: "quickjs_bridge: pending job failed without context"}
	}

	cErr := C.qjs_take_exception_text(ctx)
	if cErr == nil {
		return &JSError{Message: "quickjs_bridge: pending job failed without exception"}
	}
	defer C.qjs_free_result(cErr)

	return &JSError{Message: C.GoString(cErr)}
}

func (c *JSContext) assertUsable() {
	if c == nil {
		panic("quickjs_bridge: use of closed context")
	}
	c.runtime.assertThread()
	if c.ptr == nil {
		panic("quickjs_bridge: use of closed context")
	}
}

func (rt *JSRuntime) assertThread() {
	if rt == nil {
		panic("quickjs_bridge: use of closed runtime")
	}
	if id := currentThreadID(); id != rt.threadID {
		panic("quickjs_bridge: runtime used from another OS thread")
	}
	if rt.ptr == nil {
		panic("quickjs_bridge: use of closed runtime")
	}
}

// currentThreadID 取当前 OS 线程标识。QuickJS 的运行时不是线程安全的，
// 跨线程调用必须当场失败，而不是产生难以复现的内存损坏。
func currentThreadID() uint64 {
	return uint64(C.qjs_current_thread_id())
}
