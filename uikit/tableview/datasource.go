package tableview

// DataSource 提供行数和单元格。
type DataSource interface {
	NumberOfRows(tv *TableView) int
	CellForColumn(tv *TableView, row, col int) *TableViewCell
}

// Delegate 接收选择事件并提供行高。
type Delegate interface {
	DidSelectRow(tv *TableView, row int)
	RowHeight(tv *TableView, row int) int // 返回 0 表示使用默认高度
}
