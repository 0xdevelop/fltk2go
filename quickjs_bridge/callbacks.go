package quickjs_bridge

/*
#include <stdint.h>
#include <stdlib.h>
#include "qjs_object.h"
*/
import "C"

import (
	"fmt"
	"os"
	"unsafe"
)

// JS 调用宿主函数时，C 侧只回传注册 id 与基本类型参数，
// 由本文件查表后调用对应的 Go 闭包。与 fltk_bridge 的回调表同一形态。
//
// 表没有加锁：运行时本身限定单线程使用，跨线程调用在 assertThread 就会 panic。
type hostHandler struct {
	context      *JSContext
	numberHandle func(args []float64) float64
	stringHandle func(text string)
	methodHandle MethodFunc
	callHandle   CallFunc
}

var (
	hostHandlers   = make(map[int32]*hostHandler)
	hostHandlerSeq int32
)

func registerNumberHandler(c *JSContext, fn func(args []float64) float64) int32 {
	hostHandlerSeq++
	hostHandlers[hostHandlerSeq] = &hostHandler{context: c, numberHandle: fn}
	return hostHandlerSeq
}

func registerStringHandler(c *JSContext, fn func(text string)) int32 {
	hostHandlerSeq++
	hostHandlers[hostHandlerSeq] = &hostHandler{context: c, stringHandle: fn}
	return hostHandlerSeq
}

func registerMethodHandler(c *JSContext, fn MethodFunc) int32 {
	hostHandlerSeq++
	hostHandlers[hostHandlerSeq] = &hostHandler{context: c, methodHandle: fn}
	return hostHandlerSeq
}

func registerCallHandler(c *JSContext, fn CallFunc) int32 {
	hostHandlerSeq++
	hostHandlers[hostHandlerSeq] = &hostHandler{context: c, callHandle: fn}
	return hostHandlerSeq
}

func unregisterHandler(id int32) {
	delete(hostHandlers, id)
}

func unregisterHandlersForContext(c *JSContext) {
	for id, h := range hostHandlers {
		if h.context == c {
			delete(hostHandlers, id)
		}
	}
}

// reportHostPanic 把宿主回调里的 panic 落地成日志。
// panic 不能穿过 QuickJS 的 C 栈帧：那会跳过 C 的清理逻辑，让引擎状态不可信。
func reportHostPanic(id int32, recovered any) {
	fmt.Fprintf(os.Stderr, "quickjs_bridge: host handler %d panicked: %v\n", id, recovered)
}

//export _go_quickjsNumberHandler
func _go_quickjsNumberHandler(id C.int32_t, argc C.int, argv *C.double) C.double {
	handler := hostHandlers[int32(id)]
	if handler == nil || handler.numberHandle == nil {
		return C.double(0)
	}

	var args []float64
	if argc > 0 && argv != nil {
		args = unsafe.Slice((*float64)(unsafe.Pointer(argv)), int(argc))
	}

	result := 0.0
	func() {
		defer func() {
			if r := recover(); r != nil {
				reportHostPanic(int32(id), r)
			}
		}()
		result = handler.numberHandle(args)
	}()

	return C.double(result)
}

// _go_quickjsMethodHandler 是句柄类方法的入口。
// 返回非 NULL 的 C 字符串表示失败，C 侧会把它抛成 JS 异常；所有权交给 C 侧释放。
//
//export _go_quickjsMethodHandler
func _go_quickjsMethodHandler(id C.int32_t, handle C.int32_t, argc C.int, argv *C.JSValueConst) *C.char {
	handler := hostHandlers[int32(id)]
	if handler == nil || handler.methodHandle == nil {
		return hostErrorString(fmt.Sprintf("method handler %d is not registered", int32(id)))
	}

	args := &Args{context: handler.context, argv: argv, count: int(argc)}

	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("host method panicked: %v", r)
			}
		}()
		err = handler.methodHandle(HandleID(handle), args)
	}()

	if err != nil {
		return hostErrorString(err.Error())
	}
	return nil
}

// _go_quickjsCallHandler 是全局函数的入口。
// 成功时返回交给 JS 的值（可为 NULL 表示 undefined）；失败时写 errOut 并返回 NULL。
//
//export _go_quickjsCallHandler
func _go_quickjsCallHandler(id C.int32_t, argc C.int, argv *C.JSValueConst, errOut **C.char) *C.qjs_owned_value {
	handler := hostHandlers[int32(id)]
	if handler == nil || handler.callHandle == nil {
		*errOut = hostErrorString(fmt.Sprintf("function handler %d is not registered", int32(id)))
		return nil
	}

	args := &Args{context: handler.context, argv: argv, count: int(argc)}

	var (
		result *Value
		err    error
	)
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("host function panicked: %v", r)
			}
		}()
		result, err = handler.callHandle(args)
	}()

	if err != nil {
		if result != nil {
			result.Release()
		}
		*errOut = hostErrorString(err.Error())
		return nil
	}

	if result == nil {
		return nil
	}

	// 所有权移交 C 侧：这里不能再 Release。
	ptr := result.ptr
	result.ptr = nil
	return ptr
}

// hostErrorString 把 Go 侧错误复制成 C 字符串，由 C 侧释放。
func hostErrorString(message string) *C.char {
	return C.CString(message)
}

//export _go_quickjsStringHandler
func _go_quickjsStringHandler(id C.int32_t, text *C.char) {
	handler := hostHandlers[int32(id)]
	if handler == nil || handler.stringHandle == nil {
		return
	}

	value := C.GoString(text)

	defer func() {
		if r := recover(); r != nil {
			reportHostPanic(int32(id), r)
		}
	}()
	handler.stringHandle(value)
}
