package uikit_generator

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xdevelop/fltk2go/uikit_declaration"
)

// 端到端：bun 执行 TS 声明产出文档，生成器把文档翻译成 Go 源码。
// 这条链路是构建期的全部内容，跑通即说明 TS 侧写法与生成代码是对齐的。
func TestGenerateFromTypeScriptDeclaration(t *testing.T) {
	if _, err := exec.LookPath("bun"); err != nil {
		t.Skip("bun not installed")
	}

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	viewPath := filepath.Join(t.TempDir(), "counter_view.ts")
	source := `import { button, label, window } from "` + filepath.Join(repoRoot, "ts_view", "index.ts") + `";

export default window({ id: "counter", title: "Counter", width: 600, height: 400 }, [
  label({ id: "counter.title", x: 20, y: 20, width: 560, height: 40, text: "Clicked 0 count", fontSize: 20, textColor: 0x757575 }),
  button({ id: "counter.increment", x: 20, y: 80, width: 160, height: 44, title: "click", backgroundColor: 0x42a5f5, onTap: "IncrementCounter" }),
]);
`
	if err := os.WriteFile(viewPath, []byte(source), 0644); err != nil {
		t.Fatalf("write view: %v", err)
	}

	cmd := exec.Command("bun", "run", filepath.Join(repoRoot, "ts_view", "emit_declaration.ts"), viewPath)
	cmd.Dir = repoRoot
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("bun emit_declaration: %v", err)
	}

	var document uikit_declaration.Document
	if err := json.Unmarshal(output, &document); err != nil {
		t.Fatalf("decode declaration: %v", err)
	}

	generated, err := Generate(Options{
		Document:   document,
		GoPackage:  "counterview",
		SourcePath: "counter_view.ts",
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// gofmt 会按列对齐，比较前把空白归一化。
	got := normalizeSpace(string(generated))
	for _, want := range []string{
		"package counterview",
		"type CounterHandlers interface {",
		"IncrementCounter()",
		"type Counter struct {",
		"CounterTitle *label.UILabel",
		"CounterIncrement *button.UIButton",
		`label.NewUILabel(&foundation.Rect{X: 20, Y: 20, Width: 560, Height: 40}, "Clicked 0 count")`,
		"counterTitle.SetFontSize(20)",
		"counterTitle.SetTextColor(uint(0x75757500))",
		"counterIncrement.SetBackgroundColor(uint(0x42A5F500))",
		"counterIncrement.OnTouchUpInside(handlers.IncrementCounter)",
		"const WindowTitle = \"Counter\"",
	} {
		if !strings.Contains(got, normalizeSpace(want)) {
			t.Errorf("generated source missing %q\n--- generated ---\n%s", want, generated)
		}
	}
	assertGeneratedCompiles(t, generated)
}

func normalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// 声明里的坐标是 float64，落到 FLTK 必须四舍五入，不能截断。
func TestFrameRoundsInsteadOfTruncating(t *testing.T) {
	document := documentWithLabelFrame(uikit_declaration.Frame{X: 20.6, Y: 19.4, Width: 100.5, Height: 40})

	generated, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	want := "&foundation.Rect{X: 21, Y: 19, Width: 101, Height: 40}"
	if !strings.Contains(string(generated), want) {
		t.Fatalf("generated source missing %q\n%s", want, generated)
	}
	assertGeneratedCompiles(t, generated)
}

func TestDuplicateIDIsRejected(t *testing.T) {
	document := documentWithLabelFrame(uikit_declaration.Frame{})
	document.Window.Children = append(document.Window.Children, document.Window.Children[0])

	_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
	if err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Fatalf("err = %v, want duplicate id error", err)
	}
}

func TestEmptyWindowCompiles(t *testing.T) {
	document := documentWithLabelFrame(uikit_declaration.Frame{})
	document.Window.Children = nil

	generated, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "empty.ts"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	assertGeneratedCompiles(t, generated)
}

func TestNormalizedIDCollisionsAreRejected(t *testing.T) {
	for _, ids := range [][2]string{{"a.b", "a_b"}, {"a-b", "AB"}, {"K", "K"}} {
		t.Run(strings.Join(ids[:], "/"), func(t *testing.T) {
			document := documentWithLabelFrame(uikit_declaration.Frame{})
			first := document.Window.Children[0]
			second := first
			first.ID, second.ID = ids[0], ids[1]
			document.Window.Children = []uikit_declaration.Node{first, second}

			_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
			if err == nil || !strings.Contains(err.Error(), "conflicts") {
				t.Fatalf("err = %v, want generated name conflict", err)
			}
		})
	}
}

func TestReservedNodeNamesAreRejected(t *testing.T) {
	ids := strings.Fields(`parent handlers foundation view label button uint
		break default func interface select case defer go map struct chan else goto package switch
		const fallthrough if range type continue for import return var`)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			document := documentWithLabelFrame(uikit_declaration.Frame{})
			document.Window.Children[0].ID = id

			_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
			if err == nil || !strings.Contains(err.Error(), "reserved") {
				t.Fatalf("err = %v, want reserved name error", err)
			}
		})
	}
}

func TestReservedWindowNamesAreRejected(t *testing.T) {
	for _, id := range []string{"window.title", "window_width", "window-height"} {
		t.Run(id, func(t *testing.T) {
			document := documentWithLabelFrame(uikit_declaration.Frame{})
			document.Window.ID = id

			_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
			if err == nil || !strings.Contains(err.Error(), "reserved") {
				t.Fatalf("err = %v, want reserved window name error", err)
			}
		})
	}
}

func TestWindowTypeShadowingIsRejected(t *testing.T) {
	document := documentWithLabelFrame(uikit_declaration.Frame{})
	document.Window.ID = "中文"
	document.Window.Children[0].ID = "中文"

	_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
	if err == nil || !strings.Contains(err.Error(), "conflicts") {
		t.Fatalf("err = %v, want window type name conflict", err)
	}
}

func TestInvalidGoPackageIsRejected(t *testing.T) {
	for _, name := range []string{"_", "type", "bad-name"} {
		t.Run(name, func(t *testing.T) {
			document := documentWithLabelFrame(uikit_declaration.Frame{})
			_, err := Generate(Options{Document: document, GoPackage: name, SourcePath: "t.ts"})
			if err == nil || !strings.Contains(err.Error(), "GoPackage") {
				t.Fatalf("err = %v, want invalid GoPackage error", err)
			}
		})
	}
}

func TestUnsupportedKindIsRejected(t *testing.T) {
	document := documentWithLabelFrame(uikit_declaration.Frame{})
	document.Window.Children[0].Kind = "slider"

	_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
	if err == nil || !strings.Contains(err.Error(), "unsupported kind") {
		t.Fatalf("err = %v, want unsupported kind error", err)
	}
}

// 声明里出现生成器不认识的属性必须当场失败，不能悄悄忽略。
func TestUnknownPropertyIsRejected(t *testing.T) {
	document := documentWithLabelFrame(uikit_declaration.Frame{})
	document.Window.Children[0].Props = json.RawMessage(`{"frame":{"x":0,"y":0,"width":1,"height":1},"text":"t","shadowRadius":4}`)

	_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
	if err == nil || !strings.Contains(err.Error(), "shadowRadius") {
		t.Fatalf("err = %v, want unknown field error", err)
	}
}

func TestHandlerNameMustBeExportedIdentifier(t *testing.T) {
	document := uikit_declaration.Document{
		FormatVersion: uikit_declaration.FormatVersion,
		Window: uikit_declaration.Window{
			ID: "w", Title: "t", Width: 100, Height: 100,
			Children: []uikit_declaration.Node{{
				Kind:  uikit_declaration.KindButton,
				ID:    "ok",
				Props: json.RawMessage(`{"frame":{"x":0,"y":0,"width":1,"height":1},"title":"ok","onTap":"increment counter"}`),
			}},
		},
	}

	_, err := Generate(Options{Document: document, GoPackage: "p", SourcePath: "t.ts"})
	if err == nil || !strings.Contains(err.Error(), "onTap") {
		t.Fatalf("err = %v, want onTap identifier error", err)
	}
}

func documentWithLabelFrame(frame uikit_declaration.Frame) uikit_declaration.Document {
	props, err := json.Marshal(uikit_declaration.LabelProps{Frame: frame, Text: "text"})
	if err != nil {
		panic(err)
	}

	return uikit_declaration.Document{
		FormatVersion: uikit_declaration.FormatVersion,
		Window: uikit_declaration.Window{
			ID: "sample", Title: "sample", Width: 100, Height: 100,
			Children: []uikit_declaration.Node{{
				Kind:  uikit_declaration.KindLabel,
				ID:    "sample.title",
				Props: props,
			}},
		},
	}
}

func assertGeneratedCompiles(t *testing.T, generated []byte) {
	t.Helper()

	sourcePath := filepath.Join(t.TempDir(), "generated.go")
	if err := os.WriteFile(sourcePath, generated, 0644); err != nil {
		t.Fatalf("write generated source: %v", err)
	}
	cmd := exec.Command("go", "test", "-run=^$", sourcePath)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile generated source: %v\n%s\n%s", err, output, generated)
	}
}
