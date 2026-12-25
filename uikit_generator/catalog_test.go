package uikit_generator

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xdevelop/fltk2go/uikit_catalog"
	"github.com/0xdevelop/fltk2go/uikit_declaration"
)

var sampleValues = map[uikit_catalog.ValueType]any{
	uikit_catalog.ValueNumber:     0.5,
	uikit_catalog.ValuePixel:      12.4,
	uikit_catalog.ValueColor:      0x336699,
	uikit_catalog.ValueString:     "a \"quoted\" 文本",
	uikit_catalog.ValueBool:       true,
	uikit_catalog.ValueStringList: []string{"km/h", "m/s"},
	uikit_catalog.ValueIndex:      1,
}

func sampleNode(t *testing.T, control uikit_catalog.Control, id string, extra map[string]any) uikit_declaration.Node {
	t.Helper()
	props := map[string]any{"frame": uikit_declaration.Frame{X: 1, Y: 2, Width: 100, Height: 30}}
	for _, prop := range control.Props {
		if prop.Type == uikit_catalog.ValueEnum {
			props[prop.Name] = prop.Choices[0].Name
			continue
		}
		value, ok := sampleValues[prop.Type]
		if !ok {
			t.Fatalf("no sample for value type %q", prop.Type)
		}
		props[prop.Name] = value
	}
	for _, event := range control.Events {
		props[event.Name] = "Handle" + control.GoType + event.Method
	}
	for name, value := range extra {
		if value == nil {
			delete(props, name)
			continue
		}
		props[name] = value
	}
	raw, err := json.Marshal(props)
	if err != nil {
		t.Fatal(err)
	}
	return uikit_declaration.Node{Kind: uikit_declaration.Kind(control.Kind), ID: id, Props: raw}
}

func generateNodes(nodes ...uikit_declaration.Node) ([]byte, error) {
	return Generate(Options{
		GoPackage: "p", SourcePath: "t.ts",
		Document: uikit_declaration.Document{
			FormatVersion: uikit_declaration.FormatVersion,
			Window:        uikit_declaration.Window{ID: "sample", Title: "t", Width: 100, Height: 100, Children: nodes},
		},
	})
}

// 目录里的每个控件，带上全部属性和事件，生成的代码都必须能编译。
func TestEveryCatalogControlCompiles(t *testing.T) {
	var nodes []uikit_declaration.Node
	for _, control := range uikit_catalog.Controls {
		node := sampleNode(t, control, "sample."+control.Kind, nil)
		if control.Container {
			label, _ := uikit_catalog.Lookup("label")
			node.Children = []uikit_declaration.Node{sampleNode(t, label, "child."+control.Kind, nil)}
		}
		nodes = append(nodes, node)
		for _, prop := range control.Props {
			for _, choice := range prop.Choices {
				id := "choice." + control.Kind + "." + prop.Name + "." + choice.Name
				nodes = append(nodes, sampleNode(t, control, id, map[string]any{prop.Name: choice.Name}))
			}
		}
	}
	generated, err := generateNodes(nodes...)
	if err != nil {
		t.Fatal(err)
	}
	source := normalizeSpace(string(generated))
	for _, want := range []string{
		"HandleUIDropdownOnSelectionChanged(index int, option string)",
		"sampleStackView.AddArrangedSubview(childStackView)",
		"sampleGroup.AddSubview(childGroup)",
		"parent.AddSubview(sampleGroup)",
		`switchview "github.com/0xdevelop/fltk2go/uikit/switch"`,
		`[]string{"km/h", "m/s"}`,
	} {
		if !strings.Contains(source, want) {
			t.Errorf("missing %q", want)
		}
	}
	assertGeneratedCompiles(t, generated)
}

func TestInvalidPropertiesAreRejected(t *testing.T) {
	for _, test := range []struct {
		name, kind string
		extra      map[string]any
		want       string
	}{
		{"missing required", "label", map[string]any{"text": nil}, `missing required property "text"`},
		{"missing frame", "label", map[string]any{"frame": nil}, `missing required property "frame"`},
		{"null", "slider", map[string]any{"value": json.RawMessage("null")}, `"value" has no value`},
		{"wrong type", "checkbox", map[string]any{"checked": "yes"}, "checked"},
		{"fractional index", "dropdown", map[string]any{"selectedIndex": 1.5}, "not an integer"},
		{"unknown choice", "label", map[string]any{"alignment": "middle"}, `"middle" is not one of`},
		{"color with alpha", "label", map[string]any{"textColor": 0x11223344}, "not a color"},
	} {
		t.Run(test.name, func(t *testing.T) {
			control, _ := uikit_catalog.Lookup(test.kind)
			_, err := generateNodes(sampleNode(t, control, "sample.node", test.extra))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestChildrenNeedContainer(t *testing.T) {
	label, _ := uikit_catalog.Lookup("label")
	node := sampleNode(t, label, "outer", nil)
	node.Children = []uikit_declaration.Node{sampleNode(t, label, "inner", nil)}
	if _, err := generateNodes(node); err == nil || !strings.Contains(err.Error(), "cannot have children") {
		t.Fatalf("err = %v", err)
	}
}

func TestHandlerSignatureConflictIsRejected(t *testing.T) {
	button, _ := uikit_catalog.Lookup("button")
	slider, _ := uikit_catalog.Lookup("slider")
	_, err := generateNodes(
		sampleNode(t, button, "a", map[string]any{"onTap": "Changed"}),
		sampleNode(t, slider, "b", map[string]any{"onChange": "Changed"}))
	if err == nil || !strings.Contains(err.Error(), "is also used as") {
		t.Fatalf("err = %v", err)
	}
}

func TestDeclarationLibraryIsUpToDate(t *testing.T) {
	got, err := os.ReadFile(filepath.Join("..", "ts_view", "controls.ts"))
	if err != nil {
		t.Fatal(err)
	}
	// Windows 检出时可能带 CRLF。
	if strings.ReplaceAll(string(got), "\r\n", "\n") != uikit_catalog.EmitDeclarationModule() {
		t.Fatal("ts_view/controls.ts is stale: run go generate ./ts_view")
	}
}

// 通过命令行从 TS 一直走到能编译的 Go 源码。
func TestCommandGeneratesFromTypeScript(t *testing.T) {
	if _, err := exec.LookPath("bun"); err != nil {
		t.Skip("bun not installed")
	}
	directory := t.TempDir()
	command := func(args ...string) {
		t.Helper()
		cmd := exec.Command("go", append([]string{"run", "../cmd/uikit_generate"}, args...)...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, output)
		}
	}
	command("-install", filepath.Join(directory, "fltk2go"))
	view := filepath.Join(directory, "view.ts")
	source := `import { group, slider, window } from "./fltk2go/index.ts";
export default window({ id: "w", title: "T", width: 300, height: 200 }, [
  group({ id: "box", x: 0, y: 0, width: 300, height: 200 }, [
    slider({ id: "volume", x: 10, y: 10, width: 200, height: 24, value: 0.5, onChange: "VolumeChanged" }),
  ]),
]);
`
	if err := os.WriteFile(view, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(directory, "view.go")
	command("-package", "ui", "-out", out, view)
	generated, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "VolumeChanged(value float64)") {
		t.Fatalf("handler missing:\n%s", generated)
	}
	assertGeneratedCompiles(t, generated)
}
