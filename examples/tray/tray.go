package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// IconPNG 生成示例用的托盘图标。正式应用应传入自己的 PNG。
func IconPNG() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 0x42, G: 0xA5, B: 0xF5, A: 0xFF})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// BuildView 在聚合入口的预览区说明这个示例要单独运行。
func BuildView(parent *view.UIView) view.Viewable {
	text := label.NewUILabel(&foundation.Rect{X: 20, Y: 20, Width: 460, Height: 80}, "托盘示例请点左侧的单独运行。关闭窗口后进程留在托盘，从托盘恢复窗口，退出后图标消失。")
	parent.AddSubview(text)
	return text
}
