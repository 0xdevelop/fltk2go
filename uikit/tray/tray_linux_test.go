//go:build linux

package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

func TestLinuxToolTipSignature(t *testing.T) {
	if got := dbus.SignatureOf(linuxToolTip("tip")).String(); got != "(sa(iiay)ss)" {
		t.Fatalf("ToolTip signature = %s", got)
	}
}

func TestLinuxToolTipAndIconRollback(t *testing.T) {
	connection, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skipf("session bus: %v", err)
	}
	defer connection.Close()

	pixmap := linuxIconPixmap(testIconPNG(t))
	if pixmap == nil {
		t.Fatal("icon pixmap")
	}
	exported, err := prop.Export(connection, statusNotifierPath, linuxStatusProperties(pixmap))
	if err != nil {
		t.Fatal(err)
	}
	tray := &linuxTray{connection: connection, properties: exported, menu: &linuxMenu{revision: 1}}

	if err := tray.setTooltip("第一次"); err != nil {
		t.Fatal(err)
	}
	value, getErr := exported.Get(statusNotifierInterface, "ToolTip")
	if getErr != nil {
		t.Fatal(getErr)
	}
	tip, ok := value.Value().(linuxStatusToolTip)
	if !ok || tip.Title != "第一次" {
		t.Fatalf("ToolTip = %#v", value.Value())
	}

	before, getErr := exported.Get(statusNotifierInterface, "IconPixmap")
	if getErr != nil {
		t.Fatal(getErr)
	}
	oldFrames, ok := before.Value().([]linuxIconFrame)
	if !ok || len(oldFrames) != 1 {
		t.Fatalf("IconPixmap = %#v", before.Value())
	}
	oldBytes := append([]byte(nil), oldFrames[0].Bytes...)

	if err := tray.setMenu([]nativeMenuItem{{id: 1, title: "显示", enabled: true}}); err != nil {
		t.Fatal(err)
	}

	connection.Close()
	if err := tray.setTooltip("断开后"); err == nil {
		t.Fatal("tooltip update after disconnect returned nil")
	}
	kept, getErr := exported.Get(statusNotifierInterface, "ToolTip")
	if getErr != nil {
		t.Fatal(getErr)
	}
	restored, ok := kept.Value().(linuxStatusToolTip)
	if !ok || restored.Title != "第一次" {
		t.Fatalf("tooltip after failed update = %#v", kept.Value())
	}

	if err := tray.setIcon(testIconPNGAlt(t)); err == nil {
		t.Fatal("icon update after disconnect returned nil")
	}
	after, getErr := exported.Get(statusNotifierInterface, "IconPixmap")
	if getErr != nil {
		t.Fatal(getErr)
	}
	frames, ok := after.Value().([]linuxIconFrame)
	if !ok || len(frames) != 1 || !bytes.Equal(frames[0].Bytes, oldBytes) {
		t.Fatal("failed icon update did not restore the previous pixmap")
	}
}

func testIconPNGAlt(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 40, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
