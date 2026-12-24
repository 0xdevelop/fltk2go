// Package ts_view 内嵌 TypeScript 声明库，供 cmd/uikit_generate 使用。
package ts_view

import "embed"

//go:generate go run ./generate

// Files 是声明库的全部源文件。
//
//go:embed *.ts
var Files embed.FS
