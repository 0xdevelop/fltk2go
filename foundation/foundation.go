package foundation

// Rect 是以像素为单位的位置和尺寸。
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// NewRect 用位置和尺寸创建 Rect。
func NewRect(x, y, width, height int) Rect {
	return Rect{X: x, Y: y, Width: width, Height: height}
}
