#include "qjs_shim.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "_cgo_export.h"

#define QJS_HOST_MAX_ARGS 8

/* 把 JSValue 转成 malloc 出来的 C 字符串；转换失败返回 NULL。 */
static char *qjs_value_to_result(JSContext *ctx, JSValue value) {
    const char *text = JS_ToCString(ctx, value);
    if (!text) {
        return NULL;
    }

    char *copy = strdup(text);
    JS_FreeCString(ctx, text);
    return copy;
}

/* 取出当前异常，转成 "message\nstack" 形式的 C 字符串。 */
static char *qjs_take_exception(JSContext *ctx) {
    JSValue exception = JS_GetException(ctx);
    char *message = qjs_value_to_result(ctx, exception);

    if (JS_IsError(exception)) {
        JSValue stack = JS_GetPropertyStr(ctx, exception, "stack");
        if (!JS_IsUndefined(stack) && !JS_IsException(stack)) {
            char *stack_text = qjs_value_to_result(ctx, stack);
            if (message && stack_text) {
                size_t size = strlen(message) + strlen(stack_text) + 2;
                char *joined = malloc(size);
                if (joined) {
                    snprintf(joined, size, "%s\n%s", message, stack_text);
                    free(message);
                    message = joined;
                }
            }
            free(stack_text);
        }
        JS_FreeValue(ctx, stack);
    }

    JS_FreeValue(ctx, exception);

    if (!message) {
        message = strdup("unknown JavaScript exception");
    }
    return message;
}

char *qjs_eval_script(JSContext *ctx, const char *code, const char *filename, char **err_out) {
    *err_out = NULL;

    JSValue value = JS_Eval(ctx, code, strlen(code), filename, JS_EVAL_TYPE_GLOBAL);
    if (JS_IsException(value)) {
        JS_FreeValue(ctx, value);
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }

    char *result = qjs_value_to_result(ctx, value);
    JS_FreeValue(ctx, value);

    if (!result) {
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }
    return result;
}

uint8_t *qjs_compile_to_bytecode(JSContext *ctx, const char *code, const char *filename,
                                 size_t *len_out, char **err_out) {
    *err_out = NULL;
    *len_out = 0;

    JSValue compiled = JS_Eval(ctx, code, strlen(code), filename,
                               JS_EVAL_TYPE_GLOBAL | JS_EVAL_FLAG_COMPILE_ONLY);
    if (JS_IsException(compiled)) {
        JS_FreeValue(ctx, compiled);
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }

    uint8_t *buf = JS_WriteObject(ctx, len_out, compiled, JS_WRITE_OBJ_BYTECODE);
    JS_FreeValue(ctx, compiled);

    if (!buf) {
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }
    return buf;
}

char *qjs_eval_bytecode(JSContext *ctx, const uint8_t *buf, size_t len, char **err_out) {
    *err_out = NULL;

    JSValue function = JS_ReadObject(ctx, buf, len, JS_READ_OBJ_BYTECODE);
    if (JS_IsException(function)) {
        JS_FreeValue(ctx, function);
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }

    JSValue value = JS_EvalFunction(ctx, function);
    if (JS_IsException(value)) {
        JS_FreeValue(ctx, value);
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }

    char *result = qjs_value_to_result(ctx, value);
    JS_FreeValue(ctx, value);

    if (!result) {
        *err_out = qjs_take_exception(ctx);
        return NULL;
    }
    return result;
}

char *qjs_take_exception_text(JSContext *ctx) {
    if (!JS_HasException(ctx)) {
        return NULL;
    }
    return qjs_take_exception(ctx);
}

#ifdef _WIN32
#include <windows.h>
uint64_t qjs_current_thread_id(void) {
    return (uint64_t)GetCurrentThreadId();
}
#else
#include <pthread.h>
uint64_t qjs_current_thread_id(void) {
    return (uint64_t)(uintptr_t)pthread_self();
}
#endif

void qjs_free_result(char *s) {
    free(s);
}

void qjs_free_bytecode(JSContext *ctx, uint8_t *buf) {
    js_free(ctx, buf);
}

/* handler_id 存在 func_data[0] 里，一个注册项一个 id。 */
static int32_t qjs_handler_id(JSContext *ctx, JSValueConst *func_data) {
    int32_t id = 0;
    JS_ToInt32(ctx, &id, func_data[0]);
    return id;
}

static JSValue qjs_number_trampoline(JSContext *ctx, JSValueConst this_val,
                                     int argc, JSValueConst *argv,
                                     int magic, JSValueConst *func_data) {
    (void)this_val;
    (void)magic;

    double args[QJS_HOST_MAX_ARGS];
    if (argc > QJS_HOST_MAX_ARGS) {
        return JS_ThrowRangeError(ctx, "host function accepts at most %d arguments", QJS_HOST_MAX_ARGS);
    }

    for (int i = 0; i < argc; i++) {
        if (JS_ToFloat64(ctx, &args[i], argv[i]) < 0) {
            return JS_EXCEPTION;
        }
    }

    double result = _go_quickjsNumberHandler(qjs_handler_id(ctx, func_data), argc, args);
    return JS_NewFloat64(ctx, result);
}

static JSValue qjs_string_trampoline(JSContext *ctx, JSValueConst this_val,
                                     int argc, JSValueConst *argv,
                                     int magic, JSValueConst *func_data) {
    (void)this_val;
    (void)magic;

    if (argc < 1) {
        return JS_ThrowTypeError(ctx, "host function requires one string argument");
    }

    const char *text = JS_ToCString(ctx, argv[0]);
    if (!text) {
        return JS_EXCEPTION;
    }

    _go_quickjsStringHandler(qjs_handler_id(ctx, func_data), (char *)text);
    JS_FreeCString(ctx, text);
    return JS_UNDEFINED;
}

static int qjs_register_trampoline(JSContext *ctx, const char *name, int32_t handler_id,
                                   int arg_count, JSCFunctionData *trampoline) {
    JSValue data = JS_NewInt32(ctx, handler_id);
    JSValue function = JS_NewCFunctionData(ctx, trampoline, arg_count, 0, 1, &data);
    JS_FreeValue(ctx, data);

    if (JS_IsException(function)) {
        JS_FreeValue(ctx, function);
        return -1;
    }

    JSValue global = JS_GetGlobalObject(ctx);
    int rc = JS_SetPropertyStr(ctx, global, name, function);
    JS_FreeValue(ctx, global);

    return rc < 0 ? -1 : 0;
}

int qjs_register_number_function(JSContext *ctx, const char *name, int32_t handler_id, int arg_count) {
    return qjs_register_trampoline(ctx, name, handler_id, arg_count, qjs_number_trampoline);
}

int qjs_register_string_function(JSContext *ctx, const char *name, int32_t handler_id) {
    return qjs_register_trampoline(ctx, name, handler_id, 1, qjs_string_trampoline);
}
