#ifndef FLTK2GO_QJS_OBJECT_H
#define FLTK2GO_QJS_OBJECT_H

#include <stddef.h>
#include <stdint.h>

#include "quickjs.h"

#ifdef __cplusplus
extern "C" {
#endif

/* 对象模型：让 JS 侧拿到带方法的句柄对象，Go 侧只见句柄号与基本类型。
   所有 JSValue 的构造、读取、引用计数都留在 C 侧。 */

/* 拥有所有权的 JSValue，Go 侧当不透明指针持有，用完必须 qjs_value_release。 */
typedef struct qjs_owned_value qjs_owned_value;

/* ---- 句柄类：一类控件一个类，方法在原型上 ---- */

/* 注册一个句柄类，返回 class id；失败返回 0。 */
uint32_t qjs_class_define(JSContext *ctx, const char *name);

/* 给句柄类加一个方法。JS 调用时回到 Go 的 _go_quickjsMethodHandler。 */
int qjs_class_define_method(JSContext *ctx, uint32_t class_id, const char *name,
                            int32_t method_id, int arg_count);

/* 造一个句柄实例，句柄号写进对象的不透明槽。返回的值由调用方持有。 */
qjs_owned_value *qjs_handle_new(JSContext *ctx, uint32_t class_id, int32_t handle_id);

/* ---- 全局函数：JS 调用时把实参交给 Go ---- */

/* 注册全局函数，JS 调用时回到 Go 的 _go_quickjsCallHandler。 */
int qjs_function_define(JSContext *ctx, const char *name, int32_t function_id, int arg_count);

/* ---- 实参读取：按位置取值，类型不符返回 0 ---- */

int qjs_arg_number(JSContext *ctx, JSValueConst *argv, int index, double *out);
int qjs_arg_bool(JSContext *ctx, JSValueConst *argv, int index, int *out);
/* 返回的字符串用 qjs_free_result 释放；非字符串返回 NULL。 */
char *qjs_arg_string(JSContext *ctx, JSValueConst *argv, int index);
/* 取对象或函数实参，返回拥有所有权的值；类型不符返回 NULL。 */
qjs_owned_value *qjs_arg_object(JSContext *ctx, JSValueConst *argv, int index);
qjs_owned_value *qjs_arg_function(JSContext *ctx, JSValueConst *argv, int index);
qjs_owned_value *qjs_arg_array(JSContext *ctx, JSValueConst *argv, int index);

/* ---- 对象属性读取：键不存在或类型不符返回 0 / NULL ---- */

int qjs_object_number(JSContext *ctx, qjs_owned_value *object, const char *key, double *out);
int qjs_object_bool(JSContext *ctx, qjs_owned_value *object, const char *key, int *out);
char *qjs_object_string(JSContext *ctx, qjs_owned_value *object, const char *key);
qjs_owned_value *qjs_object_function(JSContext *ctx, qjs_owned_value *object, const char *key);
/* 键存在时返回 1，无论值是什么类型。 */
int qjs_object_has(JSContext *ctx, qjs_owned_value *object, const char *key);
/* 字符串数组：长度未知或不是数组时返回 -1。 */
int qjs_object_string_array_length(JSContext *ctx, qjs_owned_value *object, const char *key);
char *qjs_object_string_array_item(JSContext *ctx, qjs_owned_value *object, const char *key, int index);

/* ---- 数组读取 ---- */

int qjs_array_length(JSContext *ctx, qjs_owned_value *array);
/* 取数组里的句柄对象，返回其句柄号；不是句柄对象返回 -1。 */
int32_t qjs_array_handle_id(JSContext *ctx, qjs_owned_value *array, int index, uint32_t class_id_hint);

/* ---- 回调：Go 侧触发 JS 函数 ---- */
/* 返回 NULL 表示成功；否则返回异常文本，用 qjs_free_result 释放。 */

char *qjs_call_void(JSContext *ctx, qjs_owned_value *function);
char *qjs_call_bool(JSContext *ctx, qjs_owned_value *function, int value);
char *qjs_call_number(JSContext *ctx, qjs_owned_value *function, double value);
char *qjs_call_index_string(JSContext *ctx, qjs_owned_value *function, int32_t index, const char *text);

/* ---- 所有权 ---- */

void qjs_value_release(JSContext *ctx, qjs_owned_value *value);
/* 把拥有所有权的值交还给 JS 作为返回值，所有权随之转移。 */
JSValue qjs_value_take(JSContext *ctx, qjs_owned_value *value);

#ifdef __cplusplus
}
#endif

#endif /* FLTK2GO_QJS_OBJECT_H */
