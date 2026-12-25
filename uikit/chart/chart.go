// Package chart provides bar, line, area and donut charts.
package chart

import (
	"math"
	"strconv"
	"strings"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// Kind is the form of a chart.
type Kind = fltk_bridge.PlotKind

const (
	Bar   Kind = fltk_bridge.PlotBar   // compare amounts
	Line  Kind = fltk_bridge.PlotLine  // change over time
	Area  Kind = fltk_bridge.PlotArea  // change of one amount over time
	Donut Kind = fltk_bridge.PlotDonut // parts of a whole, from the first series
)

// Series is one set of values, one per category. Use math.NaN for a missing
// value.
type Series struct {
	Name   string
	Values []float64
	// Color is a uikit color. Zero picks the next color of the built-in
	// palette, which follows the theme.
	Color uint
}

// The palettes keep neighbors apart for color blind readers. Their order
// matters. Beyond the last color everything is gray: combine small series or
// use several charts instead.
var (
	lightPalette = [...]uint{0x257DE000, 0xF4723000, 0x00B89400, 0xF2A60000, 0xEE7FAC00, 0x008A1700, 0x6A4CE200, 0xEC464700}
	darkPalette  = [...]uint{0x338CED00, 0xE7662400, 0x00A88800, 0xD28E0500, 0xE24D8B00, 0x0AAC2300, 0x9887EF00, 0xEB626300}
)

// UIChart shows series of numbers. It draws the axes, a legend for several
// series, and the values below the mouse pointer.
type UIChart struct {
	v          view.UIView
	raw        *fltk_bridge.Plot
	kind       Kind
	categories []string
	series     []Series
}

func NewUIChart(r *foundation.Rect, kind Kind) *UIChart {
	if r == nil {
		r = &foundation.Rect{Width: 320, Height: 200}
	}
	c := &UIChart{raw: fltk_bridge.NewPlot(r.X, r.Y, r.Width, r.Height)}
	c.v.BindRaw(c.raw)
	c.v.SetAutomationRole("chart").SetAutomationValueHandler(func() (string, bool) { return c.Table(), true })
	c.raw.OnDelete(theme.OnChange(func(theme.Theme) { c.reload() }))
	c.SetKind(kind)
	c.reload()
	return c
}

func (c *UIChart) View() *view.UIView {
	if c == nil {
		return nil
	}
	return &c.v
}

func (c *UIChart) Raw() *fltk_bridge.Plot {
	if c == nil {
		return nil
	}
	return c.raw
}

func (c *UIChart) SetKind(kind Kind) {
	if c != nil {
		c.kind = kind
		c.raw.SetKind(kind)
	}
}

func (c *UIChart) Kind() Kind {
	if c == nil {
		return Bar
	}
	return c.kind
}

// SetCategories names the positions on the horizontal axis, or the segments of
// a donut. Values without a category are not shown.
func (c *UIChart) SetCategories(categories []string) {
	if c != nil {
		c.categories = append([]string(nil), categories...)
		c.reload()
	}
}

// SetSeries replaces all values.
func (c *UIChart) SetSeries(series ...Series) {
	if c == nil {
		return
	}
	c.series = make([]Series, len(series))
	for i, s := range series {
		s.Values = append([]float64(nil), s.Values...)
		c.series[i] = s
	}
	c.reload()
}

// SetRange fixes the value axis, for example to keep a live chart steady.
// Values outside are drawn at the edge.
func (c *UIChart) SetRange(low, high float64) {
	if c != nil && low < high {
		c.raw.SetRange(low, high)
	}
}

// ClearRange derives the value axis from the values again.
func (c *UIChart) ClearRange() {
	if c != nil {
		c.raw.ClearRange()
	}
}

// Table returns the data as tab separated text, for assistive tools, tests and
// the clipboard.
func (c *UIChart) Table() string {
	if c == nil {
		return ""
	}
	var b strings.Builder
	for _, s := range c.series {
		b.WriteString("\t" + s.Name)
	}
	for i, category := range c.categories {
		b.WriteString("\n" + category)
		for _, s := range c.series {
			b.WriteByte('\t')
			if i < len(s.Values) && !math.IsNaN(s.Values[i]) {
				b.WriteString(strconv.FormatFloat(s.Values[i], 'g', -1, 64))
			}
		}
	}
	return b.String()
}

func (c *UIChart) reload() {
	c.raw.SetColor(fltk_bridge.Color(theme.Color(theme.Surface)))
	c.raw.SetTextColors(fltk_bridge.Color(theme.Color(theme.Text)),
		fltk_bridge.Color(theme.Color(theme.TextSecondary)), fltk_bridge.Color(theme.Color(theme.Track)))
	c.raw.Clear()
	for i, category := range c.categories {
		c.raw.AddCategory(category, paletteColor(i))
	}
	for i, s := range c.series {
		color := fltk_bridge.Color(s.Color)
		if s.Color == 0 {
			color = paletteColor(i)
		}
		c.raw.AddSeries(s.Name, color, s.Values)
	}
}

func paletteColor(i int) fltk_bridge.Color {
	palette := &lightPalette
	if current, ok := theme.Current(); ok && current.Dark {
		palette = &darkPalette
	}
	if i < len(palette) {
		return fltk_bridge.Color(palette[i])
	}
	return fltk_bridge.Color(theme.Color(theme.TextSecondary))
}
