package quickjs_bridge

/*
#include <stdint.h>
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
