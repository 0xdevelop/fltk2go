//go:build cgo && ((darwin && (amd64 || arm64)) || fltk2go_quickjs)

package quickjs_bridge

/*
#include <stdlib.h>
#include "qjs_shim.h"
#include "qjs_object.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// 本文件是 JS 对象模型的 Go 面：句柄类、全局函数、实参与属性读取、回调触发。
// 与本包其余部分一样，JSValue 只存在于 C 侧，这里只经手不透明指针与基本类型。

// ClassID 是一个句柄类。一类控件注册一个类，方法挂在它的原型上。
type ClassID uint32

// HandleID 是 Go 侧对象在句柄表里的编号，存在 JS 对象的不透明槽里。
// 存编号而不存指针：JS 侧持有的对象不会变成悬空指针。
// 有效编号必须大于 0；0 保留为空句柄，负数用于读取失败。
type HandleID int32

// Value 是一个由 Go 持有所有权的 JS 值，必须在所属 JSContext 关闭前 Release。
type Value struct {
	context *JSContext
	ptr     *C.qjs_owned_value
}

// Release 释放该值。重复调用是安全的。
func (v *Value) Release() {
	if v == nil || v.ptr == nil {
		return
	}
	v.assertUsable()
	C.qjs_value_release(v.context.ptr, v.ptr)
	v.ptr = nil
}

func (v *Value) assertUsable() {
	if v == nil {
		panic("quickjs_bridge: use of released value")
	}
	v.context.assertUsable()
	if v.ptr == nil {
		panic("quickjs_bridge: use of released value")
	}
}

// Args 是一次调用的实参，只在该次调用期间有效。
type Args struct {
	context *JSContext
	argv    *C.JSValueConst
	count   int
	active  bool
}

// Count 返回实参个数。
func (a *Args) Count() int {
	a.assertUsable()
	return a.count
}

func (a *Args) assertUsable() {
	if a == nil {
		panic("quickjs_bridge: use of expired arguments")
	}
	a.context.assertUsable()
	if !a.active {
		panic("quickjs_bridge: use of expired arguments")
	}
}

func (a *Args) inRange(index int) bool {
	a.assertUsable()
	return index >= 0 && index < a.count
}

// Number 取第 index 个实参，类型不是 number 时 ok 为 false。
func (a *Args) Number(index int) (value float64, ok bool) {
	if !a.inRange(index) {
		return 0, false
	}
	var out C.double
	if C.qjs_arg_number(a.context.ptr, a.argv, C.int(index), &out) == 0 {
		return 0, false
	}
	return float64(out), true
}

// Bool 取第 index 个实参，类型不是 boolean 时 ok 为 false。
func (a *Args) Bool(index int) (value bool, ok bool) {
	if !a.inRange(index) {
		return false, false
	}
	var out C.int
	if C.qjs_arg_bool(a.context.ptr, a.argv, C.int(index), &out) == 0 {
		return false, false
	}
	return out != 0, true
}

// String 取第 index 个实参，类型不是 string 时 ok 为 false。
func (a *Args) String(index int) (value string, ok bool) {
	if !a.inRange(index) {
		return "", false
	}
	cText := C.qjs_arg_string(a.context.ptr, a.argv, C.int(index))
	if cText == nil {
		return "", false
	}
	defer C.qjs_free_result(cText)
	return C.GoString(cText), true
}

// Object 取第 index 个实参作为对象，调用方负责 Release。
func (a *Args) Object(index int) (*Value, bool) {
	if !a.inRange(index) {
		return nil, false
	}
	ptr := C.qjs_arg_object(a.context.ptr, a.argv, C.int(index))
	if ptr == nil {
		return nil, false
	}
	return &Value{context: a.context, ptr: ptr}, true
}

// Array 取第 index 个实参作为数组，调用方负责 Release。
func (a *Args) Array(index int) (*Value, bool) {
	if !a.inRange(index) {
		return nil, false
	}
	ptr := C.qjs_arg_array(a.context.ptr, a.argv, C.int(index))
	if ptr == nil {
		return nil, false
	}
	return &Value{context: a.context, ptr: ptr}, true
}

// Has 返回对象上是否存在该键。
func (v *Value) Has(key string) bool {
	v.assertUsable()
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	return C.qjs_object_has(v.context.ptr, v.ptr, cKey) != 0
}

// Number 读对象上的 number 属性。
func (v *Value) Number(key string) (value float64, ok bool) {
	v.assertUsable()
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	var out C.double
	if C.qjs_object_number(v.context.ptr, v.ptr, cKey, &out) == 0 {
		return 0, false
	}
	return float64(out), true
}

// Bool 读对象上的 boolean 属性。
func (v *Value) Bool(key string) (value bool, ok bool) {
	v.assertUsable()
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	var out C.int
	if C.qjs_object_bool(v.context.ptr, v.ptr, cKey, &out) == 0 {
		return false, false
	}
	return out != 0, true
}

// String 读对象上的 string 属性。
func (v *Value) String(key string) (value string, ok bool) {
	v.assertUsable()
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	cText := C.qjs_object_string(v.context.ptr, v.ptr, cKey)
	if cText == nil {
		return "", false
	}
	defer C.qjs_free_result(cText)
	return C.GoString(cText), true
}

// StringSlice 读对象上的 string[] 属性。
func (v *Value) StringSlice(key string) (values []string, ok bool) {
	v.assertUsable()
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	length := int(C.qjs_object_string_array_length(v.context.ptr, v.ptr, cKey))
	if length < 0 {
		return nil, false
	}

	items := make([]string, 0, length)
	for i := 0; i < length; i++ {
		cItem := C.qjs_object_string_array_item(v.context.ptr, v.ptr, cKey, C.int(i))
		if cItem == nil {
			return nil, false
		}
		items = append(items, C.GoString(cItem))
		C.qjs_free_result(cItem)
	}

	return items, true
}

// Function 读对象上的函数属性，调用方负责 Release。
func (v *Value) Function(key string) (*Value, bool) {
	v.assertUsable()
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	ptr := C.qjs_object_function(v.context.ptr, v.ptr, cKey)
	if ptr == nil {
		return nil, false
	}
	return &Value{context: v.context, ptr: ptr}, true
}

// Length 返回数组长度，不是数组时返回 -1。
func (v *Value) Length() int {
	v.assertUsable()
	return int(C.qjs_array_length(v.context.ptr, v.ptr))
}

// HandleAt 取数组第 index 项所持有的句柄号，不是该类的句柄对象时返回 -1。
func (v *Value) HandleAt(index int, class ClassID) HandleID {
	v.assertUsable()
	return HandleID(C.qjs_array_handle_id(v.context.ptr, v.ptr, C.int(index), C.uint32_t(class)))
}

// CallVoid 触发无参回调。JS 侧抛异常时返回该异常。
func (v *Value) CallVoid() error {
	v.assertUsable()
	return takeCallError(C.qjs_call_void(v.context.ptr, v.ptr))
}

// CallBool 触发 (boolean) 回调。
func (v *Value) CallBool(value bool) error {
	v.assertUsable()
	flag := C.int(0)
	if value {
		flag = 1
	}
	return takeCallError(C.qjs_call_bool(v.context.ptr, v.ptr, flag))
}

// CallNumber 触发 (number) 回调。
func (v *Value) CallNumber(value float64) error {
	v.assertUsable()
	return takeCallError(C.qjs_call_number(v.context.ptr, v.ptr, C.double(value)))
}

// CallIndexString 触发 (number, string) 回调。
func (v *Value) CallIndexString(index int, text string) error {
	v.assertUsable()
	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))
	return takeCallError(C.qjs_call_index_string(v.context.ptr, v.ptr, C.int32_t(index), cText))
}

func takeCallError(cErr *C.char) error {
	if cErr == nil {
		return nil
	}
	defer C.qjs_free_result(cErr)
	return &JSError{Message: C.GoString(cErr)}
}

// DefineClass 注册一个句柄类。
func (c *JSContext) DefineClass(name string) (ClassID, error) {
	c.assertUsable()

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	id := C.qjs_class_define(c.ptr, cName)
	if id == 0 {
		return 0, errors.New("quickjs_bridge: define class failed: " + name)
	}
	return ClassID(id), nil
}

// MethodFunc 是句柄类上的一个方法。返回 error 会在 JS 侧抛出异常，不会被吞掉。
type MethodFunc func(handle HandleID, args *Args) error

// DefineMethod 给句柄类加方法。
func (c *JSContext) DefineMethod(class ClassID, name string, argCount int, fn MethodFunc) error {
	c.assertUsable()

	if fn == nil {
		return errors.New("quickjs_bridge: nil method handler for " + name)
	}

	id := registerMethodHandler(c, fn)

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	if C.qjs_class_define_method(c.ptr, C.uint32_t(class), cName, C.int32_t(id), C.int(argCount)) != 0 {
		unregisterHandler(id)
		return errors.New("quickjs_bridge: define method failed: " + name)
	}
	return nil
}

// NewHandle 造一个句柄对象交给 JS，调用方负责 Release 或作为返回值交还。
// handle 必须大于 0。
func (c *JSContext) NewHandle(class ClassID, handle HandleID) (*Value, error) {
	c.assertUsable()
	if handle <= 0 {
		return nil, errors.New("quickjs_bridge: handle must be greater than zero")
	}

	ptr := C.qjs_handle_new(c.ptr, C.uint32_t(class), C.int32_t(handle))
	if ptr == nil {
		return nil, fmt.Errorf("quickjs_bridge: create handle object failed (class %d)", class)
	}
	return &Value{context: c, ptr: ptr}, nil
}

// CallFunc 是全局函数。返回的 Value 作为 JS 侧返回值，所有权转移给引擎；
// 返回 error 会在 JS 侧抛出异常，并释放同上下文的返回值。
// 返回值必须尚未 Release，且属于注册函数的 JSContext。
// 其他上下文的返回值会被拒绝，所有权仍归调用方。
type CallFunc func(args *Args) (*Value, error)

// DefineFunction 注册全局函数。
func (c *JSContext) DefineFunction(name string, argCount int, fn CallFunc) error {
	c.assertUsable()

	if fn == nil {
		return errors.New("quickjs_bridge: nil function handler for " + name)
	}

	id := registerCallHandler(c, fn)

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	if C.qjs_function_define(c.ptr, cName, C.int32_t(id), C.int(argCount)) != 0 {
		unregisterHandler(id)
		return errors.New("quickjs_bridge: define function failed: " + name)
	}
	return nil
}
