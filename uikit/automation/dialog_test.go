//go:build !release

package automation

import (
	"slices"
	"testing"
	"time"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/dialog"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func TestMain(m *testing.M) { guitest.Main(m) }

// A click that opens a dialog blocks. A client must still be able to see the
// dialog and answer it.
func TestDialogOpenedByClickCanBeAnswered(t *testing.T) { guitest.Run(t, testDialog) }

func testDialog(t *testing.T) {
	fltk_bridge.Lock()
	defer fltk_bridge.Unlock()
	t.Setenv("FLTK2GO_AUTOMATION_DEBUG", "1")
	answer := -1
	v := (&view.UIView{}).SetAutomationID("demo.ask").OnAutomationClick(func() error {
		answer = dialog.TitledChoice("Unsaved", "Save?", "Cancel", "Save")
		return nil
	})
	defer v.SetAutomationID("")
	server, err := StartDebugServer(Config{ActionTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	timeout := fltk_bridge.StartTimeout(10, func() {
		t.Error("timed out answering the modal dialog")
		fltk_bridge.CloseModal()
	})
	defer fltk_bridge.RemoveTimeout(timeout)
	client := make(chan string, 1)
	go func() {
		problem := func() string {
			ctx := t.Context()
			if err := server.answerDialog(ctx, "Save"); err != errNoDialog {
				return "without a dialog: " + errorText(err)
			}
			if _, err := runOnUIThread(ctx, server, func() (struct{}, error) {
				return struct{}{}, view.AutomationClick("demo.ask")
			}); err != errActionBlocking {
				return "click: " + errorText(err)
			}
			snapshot, err := server.snapshot(ctx)
			if err != nil || snapshot.Dialog == nil {
				return "the snapshot shows no dialog: " + errorText(err)
			}
			if snapshot.Dialog.Title != "Unsaved" || !slices.Contains(snapshot.Dialog.Buttons, "Save") {
				return "unexpected dialog in the snapshot"
			}
			if err := server.answerDialog(ctx, "Maybe"); err != errDialogButton {
				return "unknown button: " + errorText(err)
			}
			return errorText(server.answerDialog(ctx, "Save"))
		}()
		if problem != "" {
			fltk_bridge.Awake(func() { fltk_bridge.CloseModal() })
		}
		client <- problem
	}()
	for end := time.Now().Add(12 * time.Second); time.Now().Before(end); {
		fltk_bridge.Wait(0.02)
		select {
		case problem := <-client:
			if problem != "" {
				t.Fatal(problem)
			}
			if answer != 1 {
				t.Fatalf("answer = %d, want 1", answer)
			}
			return
		default:
		}
	}
	t.Fatal("timed out")
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
