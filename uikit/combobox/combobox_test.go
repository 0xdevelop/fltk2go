package combobox

import (
	"slices"
	"testing"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestComboBox(t *testing.T) { guitest.Run(t, testComboBox) }

func testComboBox(t *testing.T) {
	c := NewUIComboBox(&foundation.Rect{Width: 160, Height: 30})
	defer c.Raw().Destroy()
	var changes []string
	c.OnChange(func(text string) { changes = append(changes, text) })

	c.SetText("custom")
	c.SetOptions([]string{"km/h", "m/s"})
	if c.Text() != "custom" || len(changes) != 0 {
		t.Fatalf("text = %q, changes = %v after setting options", c.Text(), changes)
	}
	if got := c.Raw().MenuButton().Size(); got != 3 { // two options and the terminator
		t.Fatalf("native menu size = %d, want 3", got)
	}

	c.pick("km/h")
	c.View().SetAutomationID("combo")
	if err := view.AutomationSetText("combo", "typed"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"km/h", "typed"}; !slices.Equal(changes, want) || c.Text() != "typed" {
		t.Fatalf("changes = %v, text = %q, want %v", changes, c.Text(), want)
	}

	c.Options()[0] = "changed"
	if c.Options()[0] != "km/h" {
		t.Fatal("Options exposes internal state")
	}
}

func TestNilSafety(t *testing.T) {
	var c *UIComboBox
	c.SetOptions(nil)
	c.SetText("")
	c.OnChange(nil)
	if c.Text() != "" || c.View() != nil || c.Raw() != nil || c.Options() != nil {
		t.Fatal("nil combo box returned a value")
	}
}
