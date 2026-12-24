// Package uikit_declaration 定义界面声明文档的结构。
//
// 声明文档是 TS 侧与 Go 生成器之间唯一的契约：TS 在构建期执行后产出该文档，
// Go 生成器读取它并生成调用 uikit 的源码。运行期不存在这份文档，也不存在 TS。
//
// 数字一律是 float64，与 TS 的 number 同一语义；转成 FLTK 需要的整数只发生在
// 生成器写出调用那一行，取整方式固定为四舍五入。
package uikit_declaration

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// FormatVersion 是文档结构的版本号，TS 侧与生成器必须一致。
const FormatVersion = 1

// Kind 是控件种类，取值见 uikit_catalog.Controls，与 TS 侧的声明函数名一一对应。
type Kind string

// Document 是一份界面声明，当前一份文档对应一个窗口。
type Document struct {
	FormatVersion int    `json:"formatVersion"`
	Window        Window `json:"window"`
}

// Window 是窗口本身的声明。
type Window struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	Children []Node  `json:"children"`
}

// Node 是一个控件声明。Props 含 frame 和 uikit_catalog 中该控件的属性、事件，
// 由生成器按目录严格核对。事件的值是处理函数名。
type Node struct {
	Kind  Kind            `json:"kind"`
	ID    string          `json:"id"`
	Props json.RawMessage `json:"props"`
	// Children 是子控件，只有容器可以有。坐标与窗口里其他控件一样，相对窗口左上角。
	Children []Node `json:"children,omitempty"`
}

// Frame 是控件的位置与尺寸，单位是像素。
type Frame struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Parse 解析声明文档。结构里没有的字段会报错，避免写错的名字被悄悄忽略。
func Parse(data []byte) (Document, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var document Document
	if err := decoder.Decode(&document); err != nil {
		return Document{}, fmt.Errorf("uikit_declaration: %w", err)
	}
	return document, nil
}
