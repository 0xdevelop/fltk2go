#ifndef FLTK2GO_QJS_SHIM_H
#define FLTK2GO_QJS_SHIM_H

#include <stddef.h>
#include <stdint.h>

#include "quickjs.h"

#ifdef __cplusplus
extern "C" {
#endif

/* 本垫片把 JSValue 的构造、读取和释放全部关在 C 侧，
   Go 侧只接触基本类型和不透明指针。 */

/* 求值源码。成功返回结果的字符串表示，调用方用 qjs_free_result 释放。
   失败返回 NULL，并把异常文本写入 *err_out（同样用 qjs_free_result 释放）。 */
char *qjs_eval_script(JSContext *ctx, const char *code, const char *filename, char **err_out);

/* 把源码编译成字节码，不执行。成功返回缓冲区并写入 *len_out，调用方用 qjs_free_bytecode 释放。 */
uint8_t *qjs_compile_to_bytecode(JSContext *ctx, const char *code, const char *filename,
                                 size_t *len_out, char **err_out);

/* 执行字节码，返回语义与 qjs_eval_script 相同。 */
char *qjs_eval_bytecode(JSContext *ctx, const uint8_t *buf, size_t len, char **err_out);

void qjs_free_result(char *s);
void qjs_free_bytecode(JSContext *ctx, uint8_t *buf);

/* 取走当前挂起的异常并转成文本，无挂起异常时返回 NULL。用 qjs_free_result 释放。 */
char *qjs_take_exception_text(JSContext *ctx);

/* 当前 OS 线程标识，用于断言运行时没有被跨线程使用。 */
uint64_t qjs_current_thread_id(void);

/* 注册全局函数，调用时回到 Go。
   number 版本：JS 侧参数与返回值都是 number。
   string 版本：JS 侧接收一个 string 参数，无返回值。
   返回 0 表示成功。 */
int qjs_register_number_function(JSContext *ctx, const char *name, int32_t handler_id, int arg_count);
int qjs_register_string_function(JSContext *ctx, const char *name, int32_t handler_id);

#ifdef __cplusplus
}
#endif

#endif /* FLTK2GO_QJS_SHIM_H */
