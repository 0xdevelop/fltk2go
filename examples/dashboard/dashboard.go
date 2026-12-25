package dashboard

import (
	"math"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/chart"
	"github.com/0xdevelop/fltk2go/uikit/gridview"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/segmentedcontrol"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

type period struct {
	name             string
	labels           []string
	upload, download []float64
}

// The numbers are made up. NaN marks an hour without a measurement.
var periods = []period{
	{"Day", []string{"00:00", "04:00", "08:00", "12:00", "16:00", "20:00"},
		[]float64{3, 2, 14, 22, 19, 11}, []float64{12, 6, 38, 61, math.NaN(), 47}},
	{"Week", []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
		[]float64{88, 93, 71, 102, 97, 45, 38}, []float64{310, 295, 342, 371, 330, 214, 190}},
	{"Year", []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		[]float64{2100, 2240, 2310, 2050, 2480, 2620, 2390, 2210, 2700, 2810, 2950, 3020},
		[]float64{8200, 8900, 9100, 8700, 9900, 10400, 9800, 9300, 11200, 11800, 12100, 12600}},
}

// BuildView shows charts in a grid, with a segmented control to pick the period.
func BuildView(parent *view.UIView) view.Viewable {
	parent.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 20, Width: 320, Height: 32}, "Network traffic (MB)", label.StyleFor(label.Title)))

	grid := gridview.NewUIGridView(&foundation.Rect{X: 24, Y: 68, Width: 660, Height: 440}, 2)
	grid.SetSpacing(16)
	newChart := func(id, title string, kind uikit.ChartKind) *chart.UIChart {
		card := gridview.NewUIGridView(&foundation.Rect{Width: 200, Height: 120}, 1)
		card.SetBackgroundColor(theme.Color(theme.Surface))
		card.SetMargin(theme.SpaceM)
		card.AddArrangedSubview(label.NewUILabelWithOptions(&foundation.Rect{Width: 100, Height: 24}, title, label.StyleFor(label.Caption)))
		c := chart.NewUIChart(&foundation.Rect{Width: 100, Height: 80}, kind)
		c.View().SetAutomationID("dashboard." + id).SetAutomationName(title)
		card.AddArrangedSubview(c)
		card.SetRowWeight(0, 0)
		grid.AddArrangedSubview(card)
		return c
	}
	both := []*chart.UIChart{
		newChart("bars", "Upload and download", chart.Bar),
		newChart("lines", "Trend", chart.Line),
	}
	area := newChart("area", "Upload", chart.Area)
	share := newChart("share", "Download by app", chart.Donut)
	share.SetCategories([]string{"Browser", "Video", "Backup", "Other"})
	share.SetSeries(chart.Series{Name: "Share", Values: []float64{42, 31, 18, 9}})
	parent.AddSubview(grid)

	show := func(p period) {
		for _, c := range both {
			c.SetCategories(p.labels)
			c.SetSeries(chart.Series{Name: "Upload", Values: p.upload}, chart.Series{Name: "Download", Values: p.download})
		}
		area.SetCategories(p.labels)
		area.SetSeries(chart.Series{Name: "Upload", Values: p.upload})
	}
	picker := segmentedcontrol.NewUISegmentedControl(&foundation.Rect{X: 444, Y: 20, Width: 240, Height: 32})
	picker.View().SetAutomationID("dashboard.period").SetAutomationName("Period")
	names := make([]string, len(periods))
	for i, p := range periods {
		names[i] = p.name
	}
	picker.SetOptions(names)
	picker.OnSelectionChanged(func(index int, _ string) { show(periods[index]) })
	picker.SetSelectedIndex(1)
	show(periods[1])
	parent.AddSubview(picker)
	return nil
}
