package counter

import (
	"strconv"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func BuildView(parent *view.UIView) view.Viewable {
	title := label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 552, Height: 36}, "Clicked 0 count", label.StyleFor(label.Title))
	title.View().SetAutomationID("counter.title").SetAutomationName("Counter value")

	btn := button.NewUIButton(&foundation.Rect{X: 24, Y: 76, Width: 160, Height: 40}, "点我 +1").SetVariant(button.Primary)
	btn.View().SetAutomationID("counter.increment").SetAutomationName("Increment counter")

	count := 0
	btn.OnTouchUpInside(func() {
		count++
		title.SetText("Clicked " + strconv.Itoa(count) + " count")
	})

	parent.AddSubview(title)
	parent.AddSubview(btn)

	return nil
}
