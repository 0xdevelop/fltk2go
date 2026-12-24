package clipboard

import (
	"testing"
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func read(t *testing.T) string {
	t.Helper()
	text, calls := "", 0
	Text(func(got string) { text = got; calls++ })
	for end := time.Now().Add(3 * time.Second); calls == 0 && time.Now().Before(end); {
		fltk_bridge.Wait(0.01)
	}
	if calls != 1 {
		t.Fatalf("Text called back %d times, want 1", calls)
	}
	return text
}

func TestRoundTrip(t *testing.T) { guitest.Run(t, testRoundTrip) }

func testRoundTrip(t *testing.T) {
	// The clipboard belongs to whoever runs the test. Put text back, and leave
	// other contents alone.
	if !HasText() {
		t.Skip("the clipboard holds no text that could be restored")
	}
	original := read(t)
	defer SetText(original)

	const want = "fltk2go 剪贴板\nline 2"
	SetText(want)
	if !HasText() {
		t.Fatal("HasText = false after SetText")
	}
	if got := read(t); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	Text(nil)
}
