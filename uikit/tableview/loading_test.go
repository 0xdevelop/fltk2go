package tableview

import (
	"testing"
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestMain(m *testing.M) { guitest.Main(m) }

type countSource int

func (n *countSource) NumberOfRows(*TableView) int { return int(*n) }
func (n *countSource) CellForColumn(tv *TableView, row, col int) *TableViewCell {
	return tv.Dequeue("cell")
}

type heightDelegate func(row int) int

func (heightDelegate) DidSelectRow(*TableView, int)          {}
func (d heightDelegate) RowHeight(_ *TableView, row int) int { return d(row) }

func newTable(t *testing.T, rows int) (*TableView, *bridgeTableImpl, *countSource) {
	t.Helper()
	tv, err := New(0, 0, 300, 400)
	if err != nil {
		t.Fatal(err)
	}
	bt := tv.Raw().(*bridgeTableImpl)
	t.Cleanup(bt.table.Destroy)
	source := countSource(rows)
	tv.SetDataSource(&source)
	return tv, bt, &source
}

func wantHeights(t *testing.T, bt *bridgeTableImpl, want ...int) {
	t.Helper()
	if got := bt.table.RowCount(); got != len(want) {
		t.Fatalf("rows = %d, want %d", got, len(want))
	}
	for row, height := range want {
		_, _, _, h, err := bt.table.FindCell(fltk_bridge.ContextCell, row, 0)
		if err != nil {
			t.Fatal(err)
		}
		if h != height {
			t.Errorf("row %d height = %d, want %d", row, h, height)
		}
	}
}

func TestSetDataSourceLoadsRows(t *testing.T) { guitest.Run(t, testSetDataSourceLoadsRows) }

func testSetDataSourceLoadsRows(t *testing.T) {
	tv, bt, _ := newTable(t, 3)
	wantHeights(t, bt, nativeRowHeight, nativeRowHeight, nativeRowHeight)
	tv.SetDataSource(nil)
	wantHeights(t, bt)
}

func TestRowHeights(t *testing.T) { guitest.Run(t, testRowHeights) }

func testRowHeights(t *testing.T) {
	tv, bt, source := newTable(t, 3)
	tv.SelectRow(2)
	tv.SetDefaultRowHeight(32)
	wantHeights(t, bt, 32, 32, 32)
	if !bt.table.IsRowSelected(2) || bt.table.IsRowSelected(0) {
		t.Fatal("the native selection changed with the row height")
	}

	tv.SetDelegate(heightDelegate(func(row int) int { return row * 40 }))
	wantHeights(t, bt, 32, 40, 80)

	// Heights must survive an empty table, where FLTK forgets them.
	tv.SetDelegate(nil)
	*source = 0
	tv.ReloadData()
	*source = 2
	tv.ReloadData()
	wantHeights(t, bt, 32, 32)
}

func TestUniformHeightsAreFastForLargeTables(t *testing.T) { guitest.Run(t, testLargeTable) }

func testLargeTable(t *testing.T) {
	tv, bt, _ := newTable(t, 100_000)
	start := time.Now()
	tv.SetDefaultRowHeight(40)
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("changing the height of 100000 rows took %v", took)
	}
	if _, _, _, h, _ := bt.table.FindCell(fltk_bridge.ContextCell, 99_999, 0); h != 40 {
		t.Fatalf("last row height = %d, want 40", h)
	}
}

func TestInsertAndDeleteReachTheLastRow(t *testing.T) { guitest.Run(t, testInsertDelete) }

func testInsertDelete(t *testing.T) {
	_, bt, _ := newTable(t, 2)
	bt.InsertRow(2)
	if got := bt.table.RowCount(); got != 3 {
		t.Fatalf("rows after appending = %d, want 3", got)
	}
	bt.DeleteRow(2)
	bt.DeleteRow(2)
	if got := bt.table.RowCount(); got != 2 {
		t.Fatalf("rows after deleting the last row = %d, want 2", got)
	}
}
