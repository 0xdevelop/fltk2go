package segmentedcontrol

import (
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestSelection(t *testing.T) { guitest.Run(t, testSelection) }

func testSelection(t *testing.T) {
	s := NewUISegmentedControl(&foundation.Rect{X: 10, Y: 10, Width: 300, Height: 30})
	defer s.Raw().Destroy()
	if s.SelectedIndex() != -1 || s.SelectedOption() != "" {
		t.Fatal("an empty control has a selection")
	}
	calls := 0
	var last string
	s.OnSelectionChanged(func(_ int, option string) { calls++; last = option })
	s.SetOptions([]string{"Day", "Week", "Month"})
	s.SetSelectedIndex(1)
	s.SetSelectedIndex(7)
	if s.SelectedOption() != "Week" || calls != 0 {
		t.Fatalf("selected %q after %d calls", s.SelectedOption(), calls)
	}

	s.View().SetAutomationID("test.range")
	if err := view.AutomationSetText("test.range", "Month"); err != nil {
		t.Fatal(err)
	}
	if err := view.AutomationSetText("test.range", "Month"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || last != "Month" || s.SelectedIndex() != 2 {
		t.Fatalf("%d calls, last %q, selected %d", calls, last, s.SelectedIndex())
	}
	if view.AutomationSetText("test.range", "Year") == nil {
		t.Fatal("an unknown option was accepted")
	}

	end := s.segments[2].Raw()
	if end.X()+end.W() != 310 {
		t.Fatalf("the last segment ends at %d, want 310", end.X()+end.W())
	}
	s.SetOptions([]string{"A"})
	fltk_bridge.Check()
	if len(s.View().AutomationSnapshot().Children) != 1 || s.Raw().ChildCount() != 1 {
		t.Fatal("old segments are still there")
	}
}
