// Package uikit_generator 把界面声明文档翻译成调用 uikit 的 Go 源码。
//
// 翻译只发生在构建期。生成的代码与手写的 uikit 调用没有区别：没有解释器，
// 没有中间层，也没有反射。
//
// 声明里的数字是 float64，FLTK 收整数，转换只在写出调用的那一行发生，
// 取整固定四舍五入，避免半像素差异表现成"莫名其妙少一像素"。
package uikit_generator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"go/token"
	"sort"
	"strings"
	"unicode"

	"github.com/0xdevelop/fltk2go/uikit_declaration"
)

// Options 是一次生成所需的全部输入。
type Options struct {
	// Document 是 TS 侧产出的声明文档。
	Document uikit_declaration.Document
	// GoPackage 是生成文件的包名。
	GoPackage string
	// SourcePath 写进文件头注释，指明这份代码来自哪个声明文件。
	SourcePath string
}

// widget 是一个控件在生成代码中的全部信息。
type widget struct {
	fieldName  string // 生成结构体里的字段名
	varName    string // 生成函数里的局部变量名
	goType     string // 字段类型
	statements []string
	handler    string // 事件处理函数名，空表示没有
}

// Generate 产出格式化后的 Go 源码。
func Generate(options Options) ([]byte, error) {
	if options.Document.FormatVersion != uikit_declaration.FormatVersion {
		return nil, fmt.Errorf("uikit_generator: declaration format version %d, expected %d",
			options.Document.FormatVersion, uikit_declaration.FormatVersion)
	}
	if options.GoPackage == "" {
		return nil, fmt.Errorf("uikit_generator: empty GoPackage")
	}
	if !token.IsIdentifier(options.GoPackage) || options.GoPackage == "_" {
		return nil, fmt.Errorf("uikit_generator: invalid GoPackage %q", options.GoPackage)
	}

	win := options.Document.Window
	viewName, err := exportedName(win.ID)
	if err != nil {
		return nil, fmt.Errorf("uikit_generator: window id: %w", err)
	}
	switch viewName {
	case "WindowTitle", "WindowWidth", "WindowHeight":
		return nil, fmt.Errorf("uikit_generator: window id %q generates reserved name %q", win.ID, viewName)
	}

	widgets, err := buildWidgets(win.Children, viewName)
	if err != nil {
		return nil, err
	}

	source, err := renderSource(options, viewName, widgets)
	if err != nil {
		return nil, err
	}

	formatted, err := format.Source(source)
	if err != nil {
		return nil, fmt.Errorf("uikit_generator: generated source has invalid Go syntax: %w", err)
	}
	return formatted, nil
}

func buildWidgets(children []uikit_declaration.Node, viewName string) ([]widget, error) {
	seen := make(map[string]struct{}, len(children))
	fields := make(map[string]string, len(children))
	variables := make(map[string]string, len(children))
	widgets := make([]widget, 0, len(children))

	for _, child := range children {
		if child.ID == "" {
			return nil, fmt.Errorf("uikit_generator: %s node has empty id", child.Kind)
		}
		if _, duplicate := seen[child.ID]; duplicate {
			return nil, fmt.Errorf("uikit_generator: duplicate id %q", child.ID)
		}
		seen[child.ID] = struct{}{}

		w, err := buildWidget(child)
		if err != nil {
			return nil, err
		}
		if previous, duplicate := fields[w.fieldName]; duplicate {
			return nil, fmt.Errorf("uikit_generator: node id %q conflicts with %q at Go field %q", child.ID, previous, w.fieldName)
		}
		if previous, duplicate := variables[w.varName]; duplicate {
			return nil, fmt.Errorf("uikit_generator: node id %q conflicts with %q at Go variable %q", child.ID, previous, w.varName)
		}
		if w.varName == viewName || w.varName == viewName+"Handlers" {
			return nil, fmt.Errorf("uikit_generator: node id %q conflicts with window type name %q", child.ID, w.varName)
		}
		fields[w.fieldName] = child.ID
		variables[w.varName] = child.ID
		widgets = append(widgets, w)
	}

	return widgets, nil
}

func buildWidget(node uikit_declaration.Node) (widget, error) {
	fieldName, err := exportedName(node.ID)
	if err != nil {
		return widget{}, fmt.Errorf("uikit_generator: node id %q: %w", node.ID, err)
	}
	varName := unexportedName(fieldName)
	if !token.IsIdentifier(varName) {
		return widget{}, fmt.Errorf("uikit_generator: node id %q generates reserved Go variable %q", node.ID, varName)
	}
	switch varName {
	case "parent", "handlers", "foundation", "view", "label", "button", "uint":
		return widget{}, fmt.Errorf("uikit_generator: node id %q generates reserved Go variable %q", node.ID, varName)
	}

	switch node.Kind {
	case uikit_declaration.KindLabel:
		var props uikit_declaration.LabelProps
		if err := decodeProps(node, &props); err != nil {
			return widget{}, err
		}
		return buildLabel(node, fieldName, varName, props), nil

	case uikit_declaration.KindButton:
		var props uikit_declaration.ButtonProps
		if err := decodeProps(node, &props); err != nil {
			return widget{}, err
		}
		return buildButton(node, fieldName, varName, props)

	default:
		return widget{}, fmt.Errorf("uikit_generator: unsupported kind %q (supported: %s, %s)",
			node.Kind, uikit_declaration.KindLabel, uikit_declaration.KindButton)
	}
}

func buildLabel(node uikit_declaration.Node, fieldName, varName string, props uikit_declaration.LabelProps) widget {
	w := widget{fieldName: fieldName, varName: varName, goType: "*label.UILabel"}

	w.statements = append(w.statements, fmt.Sprintf("%s := label.NewUILabel(%s, %s)",
		varName, renderRect(props.Frame), quote(props.Text)))
	w.statements = append(w.statements, fmt.Sprintf("%s.View().SetAutomationID(%s)", varName, quote(node.ID)))

	if props.FontSize != nil {
		w.statements = append(w.statements, fmt.Sprintf("%s.SetFontSize(%d)", varName, roundToInt(*props.FontSize)))
	}
	if props.TextColor != nil {
		w.statements = append(w.statements, fmt.Sprintf("%s.SetTextColor(%s)", varName, renderColor(*props.TextColor)))
	}

	return w
}

func buildButton(node uikit_declaration.Node, fieldName, varName string, props uikit_declaration.ButtonProps) (widget, error) {
	w := widget{fieldName: fieldName, varName: varName, goType: "*button.UIButton"}

	w.statements = append(w.statements, fmt.Sprintf("%s := button.NewUIButton(%s, %s)",
		varName, renderRect(props.Frame), quote(props.Title)))
	w.statements = append(w.statements, fmt.Sprintf("%s.View().SetAutomationID(%s)", varName, quote(node.ID)))

	if props.BackgroundColor != nil {
		w.statements = append(w.statements, fmt.Sprintf("%s.SetBackgroundColor(%s)", varName, renderColor(*props.BackgroundColor)))
	}

	if props.OnTap != "" {
		handler, err := exportedName(props.OnTap)
		if err != nil {
			return widget{}, fmt.Errorf("uikit_generator: node %q onTap: %w", node.ID, err)
		}
		if handler != props.OnTap {
			return widget{}, fmt.Errorf("uikit_generator: node %q onTap %q must be a Go exported identifier, e.g. %q",
				node.ID, props.OnTap, handler)
		}
		w.handler = handler
		w.statements = append(w.statements, fmt.Sprintf("%s.OnTouchUpInside(handlers.%s)", varName, handler))
	}

	return w, nil
}

func decodeProps(node uikit_declaration.Node, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(node.Props))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("uikit_generator: node %q (%s): %w", node.ID, node.Kind, err)
	}
	return nil
}

func renderSource(options Options, viewName string, widgets []widget) ([]byte, error) {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "// Code generated by fltk2go uikit_generator from %s. DO NOT EDIT.\n\n", options.SourcePath)
	fmt.Fprintf(&buf, "package %s\n\n", options.GoPackage)

	imports := []string{
		`"github.com/0xdevelop/fltk2go/uikit/view"`,
	}
	if len(widgets) > 0 {
		imports = append(imports, `"github.com/0xdevelop/fltk2go/foundation"`)
	}
	for _, w := range widgets {
		switch w.goType {
		case "*label.UILabel":
			imports = append(imports, `"github.com/0xdevelop/fltk2go/uikit/label"`)
		case "*button.UIButton":
			imports = append(imports, `"github.com/0xdevelop/fltk2go/uikit/button"`)
		}
	}
	imports = dedupeSorted(imports)

	buf.WriteString("import (\n")
	for _, imp := range imports {
		fmt.Fprintf(&buf, "\t%s\n", imp)
	}
	buf.WriteString(")\n\n")

	handlers := collectHandlers(widgets)
	handlerType := viewName + "Handlers"

	fmt.Fprintf(&buf, "// %s 是本界面需要业务实现的事件处理函数。\n", handlerType)
	fmt.Fprintf(&buf, "type %s interface {\n", handlerType)
	for _, h := range handlers {
		fmt.Fprintf(&buf, "\t%s()\n", h)
	}
	buf.WriteString("}\n\n")

	fmt.Fprintf(&buf, "// %s 持有本界面的控件，供业务代码读写。\n", viewName)
	fmt.Fprintf(&buf, "type %s struct {\n", viewName)
	for _, w := range widgets {
		fmt.Fprintf(&buf, "\t%s %s\n", w.fieldName, w.goType)
	}
	buf.WriteString("}\n\n")

	window := options.Document.Window
	fmt.Fprintf(&buf, "// WindowTitle 是声明里写的窗口标题。\n")
	fmt.Fprintf(&buf, "const WindowTitle = %s\n\n", quote(window.Title))
	fmt.Fprintf(&buf, "// WindowWidth 与 WindowHeight 是声明里写的窗口尺寸。\n")
	fmt.Fprintf(&buf, "const (\n\tWindowWidth = %d\n\tWindowHeight = %d\n)\n\n", roundToInt(window.Width), roundToInt(window.Height))

	fmt.Fprintf(&buf, "// Build%s 按声明建立控件并挂到 parent 上。\n", viewName)
	fmt.Fprintf(&buf, "func Build%s(parent *view.UIView, handlers %s) *%s {\n", viewName, handlerType, viewName)

	for _, w := range widgets {
		for _, stmt := range w.statements {
			fmt.Fprintf(&buf, "\t%s\n", stmt)
		}
		fmt.Fprintf(&buf, "\tparent.AddSubview(%s)\n\n", w.varName)
	}

	fmt.Fprintf(&buf, "\treturn &%s{\n", viewName)
	for _, w := range widgets {
		fmt.Fprintf(&buf, "\t\t%s: %s,\n", w.fieldName, w.varName)
	}
	buf.WriteString("\t}\n}\n")

	return buf.Bytes(), nil
}

func collectHandlers(widgets []widget) []string {
	seen := make(map[string]struct{})
	var handlers []string

	for _, w := range widgets {
		if w.handler == "" {
			continue
		}
		if _, exists := seen[w.handler]; exists {
			continue
		}
		seen[w.handler] = struct{}{}
		handlers = append(handlers, w.handler)
	}

	sort.Strings(handlers)
	return handlers
}

// renderRect 把声明里的 float64 坐标落成 FLTK 需要的整数。
func renderRect(frame uikit_declaration.Frame) string {
	return fmt.Sprintf("&foundation.Rect{X: %d, Y: %d, Width: %d, Height: %d}",
		roundToInt(frame.X), roundToInt(frame.Y), roundToInt(frame.Width), roundToInt(frame.Height))
}

// renderColor 把声明里的 0xRRGGBB 转成 uikit 使用的 0xRRGGBB00。
func renderColor(rgb uint32) string {
	return fmt.Sprintf("uint(0x%06X00)", rgb&0xFFFFFF)
}

// roundToInt 四舍五入，不用 Go 默认的截断。
func roundToInt(v float64) int {
	if v < 0 {
		return -int(-v + 0.5)
	}
	return int(v + 0.5)
}

func quote(s string) string {
	return fmt.Sprintf("%q", s)
}

func dedupeSorted(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, v := range values {
		if _, exists := seen[v]; exists {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}

	sort.Strings(result)
	return result
}

// exportedName 把声明里的 id 转成 Go 导出标识符：counter.title -> CounterTitle。
func exportedName(id string) (string, error) {
	var parts []string
	current := strings.Builder{}

	for _, r := range id {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			current.WriteRune(r)
		case r == '.' || r == '_' || r == '-':
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			return "", fmt.Errorf("id %q contains unsupported character %q", id, r)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	if len(parts) == 0 {
		return "", fmt.Errorf("id %q has no usable characters", id)
	}

	var name strings.Builder
	for _, part := range parts {
		runes := []rune(part)
		name.WriteRune(unicode.ToUpper(runes[0]))
		name.WriteString(string(runes[1:]))
	}

	first := []rune(name.String())[0]
	if unicode.IsDigit(first) {
		return "", fmt.Errorf("id %q starts with a digit", id)
	}

	return name.String(), nil
}

func unexportedName(exported string) string {
	runes := []rune(exported)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}
