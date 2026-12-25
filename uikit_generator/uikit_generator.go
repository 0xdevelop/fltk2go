// Package uikit_generator 把界面声明文档翻译成调用 uikit 的 Go 源码。
//
// 支持哪些控件、属性和事件，全部由 uikit_catalog 决定，本包不按控件写分支。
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
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/0xdevelop/fltk2go/uikit_catalog"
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
	control    uikit_catalog.Control
	fieldName  string // 生成结构体里的字段名
	varName    string // 生成函数里的局部变量名
	attach     string // 把控件挂到父控件上的调用
	statements []string
	handlers   []handler
}

func (w widget) goType() string {
	return "*" + w.control.GoPackageName + "." + w.control.GoType
}

// handler 是业务要实现的一个事件处理函数。
type handler struct {
	name   string
	params string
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

// builder 收集一个窗口里的全部控件，并保证生成的名字不冲突。
type builder struct {
	viewName  string
	widgets   []widget
	ids       map[string]struct{}
	fields    map[string]string
	variables map[string]string
	handlers  map[string]handler
}

func buildWidgets(children []uikit_declaration.Node, viewName string) ([]widget, error) {
	b := &builder{
		viewName:  viewName,
		ids:       map[string]struct{}{},
		fields:    map[string]string{},
		variables: map[string]string{},
		handlers:  map[string]handler{},
	}
	if err := b.addAll(children, "parent.AddSubview"); err != nil {
		return nil, err
	}

	// 局部变量会遮住同名的包，遮住后续调用就无法编译。
	for _, w := range b.widgets {
		if id, conflict := b.variables[w.control.GoPackageName]; conflict {
			return nil, fmt.Errorf("uikit_generator: node id %q generates reserved Go variable %q", id, w.control.GoPackageName)
		}
	}
	return b.widgets, nil
}

func (b *builder) addAll(nodes []uikit_declaration.Node, addMethod string) error {
	for _, node := range nodes {
		if err := b.add(node, addMethod); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) add(node uikit_declaration.Node, addMethod string) error {
	control, ok := uikit_catalog.Lookup(string(node.Kind))
	if !ok {
		return fmt.Errorf("uikit_generator: unsupported kind %q (supported: %s)", node.Kind, supportedKinds())
	}
	if node.ID == "" {
		return fmt.Errorf("uikit_generator: %s node has empty id", node.Kind)
	}
	if _, duplicate := b.ids[node.ID]; duplicate {
		return fmt.Errorf("uikit_generator: duplicate id %q", node.ID)
	}
	b.ids[node.ID] = struct{}{}
	if len(node.Children) > 0 && !control.Container {
		return fmt.Errorf("uikit_generator: node %q: %s cannot have children", node.ID, node.Kind)
	}

	w, err := buildWidget(control, node)
	if err != nil {
		return err
	}
	if previous, duplicate := b.fields[w.fieldName]; duplicate {
		return fmt.Errorf("uikit_generator: node id %q conflicts with %q at Go field %q", node.ID, previous, w.fieldName)
	}
	if previous, duplicate := b.variables[w.varName]; duplicate {
		return fmt.Errorf("uikit_generator: node id %q conflicts with %q at Go variable %q", node.ID, previous, w.varName)
	}
	if w.varName == b.viewName || w.varName == b.viewName+"Handlers" {
		return fmt.Errorf("uikit_generator: node id %q conflicts with window type name %q", node.ID, w.varName)
	}
	for _, h := range w.handlers {
		if previous, exists := b.handlers[h.name]; exists && previous.params != h.params {
			return fmt.Errorf("uikit_generator: node %q: handler %s(%s) is also used as %s(%s)",
				node.ID, h.name, h.params, previous.name, previous.params)
		}
		b.handlers[h.name] = h
	}
	b.fields[w.fieldName] = node.ID
	b.variables[w.varName] = node.ID
	w.attach = fmt.Sprintf("%s(%s)", addMethod, w.varName)
	b.widgets = append(b.widgets, w)

	return b.addAll(node.Children, w.varName+"."+control.AddChildMethod)
}

func supportedKinds() string {
	kinds := make([]string, len(uikit_catalog.Controls))
	for i, control := range uikit_catalog.Controls {
		kinds[i] = control.Kind
	}
	return strings.Join(kinds, ", ")
}

func buildWidget(control uikit_catalog.Control, node uikit_declaration.Node) (widget, error) {
	fieldName, err := exportedName(node.ID)
	if err != nil {
		return widget{}, fmt.Errorf("uikit_generator: node id %q: %w", node.ID, err)
	}
	varName := unexportedName(fieldName)
	if !token.IsIdentifier(varName) {
		return widget{}, fmt.Errorf("uikit_generator: node id %q generates reserved Go variable %q", node.ID, varName)
	}
	switch varName {
	case "parent", "handlers", "foundation", "view", "label", "button", "uint", "string":
		return widget{}, fmt.Errorf("uikit_generator: node id %q generates reserved Go variable %q", node.ID, varName)
	}

	fail := func(err error) (widget, error) {
		return widget{}, fmt.Errorf("uikit_generator: node %q (%s): %w", node.ID, node.Kind, err)
	}
	props, err := decodeProps(control, node.Props)
	if err != nil {
		return fail(err)
	}

	w := widget{control: control, fieldName: fieldName, varName: varName}
	constructor, consumed, err := renderConstructor(control, props)
	if err != nil {
		return fail(err)
	}
	w.statements = append(w.statements,
		fmt.Sprintf("%s := %s", varName, constructor),
		fmt.Sprintf("%s.View().SetAutomationID(%s)", varName, quote(node.ID)))

	for _, prop := range control.Props {
		raw, set := props[prop.Name]
		if !set || consumed[prop.Name] {
			continue
		}
		value, err := renderProp(prop, raw)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", prop.Name, err))
		}
		w.statements = append(w.statements, fmt.Sprintf("%s.%s(%s)", varName, prop.Setter, value))
	}

	for _, event := range control.Events {
		raw, set := props[event.Name]
		if !set {
			continue
		}
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			return fail(fmt.Errorf("%s: %w", event.Name, err))
		}
		if exported, err := exportedName(name); err != nil {
			return fail(fmt.Errorf("%s: %w", event.Name, err))
		} else if exported != name {
			return fail(fmt.Errorf("%s %q must be a Go exported identifier, e.g. %q", event.Name, name, exported))
		}
		params := make([]string, len(event.Args))
		for i, arg := range event.Args {
			params[i] = arg.Name + " " + arg.Type.GoType()
		}
		w.handlers = append(w.handlers, handler{name: name, params: strings.Join(params, ", ")})
		w.statements = append(w.statements, fmt.Sprintf("%s.%s(handlers.%s)", varName, event.Method, name))
	}
	return w, nil
}

// decodeProps 按目录核对属性。目录里没有的属性必须报错，不能悄悄忽略。
func decodeProps(control uikit_catalog.Control, raw json.RawMessage) (map[string]json.RawMessage, error) {
	var props map[string]json.RawMessage
	if err := json.Unmarshal(raw, &props); err != nil {
		return nil, err
	}
	known := map[string]bool{"frame": true}
	for _, prop := range control.Props {
		known[prop.Name] = true
		if _, set := props[prop.Name]; prop.Required && !set {
			return nil, fmt.Errorf("missing required property %q", prop.Name)
		}
	}
	for _, event := range control.Events {
		known[event.Name] = true
	}
	if _, set := props["frame"]; !set {
		return nil, fmt.Errorf("missing required property %q", "frame")
	}
	for _, name := range slices.Sorted(maps.Keys(props)) {
		if !known[name] {
			return nil, fmt.Errorf("unknown property %q", name)
		}
		// TS 里的 NaN 和 Infinity 序列化后是 null，不能当成 0。
		if string(props[name]) == "null" {
			return nil, fmt.Errorf("property %q has no value", name)
		}
	}
	return props, nil
}

// renderConstructor 写出构造调用，并返回已由构造函数消费的属性。
func renderConstructor(control uikit_catalog.Control, props map[string]json.RawMessage) (string, map[string]bool, error) {
	var frame uikit_declaration.Frame
	decoder := json.NewDecoder(bytes.NewReader(props["frame"]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&frame); err != nil {
		return "", nil, fmt.Errorf("frame: %w", err)
	}

	consumed := map[string]bool{}
	var args []string
	for _, arg := range control.Constructor.Args {
		switch {
		case arg.Rect:
			args = append(args, renderRect(frame))
		case arg.RectFields:
			for _, v := range []float64{frame.X, frame.Y, frame.Width, frame.Height} {
				args = append(args, strconv.Itoa(roundToInt(v)))
			}
		case arg.Literal != "":
			args = append(args, arg.Literal)
		default:
			raw, set := props[arg.Prop]
			if !set {
				args = append(args, zeroValue(arg.Type))
				continue
			}
			value, err := renderValue(arg.Type, raw)
			if err != nil {
				return "", nil, fmt.Errorf("%s: %w", arg.Prop, err)
			}
			args = append(args, value)
			consumed[arg.Prop] = true
		}
	}
	return fmt.Sprintf("%s(%s)", control.Constructor.Call, strings.Join(args, ", ")), consumed, nil
}

func zeroValue(t uikit_catalog.ValueType) string {
	switch t {
	case uikit_catalog.ValueString:
		return `""`
	case uikit_catalog.ValueBool:
		return "false"
	case uikit_catalog.ValueStringList:
		return "nil"
	default:
		return "0"
	}
}

// renderProp 把一个属性写成传给 Setter 的 Go 表达式。
func renderProp(prop uikit_catalog.Prop, raw json.RawMessage) (string, error) {
	if prop.Type != uikit_catalog.ValueEnum {
		return renderValue(prop.Type, raw)
	}
	var name string
	if err := json.Unmarshal(raw, &name); err != nil {
		return "", err
	}
	for _, choice := range prop.Choices {
		if choice.Name == name {
			return choice.Go, nil
		}
	}
	return "", fmt.Errorf("%q is not one of %s", name, prop.TypeScriptType())
}

// renderValue 把一个属性值写成 Go 表达式。
func renderValue(t uikit_catalog.ValueType, raw json.RawMessage) (string, error) {
	switch t {
	case uikit_catalog.ValueString:
		var v string
		err := json.Unmarshal(raw, &v)
		return quote(v), err
	case uikit_catalog.ValueBool:
		var v bool
		err := json.Unmarshal(raw, &v)
		return strconv.FormatBool(v), err
	case uikit_catalog.ValueStringList:
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return "", err
		}
		for i, v := range values {
			values[i] = quote(v)
		}
		return "[]string{" + strings.Join(values, ", ") + "}", nil
	}

	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", err
	}
	switch t {
	case uikit_catalog.ValueNumber:
		return strconv.FormatFloat(v, 'g', -1, 64), nil
	case uikit_catalog.ValuePixel:
		return strconv.Itoa(roundToInt(v)), nil
	case uikit_catalog.ValueIndex:
		if v != math.Trunc(v) {
			return "", fmt.Errorf("%v is not an integer", v)
		}
		return strconv.Itoa(int(v)), nil
	case uikit_catalog.ValueColor:
		if v != math.Trunc(v) || v < 0 || v > 0xFFFFFF {
			return "", fmt.Errorf("%v is not a color between 0x000000 and 0xFFFFFF", v)
		}
		return renderColor(uint32(v)), nil
	default:
		return "", fmt.Errorf("unsupported value type %q", t)
	}
}

func renderSource(options Options, viewName string, widgets []widget) ([]byte, error) {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "// Code generated by fltk2go uikit_generator from %s. DO NOT EDIT.\n\n", options.SourcePath)
	fmt.Fprintf(&buf, "package %s\n\n", options.GoPackage)

	imports := []string{
		`"github.com/0xdevelop/fltk2go/uikit/view"`,
	}
	if slices.ContainsFunc(widgets, func(w widget) bool { return strings.Contains(w.statements[0], "foundation.") }) {
		imports = append(imports, `"github.com/0xdevelop/fltk2go/foundation"`)
	}
	for _, w := range widgets {
		spec := quote(w.control.GoPackage)
		if path.Base(w.control.GoPackage) != w.control.GoPackageName {
			spec = w.control.GoPackageName + " " + spec
		}
		imports = append(imports, spec)
	}
	slices.Sort(imports)
	imports = slices.Compact(imports)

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
		fmt.Fprintf(&buf, "\t%s(%s)\n", h.name, h.params)
	}
	buf.WriteString("}\n\n")

	fmt.Fprintf(&buf, "// %s 持有本界面的控件，供业务代码读写。\n", viewName)
	fmt.Fprintf(&buf, "type %s struct {\n", viewName)
	for _, w := range widgets {
		fmt.Fprintf(&buf, "\t%s %s\n", w.fieldName, w.goType())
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
		fmt.Fprintf(&buf, "\t%s\n\n", w.attach)
	}

	fmt.Fprintf(&buf, "\treturn &%s{\n", viewName)
	for _, w := range widgets {
		fmt.Fprintf(&buf, "\t\t%s: %s,\n", w.fieldName, w.varName)
	}
	buf.WriteString("\t}\n}\n")

	return buf.Bytes(), nil
}

func collectHandlers(widgets []widget) []handler {
	unique := map[string]handler{}
	for _, w := range widgets {
		for _, h := range w.handlers {
			unique[h.name] = h
		}
	}
	var handlers []handler
	for _, name := range slices.Sorted(maps.Keys(unique)) {
		handlers = append(handlers, unique[name])
	}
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
