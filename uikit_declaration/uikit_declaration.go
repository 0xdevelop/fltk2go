// Package uikit_declaration 定义界面声明文档的结构。
//
// 声明文档是 TS 侧与 Go 生成器之间唯一的契约：TS 在构建期执行后产出该文档，
// Go 生成器读取它并生成调用 uikit 的源码。运行期不存在这份文档，也不存在 TS。
//
// 数字一律是 float64，与 TS 的 number 同一语义；转成 FLTK 需要的整数只发生在
// 生成器写出调用那一行，取整方式固定为四舍五入。
package uikit_declaration

import "encoding/json"

// FormatVersion 是文档结构的版本号，TS 侧与生成器必须一致。
const FormatVersion = 1

// Kind 是控件种类，取值与 TS 侧的声明函数名一一对应。
type Kind string

const (
	KindLabel  Kind = "label"
	KindButton Kind = "button"
)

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

// Node 是一个控件声明。Props 的形状由 Kind 决定，由生成器按种类严格解码。
type Node struct {
	Kind  Kind            `json:"kind"`
	ID    string          `json:"id"`
	Props json.RawMessage `json:"props"`
}

// Frame 是控件的位置与尺寸，单位是像素。
type Frame struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// LabelProps 是 label 的属性。
type LabelProps struct {
	Frame     Frame    `json:"frame"`
	Text      string   `json:"text"`
	FontSize  *float64 `json:"fontSize,omitempty"`
	TextColor *uint32  `json:"textColor,omitempty"` // 0xRRGGBB
}

// ButtonProps 是 button 的属性。
// OnTap 是处理函数名，生成器据此产出 Go 接口方法，处理函数由业务用 Go 实现。
type ButtonProps struct {
	Frame           Frame   `json:"frame"`
	Title           string  `json:"title"`
	BackgroundColor *uint32 `json:"backgroundColor,omitempty"` // 0xRRGGBB
	OnTap           string  `json:"onTap,omitempty"`
}
