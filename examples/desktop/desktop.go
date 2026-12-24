package desktop

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/clipboard"
	"github.com/0xdevelop/fltk2go/uikit/dialog"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/timer"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// BuildView shows dialogs, the clipboard, timers and a combo box.
func BuildView(parent *view.UIView) view.Viewable {
	text := func(x, y, width int, content string, role label.TextRole) *label.UILabel {
		l := label.NewUILabelWithOptions(&foundation.Rect{X: x, Y: y, Width: width, Height: 28}, content, label.StyleFor(role))
		parent.AddSubview(l)
		return l
	}
	text(24, 24, 660, "Desktop services", label.Title)
	status := text(24, 396, 660, "Choose an action.", label.Body)
	status.View().SetAutomationID("desktop.status")
	report := func(format string, args ...any) { status.SetText(fmt.Sprintf(format, args...)) }

	action := func(column, row int, id, title string, run func()) {
		b := button.NewUIButton(&foundation.Rect{X: 24 + column*164, Y: 104 + row*76, Width: 152, Height: 36}, title).SetVariant(button.Secondary)
		b.View().SetAutomationID("desktop." + id)
		b.OnTouchUpInside(run)
		parent.AddSubview(b)
	}
	reportPaths := func(paths []string, err error) {
		switch {
		case errors.Is(err, dialog.ErrCancelled):
			report("Cancelled")
		case err != nil:
			report("Failed: %v", err)
		default:
			report("Chosen: %s", strings.Join(paths, ", "))
		}
	}
	reportPath := func(path string, err error) { reportPaths([]string{path}, err) }

	text(24, 76, 300, "Files", label.Caption)
	images := []dialog.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg"}}, {Name: "All files"}}
	action(0, 0, "open", "Open files…", func() {
		reportPaths(dialog.OpenFiles(dialog.FileOptions{Title: "Open images", Filters: images}))
	})
	action(1, 0, "directory", "Choose folder…", func() {
		reportPath(dialog.OpenDirectory(dialog.FileOptions{Title: "Choose a folder"}))
	})
	action(2, 0, "save", "Save as…", func() {
		reportPath(dialog.SaveFile(dialog.FileOptions{Title: "Save", FileName: "untitled.png", Filters: images[:1]}))
	})

	text(24, 152, 300, "Dialogs", label.Caption)
	action(0, 1, "prompt", "Ask for text…", func() {
		if name, ok := dialog.Prompt("Rename", "New name", "Untitled"); ok {
			report("New name: %s", name)
		}
	})
	action(1, 1, "choice", "Three choices…", func() {
		options := []string{"Cancel", "Save", "Discard"}
		report("Answer: %s", options[dialog.TitledChoice("Unsaved changes", "Save before closing?", options...)])
	})
	color := uint(0x2563EB00)
	action(2, 1, "color", "Pick a color…", func() {
		if picked, ok := dialog.PickColor("Color", color); ok {
			color = picked
			report("Color: #%06X", color>>8)
		}
	})

	text(24, 228, 300, "Clipboard and timer", label.Caption)
	action(0, 2, "copy", "Copy status", func() { clipboard.SetText(status.Text()) })
	action(1, 2, "paste", "Read clipboard", func() {
		clipboard.Text(func(text string) { report("Clipboard: %q", text) })
	})
	var countdown *timer.Timer
	action(2, 2, "countdown", "Start countdown", func() {
		countdown.Stop()
		left := 5
		report("%d", left)
		countdown = timer.Every(time.Second, func() {
			left--
			report("%d", left)
			if left == 0 {
				countdown.Stop()
			}
		})
	})
	// The timer must not outlive the label it updates.
	if raw, ok := status.View().Raw().(interface{ OnDelete(func()) }); ok {
		raw.OnDelete(func() { countdown.Stop() })
	}

	text(24, 304, 300, "Combo box: pick a unit or type your own", label.Caption)
	unit := uikit.NewUIComboBox(&foundation.Rect{X: 24, Y: 332, Width: 316, Height: 36})
	unit.View().SetAutomationID("desktop.unit").SetAutomationName("Unit")
	unit.SetOptions([]string{"km/h", "m/s", "mph"})
	unit.SetText("km/h")
	unit.OnChange(func(text string) { report("Unit: %s", text) })
	parent.AddSubview(unit)

	return nil
}
