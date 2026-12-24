package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

const (
	paneX = 500
	paneY = 44
	paneW = 700
	paneH = 656
)

var guiResults = map[string]error{}

func init() { runtime.LockOSThread() }

// GUI 检查必须在主线程执行，因此在 TestMain 里完成，测试只读取结果。
func TestMain(m *testing.M) {
	win := fltk_bridge.NewWindow(paneX+paneW, paneY+paneH, "preview test")
	pane := newPreviewPane(paneX, paneY, paneW, paneH)
	pane.view.SetAutomationID("examples.preview")
	win.End()

	// 连续两轮，覆盖切走后再切回来的情况。
	for round := 0; round < 2; round++ {
		for _, e := range examples {
			pane.show(e.buildFunc)
			fltk_bridge.Check()
			guiResults[e.title] = errors.Join(guiResults[e.title], checkPreview(pane))
		}
	}
	for title, check := range interactions {
		for _, e := range examples {
			if e.title == title {
				pane.show(e.buildFunc)
				guiResults["interact "+title] = check()
			}
		}
	}

	pane.show(nil)
	fltk_bridge.Check()
	if nodes := view.AutomationSnapshot(); len(nodes) != 1 || nodes[0].ID != "examples.preview" {
		guiResults["cleanup"] = fmt.Errorf("automation nodes left after clearing preview: %+v", nodes)
	} else {
		guiResults["cleanup"] = nil
	}
	if got := pane.scroll.ChildCount(); got > 3 {
		guiResults["cleanup"] = errors.Join(guiResults["cleanup"], fmt.Errorf("scroll keeps %d children", got))
	}
	win.Destroy()
	os.Exit(m.Run())
}

func checkPreview(pane *previewPane) error {
	children := pane.content.Children()
	if len(children) == 0 {
		return errors.New("example added nothing to the preview")
	}
	var errs []error
	for i, child := range children {
		if child.X() < paneX || child.Y() < paneY {
			errs = append(errs, fmt.Errorf("child %d at (%d,%d) is outside the preview", i, child.X(), child.Y()))
		}
	}
	for _, node := range view.AutomationSnapshot() {
		errs = append(errs, checkNode(node))
	}
	return errors.Join(errs...)
}

func checkNode(node view.AutomationNode) error {
	var errs []error
	b := node.Bounds
	// 右键菜单等占位控件没有尺寸，不参与显示。
	if node.Visible && b.Width > 0 && b.Height > 0 && (b.X < paneX || b.Y < paneY) {
		errs = append(errs, fmt.Errorf("%s %q at (%d,%d) is outside the preview", node.Role, node.ID+node.Label, b.X, b.Y))
	}
	for _, child := range node.Children {
		errs = append(errs, checkNode(child))
	}
	return errors.Join(errs...)
}

// interactions 确认新注册的示例在预览里仍可操作。
var interactions = map[string]func() error{
	"TerminalView": func() error {
		return clickAndExpect("terminal.find-oldest", "terminal.search-status", "Found row 001 in scrollback")
	},
	"Closable Tabs": func() error {
		return clickAndExpect("closable-tabs.pin", "closable-tabs.status", "Pinned session-1")
	},
	"Window Shortcuts": func() error {
		if err := view.AutomationSetText("shortcut.search", "prod"); err != nil {
			return err
		}
		search, ok := view.AutomationLookup("shortcut.search")
		if !ok || search.AutomationSnapshot().Text != "prod" {
			return errors.New("search input did not keep the text")
		}
		return nil
	},
}

func clickAndExpect(button, status, want string) error {
	if err := view.AutomationClick(button); err != nil {
		return err
	}
	v, ok := view.AutomationLookup(status)
	if !ok {
		return fmt.Errorf("%s is not registered", status)
	}
	// UILabel.SetText 把文字同步到自动化名称。
	if got := v.AutomationName(); got != want {
		return fmt.Errorf("%s = %q, want %q", status, got, want)
	}
	return nil
}

func TestExamplesRenderInsidePreview(t *testing.T) {
	for _, e := range examples {
		t.Run(e.title, func(t *testing.T) {
			if err := guiResults[e.title]; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRegisteredExamplesStayInteractive(t *testing.T) {
	for title := range interactions {
		t.Run(title, func(t *testing.T) {
			err, ran := guiResults["interact "+title]
			if !ran {
				t.Fatal("example is not registered in the launcher")
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSwitchingExamplesReleasesPreviousPreview(t *testing.T) {
	if err := guiResults["cleanup"]; err != nil {
		t.Fatal(err)
	}
}

// 每个示例目录都要能从聚合入口进入。
func TestEveryExampleDirectoryIsRegistered(t *testing.T) {
	registered := map[string]bool{}
	for _, e := range examples {
		registered[e.dir] = true
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		dir := "./" + entry.Name()
		if _, err := os.Stat(dir + "/main.go"); err == nil && !registered[dir] {
			t.Errorf("%s is not registered in examples/main.go", dir)
		}
	}
}
