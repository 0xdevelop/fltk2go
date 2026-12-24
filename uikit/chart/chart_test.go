package chart

import (
	"math"
	"strings"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/theme"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestEveryKindDrawsAnyData(t *testing.T) { guitest.Run(t, testDraw) }

func testDraw(t *testing.T) {
	for _, kind := range []Kind{Bar, Line, Area, Donut} {
		for _, size := range []foundation.Rect{{Width: 320, Height: 200}, {Width: 30, Height: 20}} {
			c := NewUIChart(&size, kind)
			empty := capture(t, c)
			for _, values := range [][]float64{nil, {}, {0, 0}, {5}, {-3, 4}, {math.NaN(), 2}, {math.Inf(1), 1}, {1e300, -1e300}, {7, 7}} {
				c.SetCategories([]string{"一月", "a very long category name"})
				c.SetSeries(Series{Name: "s", Values: values}, Series{Name: "t", Values: values})
				capture(t, c)
			}
			c.SetSeries(Series{Name: "s", Values: []float64{3, 5}})
			if size.Width > 100 && capture(t, c) == empty {
				t.Errorf("kind %d draws nothing", kind)
			}
			c.Raw().Destroy()
		}
	}
	fltk_bridge.Check()
}

func capture(t *testing.T, c *UIChart) string {
	t.Helper()
	img, err := fltk_bridge.CaptureWidget(c.Raw())
	if err != nil {
		t.Fatal(err)
	}
	return string(img.Pix)
}

func TestPositionsMapToCategories(t *testing.T) { guitest.Run(t, testIndexAt) }

func testIndexAt(t *testing.T) {
	c := NewUIChart(&foundation.Rect{X: 100, Y: 50, Width: 400, Height: 200}, Bar)
	defer c.Raw().Destroy()
	if got := c.Raw().IndexAt(300, 150); got != -1 {
		t.Errorf("an empty chart has category %d", got)
	}
	c.SetCategories([]string{"a", "b", "c", "d"})
	c.SetSeries(Series{Values: []float64{1, 1, 1, 1}})
	if first, last := c.Raw().IndexAt(150, 150), c.Raw().IndexAt(485, 150); first != 0 || last != 3 {
		t.Errorf("bar categories = %d and %d, want 0 and 3", first, last)
	}
	if got := c.Raw().IndexAt(10, 10); got != -1 {
		t.Errorf("outside = %d", got)
	}
	// Four equal quarters, clockwise from the top. The ring is centered at
	// (200, 150) with a radius of 92.
	c.SetKind(Donut)
	for want, p := range [][2]int{{250, 100}, {250, 200}, {150, 200}, {150, 100}} {
		if got := c.Raw().IndexAt(p[0], p[1]); got != want {
			t.Errorf("segment at %v = %d, want %d", p, got, want)
		}
	}
	if got := c.Raw().IndexAt(200, 150); got != -1 {
		t.Errorf("the hole has segment %d", got)
	}
}

func TestTable(t *testing.T) { guitest.Run(t, testTable) }

func testTable(t *testing.T) {
	c := NewUIChart(nil, Line)
	defer c.Raw().Destroy()
	values := []float64{1.5, math.NaN()}
	c.SetCategories([]string{"Mon", "Tue"})
	c.SetSeries(Series{Name: "A", Values: values}, Series{Name: "B", Values: []float64{2}})
	values[0] = 99 // The chart keeps its own copy.
	if got, want := c.Table(), "\tA\tB\nMon\t1.5\t2\nTue\t\t"; got != want {
		t.Fatalf("table = %q, want %q", got, want)
	}
	if !strings.Contains(c.View().AutomationSnapshot().Value, "1.5") {
		t.Fatal("the data is missing in the automation snapshot")
	}
}

func TestFollowsThemeUntilDeleted(t *testing.T) { guitest.Run(t, testTheme) }

func testTheme(t *testing.T) {
	theme.Apply(theme.Light())
	defer theme.Reset()
	c := NewUIChart(nil, Bar)
	c.SetCategories([]string{"a"})
	c.SetSeries(Series{Values: []float64{1}})
	light := capture(t, c)
	theme.Apply(theme.Dark())
	if capture(t, c) == light {
		t.Fatal("the chart did not change with the theme")
	}
	c.Raw().Destroy()
	fltk_bridge.Check()
	theme.Apply(theme.Light()) // Must not touch the deleted chart.
}
