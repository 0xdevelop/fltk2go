// 由 uikit_catalog 重新生成 ts_view/controls.ts，在 ts_view 目录下由 go generate 调用。
package main

import (
	"log"
	"os"

	"github.com/0xdevelop/fltk2go/uikit_catalog"
)

func main() {
	if err := os.WriteFile("controls.ts", []byte(uikit_catalog.EmitDeclarationModule()), 0o644); err != nil {
		log.Fatal(err)
	}
}
