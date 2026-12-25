// Package segmentedcontrol provides a row of mutually exclusive choices.
package segmentedcontrol

import (
	"fmt"
	"slices"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

const gap = 4

// UISegmentedControl shows a few options side by side. Use a dropdown for more
// than about five.
type UISegmentedControl struct {
	v        view.UIView
	raw      *fltk_bridge.Group
	options  []string
	segments []*button.UIButton
	selected int
	onChange func(index int, option string)
}

func NewUISegmentedControl(r *foundation.Rect) *UISegmentedControl {
	if r == nil {
		r = &foundation.Rect{Width: 240, Height: 32}
	}
	s := &UISegmentedControl{raw: fltk_bridge.NewGroup(r.X, r.Y, r.Width, r.Height), selected: -1}
	s.raw.End()
	s.v.BindRaw(s.raw)
	s.v.BindHost(s.raw)
	s.v.SetAutomationRole("radiogroup").SetAutomationTextHandlers(func(option string) error {
		index := slices.Index(s.options, option)
		if index < 0 {
			return fmt.Errorf("segment %q not found", option)
		}
		s.choose(index)
		return nil
	}, nil).SetAutomationValueHandler(func() (string, bool) { return s.SelectedOption(), true })
	return s
}

func (s *UISegmentedControl) View() *view.UIView {
	if s == nil {
		return nil
	}
	return &s.v
}

func (s *UISegmentedControl) Raw() *fltk_bridge.Group {
	if s == nil {
		return nil
	}
	return s.raw
}

// SetOptions replaces the segments and selects the first one. It does not call
// the change handler. Do not call it from the change handler.
func (s *UISegmentedControl) SetOptions(options []string) {
	if s == nil {
		return
	}
	for _, segment := range s.segments {
		s.v.RemoveAutomationChild(segment)
		segment.View().RemoveFromSuperview()
		segment.Raw().Destroy()
	}
	s.options = slices.Clone(options)
	s.segments = nil
	s.selected = -1
	width := s.raw.W() + gap
	for i, option := range s.options {
		left, right := width*i/len(options), width*(i+1)/len(options)
		segment := button.NewUIButton(&foundation.Rect{
			X: s.raw.X() + left, Y: s.raw.Y(), Width: right - left - gap, Height: s.raw.H(),
		}, option)
		segment.SetVariant(button.Secondary)
		segment.OnTouchUpInside(func() { s.choose(i) })
		s.v.AddSubview(segment)
		s.segments = append(s.segments, segment)
	}
	s.SetSelectedIndex(0)
	s.raw.Redraw()
}

func (s *UISegmentedControl) Options() []string {
	if s == nil {
		return nil
	}
	return slices.Clone(s.options)
}

// SetSelectedIndex selects a segment without calling the change handler.
func (s *UISegmentedControl) SetSelectedIndex(index int) {
	if s == nil || index < 0 || index >= len(s.segments) || index == s.selected {
		return
	}
	if s.selected >= 0 {
		s.segments[s.selected].SetVariant(button.Secondary)
	}
	s.selected = index
	s.segments[index].SetVariant(button.Primary)
}

// SelectedIndex returns -1 if there are no options.
func (s *UISegmentedControl) SelectedIndex() int {
	if s == nil {
		return -1
	}
	return s.selected
}

func (s *UISegmentedControl) SelectedOption() string {
	if s == nil || s.selected < 0 {
		return ""
	}
	return s.options[s.selected]
}

// OnSelectionChanged is called when the user selects another segment.
func (s *UISegmentedControl) OnSelectionChanged(handler func(index int, option string)) {
	if s != nil {
		s.onChange = handler
	}
}

func (s *UISegmentedControl) choose(index int) {
	if index == s.selected {
		return
	}
	s.SetSelectedIndex(index)
	if s.onChange != nil {
		s.onChange(index, s.options[index])
	}
}
