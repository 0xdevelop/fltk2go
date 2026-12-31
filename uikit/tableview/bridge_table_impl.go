package tableview

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/theme"
)

// bridgeTableImpl 用 fltk_bridge.TableRow 实现 BridgeTable。
type bridgeTableImpl struct {
	table           *fltk_bridge.TableRow
	drawCellHandler func(ctx fltk_bridge.TableContext, row, col int, x, y, w, h int)
	eventHandler    func(TableInteraction) bool
	// uniformHeight is the height shared by all rows, or 0 when they differ.
	uniformHeight int
}

// nativeRowHeight is the height FLTK gives the first row of an empty table.
// Later rows take the height of the row before them.
const nativeRowHeight = 25

// newBridgeTableImpl 创建带列头的单列表格。
func newBridgeTableImpl(x, y, w, h int) *bridgeTableImpl {
	table := fltk_bridge.NewTableRow(x, y, w, h)

	table.SetColumnCount(1)
	table.SetColumnWidthAll(w)
	table.EnableColumnHeaders()
	table.SetColumnHeaderHeight(30)
	table.SetColor(fltk_bridge.Color(theme.Or(theme.Field, 0xFFFFFF00)))

	bt := &bridgeTableImpl{
		table:         table,
		uniformHeight: nativeRowHeight,
	}

	table.SetDrawCellCallback(func(context fltk_bridge.TableContext, row, col, x, y, w, h int) {
		if bt.drawCellHandler != nil {
			bt.drawCellHandler(context, row, col, x, y, w, h)
		}
	})

	table.SetCallback(func() {
		if bt.eventHandler != nil {
			bt.eventHandler(TableInteraction{
				Context: table.CallbackContext(),
				Event:   fltk_bridge.EventType(),
				Row:     table.CallbackRow(),
				Column:  table.CallbackColumn(),
				Clicks:  fltk_bridge.EventClicks(),
				Button:  fltk_bridge.EventButton(),
			})
		}
	})

	return bt
}

// SetRows 设置表格行数
func (bt *bridgeTableImpl) SetRows(rows int) {
	bt.table.SetRowCount(rows)
	if rows == 0 {
		bt.uniformHeight = nativeRowHeight
	}
}

// SetRowHeights 设置每一行的高度。行高一致时只改首行，避免大表变慢。
func (bt *bridgeTableImpl) SetRowHeights(height func(row int) int) {
	rows := bt.table.RowCount()
	if rows == 0 {
		return
	}
	heights := make([]int, rows)
	uniform := true
	for row := range heights {
		heights[row] = height(row)
		uniform = uniform && heights[row] == heights[0]
	}
	if !uniform {
		bt.uniformHeight = 0
		for row, h := range heights {
			bt.table.SetRowHeight(row, h)
		}
		return
	}
	if bt.uniformHeight == heights[0] {
		return
	}
	bt.uniformHeight = heights[0]
	var selected []int
	for row := range heights {
		if bt.table.IsRowSelected(row) {
			selected = append(selected, row)
		}
	}
	top := bt.table.TopRow()
	bt.table.SetRowCount(1)
	bt.table.SetRowHeight(0, heights[0])
	bt.table.SetRowCount(rows)
	bt.table.SetTopRow(top)
	for _, row := range selected {
		bt.SelectRow(row)
	}
}

// Redraw 重绘表格
func (bt *bridgeTableImpl) Redraw() {
	bt.table.Redraw()
}

// SetDrawCellHandler 设置绘制单元格的回调函数
func (bt *bridgeTableImpl) SetDrawCellHandler(fn func(ctx fltk_bridge.TableContext, row, col int, x, y, w, h int)) {
	bt.drawCellHandler = fn
}

func (bt *bridgeTableImpl) SetColumnCount(cols int) {
	bt.table.SetColumnCount(cols)
}

func (bt *bridgeTableImpl) SetColumnWidth(col, width int) {
	bt.table.SetColumnWidth(col, width)
}

func (bt *bridgeTableImpl) AllowColumnResizing() {
	bt.table.AllowColumnResizing()
}

func (bt *bridgeTableImpl) EnableColumnHeaders() {
	bt.table.EnableColumnHeaders()
}

func (bt *bridgeTableImpl) SetColumnHeaderHeight(h int) {
	bt.table.SetColumnHeaderHeight(h)
}

func (bt *bridgeTableImpl) SetBackgroundColor(color fltk_bridge.Color) {
	if bt != nil && bt.table != nil {
		bt.table.SetColor(color)
	}
}

func (bt *bridgeTableImpl) ViewportHeight() int {
	if bt == nil || bt.table == nil {
		return 0
	}
	return bt.table.H()
}

// SetEventHandler 设置处理事件的回调函数
func (bt *bridgeTableImpl) SetEventHandler(fn func(TableInteraction) bool) {
	bt.eventHandler = fn
}

// Widget 返回底层的 FLTK Widget
func (bt *bridgeTableImpl) Widget() fltk_bridge.Widget {
	return bt.table
}

// ScrollToRow scrolls a zero-based data row to the top of the viewport.
func (bt *bridgeTableImpl) ScrollToRow(row int) {
	bt.table.SetTopRow(nativeTopRowForDataRow(row))
}

func nativeTopRowForDataRow(row int) int {
	return max(0, row)
}

func (bt *bridgeTableImpl) TakeFocus() bool {
	return bt != nil && bt.table != nil && bt.table.TakeFocus() != 0
}

// InsertRow 增加一行，row 超出范围时不生效。
func (bt *bridgeTableImpl) InsertRow(row int) {
	currentRows := bt.table.RowCount()
	if row >= 0 && row <= currentRows {
		bt.SetRows(currentRows + 1)
	}
}

// DeleteRow 减少一行，row 超出范围时不生效。
func (bt *bridgeTableImpl) DeleteRow(row int) {
	currentRows := bt.table.RowCount()
	if row >= 0 && row < currentRows {
		bt.SetRows(currentRows - 1)
	}
}

// SelectRow selects a zero-based data row.
func (bt *bridgeTableImpl) SelectRow(row int) {
	bt.table.SelectRow(row, fltk_bridge.Select)
}

// GetSelectedRow returns the selected zero-based data row, or -1 when empty.
func (bt *bridgeTableImpl) GetSelectedRow() int {
	top, _, _, _ := bt.table.Selection()
	return normalizeSelectedRow(top)
}

func normalizeSelectedRow(top int) int {
	if top < 0 {
		return -1
	}
	return top
}
