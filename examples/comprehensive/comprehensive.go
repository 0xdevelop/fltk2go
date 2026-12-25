package comprehensive

import (
	"strconv"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/group"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/tableview"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

type Item struct {
	ID    string
	Name  string
	Value string
}

type ItemDataSource struct {
	items []Item
}

func NewItemDataSource() *ItemDataSource {
	return &ItemDataSource{items: []Item{
		{ID: "1", Name: "Navigation", Value: "Ready"},
		{ID: "2", Name: "Forms", Value: "Validated"},
		{ID: "3", Name: "Buttons", Value: "Interactive"},
		{ID: "4", Name: "Table rows", Value: "Reusable"},
		{ID: "5", Name: "Layout", Value: "Spacious"},
	}}
}

func (ds *ItemDataSource) NumberOfRows(tv *tableview.TableView) int { return len(ds.items) }

func (ds *ItemDataSource) CellForColumn(tv *tableview.TableView, row, col int) *tableview.TableViewCell {
	cell := tv.Dequeue("itemCell")
	if cell == nil {
		cell = tableview.NewCell("itemCell")
	}
	item := ds.items[row]
	cell.SetText([]string{item.ID, item.Name, item.Value}[col])
	return cell
}

type ItemDelegate struct{}

func (d *ItemDelegate) DidSelectRow(tv *tableview.TableView, row int) {
	println("Selected row:", row)
}
func (d *ItemDelegate) RowHeight(tv *tableview.TableView, row int) int { return 32 }

func BuildView(parent *view.UIView) view.Viewable {
	parent.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 760, Height: 32}, "Component gallery", label.StyleFor(label.Title)))

	card := func(y, height int, title, hint string) *group.UIGroup {
		c := group.NewUICard(&foundation.Rect{X: 24, Y: y, Width: 760, Height: height})
		parent.AddSubview(c)
		c.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 48, Y: y + 14, Width: 712, Height: 24}, title, label.StyleFor(label.Heading)))
		c.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 48, Y: y + 38, Width: 712, Height: 20}, hint, label.StyleFor(label.Caption)))
		return c
	}

	buttons := card(72, 124, "Buttons", "One primary action per view. Plain and secondary buttons carry the rest.")
	for i, b := range []*button.UIButton{
		button.NewUIButton(nil, "Primary").SetVariant(button.Primary),
		button.NewUIButton(nil, "Secondary").SetVariant(button.Secondary),
		button.NewUIButton(nil, "Delete").SetVariant(button.Destructive),
		button.NewUIButton(nil, "Plain").SetVariant(button.Plain),
		button.NewUIButtonWithType(nil, "Checkbox", button.CheckboxButton),
		button.NewUIButtonWithType(nil, "Toggle", button.ToggleButton),
	} {
		b.Raw().Resize(48+i*118, 142, 108, 36)
		b.View().SetTooltip("Hover help set with UIView.SetTooltip")
		buttons.AddSubview(b)
	}

	table := card(212, 280, "TableView data source", "Rows come from a DataSource. A Delegate sets their height.")
	tv, err := tableview.New(48, 280, 712, 196)
	if err != nil {
		println("create table:", err.Error())
		return nil
	}
	left := fltk_bridge.ALIGN_LEFT | fltk_bridge.ALIGN_INSIDE | fltk_bridge.ALIGN_CLIP
	tv.AddColumn(tableview.TableColumn{Identifier: "id", Title: "ID", Width: 60})
	tv.AddColumn(tableview.TableColumn{Identifier: "name", Title: "Name", Width: 330, Align: left})
	tv.AddColumn(tableview.TableColumn{Identifier: "value", Title: "Status", Width: 300, Align: left})
	dataSource := NewItemDataSource()
	tv.SetDataSource(dataSource)
	tv.SetDelegate(&ItemDelegate{})
	table.AddSubview(tv)

	action := func(x int, title, tooltip string, variant button.Variant, run func()) {
		b := button.NewUIButton(&foundation.Rect{X: x, Y: 508, Width: 120, Height: 36}, title).SetVariant(variant)
		b.View().SetTooltip(tooltip)
		b.OnTouchUpInside(run)
		parent.AddSubview(b)
	}
	action(24, "Add item", "Add a new table row", button.Primary, func() {
		id := strconv.Itoa(len(dataSource.items) + 1)
		dataSource.items = append(dataSource.items, Item{ID: id, Name: "Item " + id, Value: "New row"})
		tv.ReloadData()
	})
	action(156, "Remove", "Remove the selected table row", button.Destructive, func() {
		if row := tv.GetSelectedRow(); row >= 0 && row < len(dataSource.items) {
			dataSource.items = append(dataSource.items[:row], dataSource.items[row+1:]...)
			tv.ReloadData()
		}
	})
	return nil
}
