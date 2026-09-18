#include "qjs_object.h"

#include <stdlib.h>
#include <string.h>

#include "_cgo_export.h"
#include "qjs_shim.h"

/* 拥有所有权的 JSValue。Go 侧只拿指针，不碰内部结构。 */
struct qjs_owned_value {
    JSValue value;
};

static qjs_owned_value *qjs_own(JSValue value) {
    qjs_owned_value *owned = malloc(sizeof(qjs_owned_value));
    if (!owned) {
        return NULL;
    }
    owned->value = value;
    return owned;
}

void qjs_value_release(JSContext *ctx, qjs_owned_value *value) {
    if (!value) {
        return;
    }
    JS_FreeValue(ctx, value->value);
    free(value);
}

JSValue qjs_value_take(JSContext *ctx, qjs_owned_value *value) {
    (void)ctx;
    if (!value) {
        return JS_UNDEFINED;
    }
    JSValue result = value->value;
    free(value);
    return result;
}

/* ---- 句柄类 ---- */

/* 句柄号存在对象的不透明槽里。槽存的是整数，不是指针，
   Go 侧的对象生命周期与 JS 侧解耦，不会出现悬空指针。 */
static JSValue qjs_method_trampoline(JSContext *ctx, JSValueConst this_val,
                                     int argc, JSValueConst *argv,
                                     int magic, JSValueConst *func_data) {
    (void)magic;

    int32_t method_id = 0;
    JS_ToInt32(ctx, &method_id, func_data[0]);

    uint32_t class_id = 0;
    uint32_t raw_class_id = 0;
    JS_ToUint32(ctx, &raw_class_id, func_data[1]);
    class_id = raw_class_id;

    void *opaque = JS_GetOpaque(this_val, class_id);
    if (!opaque) {
        return JS_ThrowTypeError(ctx, "method called on a non-handle object");
    }

    int32_t handle_id = (int32_t)(intptr_t)opaque;

    char *error = _go_quickjsMethodHandler(method_id, handle_id, argc, argv);
    if (error) {
        JSValue exception = JS_ThrowTypeError(ctx, "%s", error);
        qjs_free_result(error);
        return exception;
    }

    return JS_UNDEFINED;
}

uint32_t qjs_class_define(JSContext *ctx, const char *name) {
    JSRuntime *runtime = JS_GetRuntime(ctx);

    JSClassID class_id = 0;
    JS_NewClassID(runtime, &class_id);

    JSClassDef definition = {
        .class_name = name,
        .finalizer = NULL,
        .gc_mark = NULL,
        .call = NULL,
        .exotic = NULL,
    };

    if (JS_NewClass(runtime, class_id, &definition) < 0) {
        return 0;
    }

    JSValue prototype = JS_NewObject(ctx);
    if (JS_IsException(prototype)) {
        JS_FreeValue(ctx, prototype);
        return 0;
    }
    JS_SetClassProto(ctx, class_id, prototype);

    return (uint32_t)class_id;
}

int qjs_class_define_method(JSContext *ctx, uint32_t class_id, const char *name,
                            int32_t method_id, int arg_count) {
    JSValue prototype = JS_GetClassProto(ctx, (JSClassID)class_id);
    if (JS_IsException(prototype)) {
        JS_FreeValue(ctx, prototype);
        return -1;
    }

    JSValue data[2] = {
        JS_NewInt32(ctx, method_id),
        JS_NewUint32(ctx, class_id),
    };

    JSValue method = JS_NewCFunctionData(ctx, qjs_method_trampoline, arg_count, 0, 2, data);
    JS_FreeValue(ctx, data[0]);
    JS_FreeValue(ctx, data[1]);

    if (JS_IsException(method)) {
        JS_FreeValue(ctx, method);
        JS_FreeValue(ctx, prototype);
        return -1;
    }

    int rc = JS_SetPropertyStr(ctx, prototype, name, method);
    JS_FreeValue(ctx, prototype);

    return rc < 0 ? -1 : 0;
}

qjs_owned_value *qjs_handle_new(JSContext *ctx, uint32_t class_id, int32_t handle_id) {
    JSValue object = JS_NewObjectClass(ctx, (int)class_id);
    if (JS_IsException(object)) {
        JS_FreeValue(ctx, object);
        return NULL;
    }

    JS_SetOpaque(object, (void *)(intptr_t)handle_id);
    return qjs_own(object);
}

/* ---- 全局函数 ---- */

static JSValue qjs_call_trampoline(JSContext *ctx, JSValueConst this_val,
                                   int argc, JSValueConst *argv,
                                   int magic, JSValueConst *func_data) {
    (void)this_val;
    (void)magic;

    int32_t function_id = 0;
    JS_ToInt32(ctx, &function_id, func_data[0]);

    char *error = NULL;
    qjs_owned_value *result = _go_quickjsCallHandler(function_id, argc, argv, &error);

    if (error) {
        JSValue exception = JS_ThrowTypeError(ctx, "%s", error);
        qjs_free_result(error);
        return exception;
    }

    if (!result) {
        return JS_UNDEFINED;
    }
    return qjs_value_take(ctx, result);
}

int qjs_function_define(JSContext *ctx, const char *name, int32_t function_id, int arg_count) {
    JSValue data = JS_NewInt32(ctx, function_id);
    JSValue function = JS_NewCFunctionData(ctx, qjs_call_trampoline, arg_count, 0, 1, &data);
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

/* ---- 实参读取 ---- */

int qjs_arg_number(JSContext *ctx, JSValueConst *argv, int index, double *out) {
    if (!JS_IsNumber(argv[index])) {
        return 0;
    }
    return JS_ToFloat64(ctx, out, argv[index]) < 0 ? 0 : 1;
}

int qjs_arg_bool(JSContext *ctx, JSValueConst *argv, int index, int *out) {
    (void)ctx;
    if (!JS_IsBool(argv[index])) {
        return 0;
    }
    *out = JS_ToBool(ctx, argv[index]);
    return 1;
}

char *qjs_arg_string(JSContext *ctx, JSValueConst *argv, int index) {
    if (!JS_IsString(argv[index])) {
        return NULL;
    }

    const char *text = JS_ToCString(ctx, argv[index]);
    if (!text) {
        return NULL;
    }

    char *copy = strdup(text);
    JS_FreeCString(ctx, text);
    return copy;
}

qjs_owned_value *qjs_arg_object(JSContext *ctx, JSValueConst *argv, int index) {
    if (!JS_IsObject(argv[index])) {
        return NULL;
    }
    return qjs_own(JS_DupValue(ctx, argv[index]));
}

qjs_owned_value *qjs_arg_function(JSContext *ctx, JSValueConst *argv, int index) {
    if (!JS_IsFunction(ctx, argv[index])) {
        return NULL;
    }
    return qjs_own(JS_DupValue(ctx, argv[index]));
}

qjs_owned_value *qjs_arg_array(JSContext *ctx, JSValueConst *argv, int index) {
    if (!JS_IsArray(argv[index])) {
        return NULL;
    }
    return qjs_own(JS_DupValue(ctx, argv[index]));
}

/* ---- 对象属性 ---- */

int qjs_object_has(JSContext *ctx, qjs_owned_value *object, const char *key) {
    JSValue value = JS_GetPropertyStr(ctx, object->value, key);
    int present = !JS_IsUndefined(value) && !JS_IsException(value);
    JS_FreeValue(ctx, value);
    return present;
}

int qjs_object_number(JSContext *ctx, qjs_owned_value *object, const char *key, double *out) {
    JSValue value = JS_GetPropertyStr(ctx, object->value, key);
    int ok = 0;
    if (JS_IsNumber(value)) {
        ok = JS_ToFloat64(ctx, out, value) < 0 ? 0 : 1;
    }
    JS_FreeValue(ctx, value);
    return ok;
}

int qjs_object_bool(JSContext *ctx, qjs_owned_value *object, const char *key, int *out) {
    JSValue value = JS_GetPropertyStr(ctx, object->value, key);
    int ok = 0;
    if (JS_IsBool(value)) {
        *out = JS_ToBool(ctx, value);
        ok = 1;
    }
    JS_FreeValue(ctx, value);
    return ok;
}

char *qjs_object_string(JSContext *ctx, qjs_owned_value *object, const char *key) {
    JSValue value = JS_GetPropertyStr(ctx, object->value, key);
    char *copy = NULL;

    if (JS_IsString(value)) {
        const char *text = JS_ToCString(ctx, value);
        if (text) {
            copy = strdup(text);
            JS_FreeCString(ctx, text);
        }
    }

    JS_FreeValue(ctx, value);
    return copy;
}

qjs_owned_value *qjs_object_function(JSContext *ctx, qjs_owned_value *object, const char *key) {
    JSValue value = JS_GetPropertyStr(ctx, object->value, key);

    if (!JS_IsFunction(ctx, value)) {
        JS_FreeValue(ctx, value);
        return NULL;
    }
    return qjs_own(value);
}

int qjs_object_string_array_length(JSContext *ctx, qjs_owned_value *object, const char *key) {
    JSValue value = JS_GetPropertyStr(ctx, object->value, key);
    if (!JS_IsArray(value)) {
        JS_FreeValue(ctx, value);
        return -1;
    }

    JSValue length = JS_GetPropertyStr(ctx, value, "length");
    uint32_t count = 0;
    int ok = JS_ToUint32(ctx, &count, length) == 0;

    JS_FreeValue(ctx, length);
    JS_FreeValue(ctx, value);

    return ok ? (int)count : -1;
}

char *qjs_object_string_array_item(JSContext *ctx, qjs_owned_value *object, const char *key, int index) {
    JSValue array = JS_GetPropertyStr(ctx, object->value, key);
    if (!JS_IsArray(array)) {
        JS_FreeValue(ctx, array);
        return NULL;
    }

    JSValue item = JS_GetPropertyUint32(ctx, array, (uint32_t)index);
    char *copy = NULL;

    if (JS_IsString(item)) {
        const char *text = JS_ToCString(ctx, item);
        if (text) {
            copy = strdup(text);
            JS_FreeCString(ctx, text);
        }
    }

    JS_FreeValue(ctx, item);
    JS_FreeValue(ctx, array);
    return copy;
}

/* ---- 数组 ---- */

int qjs_array_length(JSContext *ctx, qjs_owned_value *array) {
    JSValue length = JS_GetPropertyStr(ctx, array->value, "length");
    uint32_t count = 0;
    int ok = JS_ToUint32(ctx, &count, length) == 0;
    JS_FreeValue(ctx, length);
    return ok ? (int)count : -1;
}

int32_t qjs_array_handle_id(JSContext *ctx, qjs_owned_value *array, int index, uint32_t class_id_hint) {
    JSValue item = JS_GetPropertyUint32(ctx, array->value, (uint32_t)index);
    void *opaque = JS_GetOpaque(item, (JSClassID)class_id_hint);
    JS_FreeValue(ctx, item);

    if (!opaque) {
        return -1;
    }
    return (int32_t)(intptr_t)opaque;
}

/* ---- 回调 ---- */

static char *qjs_invoke(JSContext *ctx, qjs_owned_value *function, int argc, JSValue *argv) {
    JSValue result = JS_Call(ctx, function->value, JS_UNDEFINED, argc, (JSValueConst *)argv);

    for (int i = 0; i < argc; i++) {
        JS_FreeValue(ctx, argv[i]);
    }

    if (JS_IsException(result)) {
        JS_FreeValue(ctx, result);
        return qjs_take_exception_text(ctx);
    }

    JS_FreeValue(ctx, result);
    return NULL;
}

char *qjs_call_void(JSContext *ctx, qjs_owned_value *function) {
    return qjs_invoke(ctx, function, 0, NULL);
}

char *qjs_call_bool(JSContext *ctx, qjs_owned_value *function, int value) {
    JSValue args[1] = {JS_NewBool(ctx, value)};
    return qjs_invoke(ctx, function, 1, args);
}

char *qjs_call_number(JSContext *ctx, qjs_owned_value *function, double value) {
    JSValue args[1] = {JS_NewFloat64(ctx, value)};
    return qjs_invoke(ctx, function, 1, args);
}

char *qjs_call_index_string(JSContext *ctx, qjs_owned_value *function, int32_t index, const char *text) {
    JSValue args[2] = {
        JS_NewInt32(ctx, index),
        JS_NewString(ctx, text),
    };
    return qjs_invoke(ctx, function, 2, args);
}
