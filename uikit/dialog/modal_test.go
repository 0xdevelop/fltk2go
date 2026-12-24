package dialog

import (
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestMain(m *testing.M) { guitest.Main(m) }

// answer runs action while the next modal dialog blocks the test.
func answer(t *testing.T, action func() bool) {
	fltk_bridge.StartTimeout(0.1, func() {
		if !action() {
			t.Error("the dialog did not accept the answer")
			fltk_bridge.CloseModal()
		}
	})
}

func press(label string) func() bool {
	return func() bool { return fltk_bridge.PressModalButton(label) }
}

func TestDialogs(t *testing.T) { guitest.Run(t, testDialogs) }

func testDialogs(t *testing.T) {
	if fltk_bridge.PressModalButton("OK") || fltk_bridge.CloseModal() {
		t.Fatal("found a modal dialog before opening one")
	}

	options := []string{"Cancel", "Save", "Discard"}
	for want, label := range options {
		answer(t, press(label))
		if got := TitledChoice("Unsaved changes", "Save 100% of them?", options...); got != want {
			t.Errorf("choice %q = %d, want %d", label, got, want)
		}
	}
	answer(t, fltk_bridge.CloseModal)
	if got := Choice("Continue?", "Cancel", "Continue"); got != 0 {
		t.Errorf("closing the dialog = %d, want 0", got)
	}

	answer(t, press("OK"))
	if text, ok := Prompt("Rename", "New name", "报告 100%"); !ok || text != "报告 100%" {
		t.Errorf("prompt = %q, %v", text, ok)
	}
	answer(t, press("Cancel"))
	if text, ok := Prompt("Rename", "New name", "old"); ok || text != "" {
		t.Errorf("cancelled prompt = %q, %v", text, ok)
	}
	answer(t, press("OK"))
	if text, ok := PromptPassword("Unlock", "Password"); !ok || text != "" {
		t.Errorf("password = %q, %v", text, ok)
	}

	answer(t, press("OK"))
	if color, ok := PickColor("Color", 0x2563EB00); !ok || color != 0x2563EB00 {
		t.Errorf("color = %#x, %v", color, ok)
	}
	answer(t, press("Cancel"))
	if color, ok := PickColor("Color", 0x10203000); ok || color != 0x10203000 {
		t.Errorf("cancelled color = %#x, %v", color, ok)
	}
}

func TestFileFilters(t *testing.T) {
	for _, test := range []struct {
		filters []FileFilter
		want    string
	}{
		{nil, ""},
		{[]FileFilter{{Name: "Text", Extensions: []string{"txt"}}}, "Text\t*.txt"},
		{[]FileFilter{{Name: "Images", Extensions: []string{"png", ".jpg", "*.gif"}}, {Name: "All\tfiles"}},
			"Images\t*.{png,jpg,gif}\nAll files\t*"},
	} {
		if got := filterPattern(test.filters); got != test.want {
			t.Errorf("filterPattern(%v) = %q, want %q", test.filters, got, test.want)
		}
	}
}

func TestFileChooserSetup(t *testing.T) { guitest.Run(t, testFileChooserSetup) }

func testFileChooserSetup(t *testing.T) {
	c := newChooser(FileOptions{
		Title: "Export", Directory: "/tmp", FileName: "report.csv",
		Filters: []FileFilter{{Name: "CSV", Extensions: []string{"csv"}}},
	}, fltk_bridge.NativeFileChooser_BROWSE_SAVE_FILE)
	defer c.Destroy()
	if c.Title() != "Export" || c.Directory() != "/tmp" || c.PresetFile() != "report.csv" || c.FilterCount() != 1 {
		t.Fatalf("title %q, directory %q, file %q, %d filters", c.Title(), c.Directory(), c.PresetFile(), c.FilterCount())
	}
	if c.Options()&fltk_bridge.NativeFileChooser_SAVEAS_CONFIRM == 0 {
		t.Fatal("saving over an existing file is not confirmed")
	}
}
