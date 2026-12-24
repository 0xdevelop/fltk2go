// fltk2go 的 TS 界面声明库。
//
// 这里的函数只构造数据，不做任何运行时的事：构建期由 bun 执行一次，
// 产出的声明文档交给 Go 生成器写成源码。运行期的二进制里没有 TS，也没有本文件。
//
// 数字一律是 number（float64），取整只发生在生成器写出 FLTK 调用那一行。
// 控件函数在 controls.ts，由 Go 侧的 uikit_catalog 生成。

export * from "./node.ts";
export * from "./controls.ts";
