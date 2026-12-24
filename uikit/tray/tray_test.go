package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/menubar"
)

func TestNewUISystemTrayRejectsInvalidIcon(t *testing.T) {
	if _, err := NewUISystemTray([]byte("not a png")); err != ErrInvalidIcon {
		t.Fatalf("invalid icon error = %v", err)
	}
	if _, err := NewUISystemTray(nil); err != ErrInvalidIcon {
		t.Fatalf("empty icon error = %v", err)
	}
}

func TestUISystemTrayCloseIsIdempotent(t *testing.T) {
	guitest.Run(t, testUISystemTrayCloseIsIdempotent)
}

func testUISystemTrayCloseIsIdempotent(t *testing.T) {
	tray, err := NewUISystemTray(testIconPNG(t))
	if err != nil {
		t.Skipf("system tray unavailable: %v", err)
	}
	if err := tray.SetTooltip("fltk2go"); err != nil {
		tray.Close()
		t.Fatal(err)
	}
	if err := tray.SetMenu([]menubar.MenuItem{{Title: "显示"}, {Title: "-"}}); err != nil {
		tray.Close()
		t.Fatal(err)
	}
	if err := tray.SetIcon([]byte("bad")); err != ErrInvalidIcon {
		tray.Close()
		t.Fatalf("bad icon update = %v", err)
	}
	tray.Close()
	tray.Close()
	if err := tray.SetTooltip("after close"); err != ErrClosed {
		t.Fatalf("tooltip after close = %v", err)
	}
}

func TestInactiveMenuItemsHaveNoCallback(t *testing.T) {
	actions := map[int]func(){}
	items := buildNativeMenu([]menubar.MenuItem{
		{Title: "停用", Flags: fltk_bridge.MENU_INACTIVE, Callback: func() {}},
		{Title: "父项", Flags: fltk_bridge.MENU_INACTIVE, Children: []menubar.MenuItem{
			{Title: "子项", Callback: func() {}},
		}},
		{Title: "可用", Callback: func() {}},
	}, actions, true)
	if len(actions) != 1 {
		t.Fatalf("registered callbacks = %d", len(actions))
	}
	if items[0].enabled || items[1].enabled || items[1].children[0].enabled || !items[2].enabled {
		t.Fatalf("enabled flags = %#v", items)
	}
	if _, ok := actions[items[2].id]; !ok {
		t.Fatal("enabled item lost its callback")
	}
}

func TestReplacedMenuDropsOldActionAndKeepsClick(t *testing.T) {
	oldCalls := 0
	newCalls := 0
	clicks := 0
	tray := &UISystemTray{
		id:      99,
		actions: map[int]func(){7: func() { oldCalls++ }},
		onClick: func() { clicks++ },
	}
	trayMu.Lock()
	trayByID[99] = tray
	trayMu.Unlock()
	defer func() {
		trayMu.Lock()
		delete(trayByID, 99)
		trayMu.Unlock()
	}()

	tray.actions = map[int]func(){8: func() { newCalls++ }}
	dispatchTrayAction(99, 7)
	dispatchTrayAction(99, 8)
	dispatchTrayClick(99)
	if oldCalls != 0 || newCalls != 1 || clicks != 1 {
		t.Fatalf("old=%d new=%d click=%d", oldCalls, newCalls, clicks)
	}
}

func testIconPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 20, G: 120, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
