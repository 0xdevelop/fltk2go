package declarative

import (
	"fmt"

	"examples/declarative/ui"

	"github.com/0xdevelop/fltk2go/uikit/view"
)

// screen implements the handlers named in ui/settings.ts.
// A handler that is missing or has the wrong parameters does not compile.
type screen struct {
	*ui.Settings
	unit string
}

func (s *screen) NameChanged()                   { s.Status.SetText("Not saved") }
func (s *screen) UnitChanged(_ int, unit string) { s.unit = unit; s.Status.SetText("Unit: " + unit) }
func (s *screen) VolumeChanged(value float64)    { s.Level.SetProgress(value) }
func (s *screen) NotifyChanged(checked bool) {
	s.Status.SetText(fmt.Sprintf("Notifications: %t", checked))
}

func (s *screen) Save() {
	name := s.Name.Text()
	if name == "" {
		name = "Anonymous"
	}
	s.Status.SetText(fmt.Sprintf("Saved for %s, %s, volume %.0f", name, s.unit, s.Volume.Value()))
}

// BuildView mounts the interface declared in ui/settings.ts.
func BuildView(parent *view.UIView) view.Viewable {
	s := &screen{unit: "km/h"}
	s.Settings = ui.BuildSettings(parent, s)
	return nil
}
