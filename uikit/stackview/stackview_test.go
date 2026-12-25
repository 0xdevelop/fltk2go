package stackview

import (
	"slices"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/scrollview"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestNestedChildrenAreInAutomationTree(t *testing.T) { guitest.Run(t, testAutomationTree) }

func testAutomationTree(t *testing.T) {
	win := fltk_bridge.NewWindow(200, 200)
	defer win.Destroy()
	scroll := scrollview.NewUIScrollView(&foundation.Rect{Width: 200, Height: 200})
	stack := NewUIStackView(&foundation.Rect{Width: 200, Height: 200}, AxisVertical)
	b := button.NewUIButton(&foundation.Rect{Width: 80, Height: 30}, "Go")
	b.View().SetAutomationID("nested")
	stack.AddArrangedSubview(b)
	scroll.AddSubview(stack)
	if !contains(scroll.View().AutomationSnapshot(), "nested") {
		t.Fatal("a button inside a stack is missing below the scroll view")
	}
	scroll.RemoveSubview(stack)
	if contains(scroll.View().AutomationSnapshot(), "nested") {
		t.Fatal("a removed view is still below the scroll view")
	}
}

func contains(node view.AutomationNode, id string) bool {
	return node.ID == id || slices.ContainsFunc(node.Children, func(child view.AutomationNode) bool { return contains(child, id) })
}
