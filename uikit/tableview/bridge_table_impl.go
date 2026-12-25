package tableview

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/theme"
)

// bridgeTableImpl 实现了 BridgeTable 接口，使用 fltk_bridge.TableRow 作为底层实现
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

// newBridgeTableImpl 创建一个新的 bridgeTableImpl 实例
func newBridgeTableImpl(x, y, w, h int) *bridgeTableImpl {
	// 创建 FLTK TableRow 实例
	table := fltk_bridge.NewTableRow(x, y, w, h)

	// 设置初始属性
	table.SetColumnCount(1)                                              // 默认1列，可根据需要调整
	table.SetColumnWidthAll(w)                                           // 单列默认占满可用宽度，避免示例行挤在左侧
	table.EnableColumnHeaders()                                          // 启用列头
	table.SetColumnHeaderHeight(30)                                      // 列头高度
	table.SetColor(fltk_bridge.Color(theme.Or(theme.Field, 0xFFFFFF00))) // 白色背景

	// 创建 bridgeTableImpl 实例
	bt := &bridgeTableImpl{
		table:         table,
		uniformHeight: nativeRowHeight,
	}

	// 设置 FLTK TableRow 的绘制回调
	table.SetDrawCellCallback(func(context fltk_bridge.TableContext, row, col, x, y, w, h int) {
		if bt.drawCellHandler != nil {
			bt.drawCellHandler(context, row, col, x, y, w, h)
		}
	})

	// 设置 FLTK TableRow 的事件回调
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

// SetRowHeights 设置每一行的高度。FLTK 每改一行就重新计算整张表，行高一致时
// 只改首行，其余行在重新增加行数时沿用，避免大表变慢。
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

// ScrollToRow scrolls a zero-based data row to the top of the viewport. FLTK's
// column header is a separate context and does not offset its row coordinates.
func (bt *bridgeTableImpl) ScrollToRow(row int) {
	bt.table.SetTopRow(nativeTopRowForDataRow(row))
}

func nativeTopRowForDataRow(row int) int {
	return max(0, row)
}

func (bt *bridgeTableImpl) TakeFocus() bool {
	return bt != nil && bt.table != nil && bt.table.TakeFocus() != 0
}

// InsertRow 插入一行
func (bt *bridgeTableImpl) InsertRow(row int) {
	// 插入一行的逻辑
	// 注意：TableRow 没有直接的插入行方法，需要重新设置行数
	// 实际应用中可能需要更复杂的逻辑来保存和恢复数据
	// 列头不计入 RowCount
	currentRows := bt.table.RowCount()
	if row >= 0 && row <= currentRows {
		bt.SetRows(currentRows + 1)
	}
}

// DeleteRow 删除一行
func (bt *bridgeTableImpl) DeleteRow(row int) {
	// 删除一行的逻辑
	// 注意：TableRow 没有直接的删除行方法，需要重新设置行数
	// 实际应用中可能需要更复杂的逻辑来保存和恢复数据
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
// Column headers are a separate drawing context and do not offset FLTK row
// selection geometry.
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
