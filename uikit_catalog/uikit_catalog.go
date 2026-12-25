// Package uikit_catalog 是对外暴露的控件面的单一事实源。
//
// TS 类型声明与脚本绑定代码都由本目录派生，任何一侧都不许手抄另一侧。
// 加一个控件只改这里一处；改错或 uikit 改了签名，一致性测试会当场失败。
//
// 目录只收录"明确支持、经过测试"的控件与属性：没进目录的 uikit 接口，
// 脚本侧就是不存在，而不是能用但没写文档。
package uikit_catalog

import (
	"strconv"
	"strings"
)

// ValueType 是属性与回调参数的类型，决定 TS 侧类型与 Go 侧转换方式。
type ValueType string

const (
	// ValueNumber 对应 TS 的 number 与 Go 的 float64。
	ValueNumber ValueType = "number"
	// ValuePixel 也是 TS 的 number，但落到 Go 时四舍五入成 int：FLTK 的坐标是整数。
	ValuePixel ValueType = "pixel"
	// ValueColor 是 TS 侧的 0xRRGGBB，落到 uikit 时左移 8 位成 0xRRGGBB00。
	ValueColor ValueType = "color"
	// ValueString 对应 TS 的 string 与 Go 的 string。
	ValueString ValueType = "string"
	// ValueBool 对应 TS 的 boolean 与 Go 的 bool。
	ValueBool ValueType = "bool"
	// ValueStringList 对应 TS 的 string[] 与 Go 的 []string。
	ValueStringList ValueType = "stringList"
	// ValueIndex 对应 TS 的 number 与 Go 的 int，用于下标这类天然整数。
	ValueIndex ValueType = "index"
	// ValueEnum 对应 TS 的字符串联合类型，可选值及其 Go 写法见 Prop.Choices。
	ValueEnum ValueType = "enum"
)

// GoType 返回该类型在 Go 侧的写法。
func (v ValueType) GoType() string {
	switch v {
	case ValueNumber:
		return "float64"
	case ValuePixel, ValueIndex:
		return "int"
	case ValueColor:
		return "uint"
	case ValueString:
		return "string"
	case ValueBool:
		return "bool"
	case ValueStringList:
		return "[]string"
	default:
		return ""
	}
}

// TypeScriptType 返回该类型在 TS 侧的写法。
func (v ValueType) TypeScriptType() string {
	switch v {
	case ValueNumber, ValuePixel, ValueColor, ValueIndex:
		return "number"
	case ValueString:
		return "string"
	case ValueBool:
		return "boolean"
	case ValueStringList:
		return "string[]"
	default:
		return ""
	}
}

// ConstructorArg 是构造函数的一个参数。
type ConstructorArg struct {
	// Rect 为真表示这个参数是 *foundation.Rect，由控件的位置尺寸填充。
	Rect bool
	// RectFields 为真表示构造函数收的是拆开的 x, y, width, height 四个 int。
	RectFields bool
	// Prop 非空表示这个参数取自同名属性，类型由 Type 指定。
	Prop string
	Type ValueType
	// Literal 非空表示这个参数是固定字面量，直接写进生成代码。
	Literal string
}

// Constructor 描述如何造出这个控件。
type Constructor struct {
	// Call 是完整调用名，例如 label.NewUILabel。
	Call string
	Args []ConstructorArg
}

// Prop 是一个可在声明里设置的属性。
type Prop struct {
	// Name 是 TS 侧的属性名。
	Name string
	Type ValueType
	// Setter 是 Go 侧的方法名，留空表示该属性只由构造函数消费。
	Setter string
	// Required 为真时，声明里缺这个属性即报错。
	Required bool
	// Choices 是 ValueEnum 的可选值，其他类型留空。
	Choices []Choice
}

// Choice 是枚举属性的一个可选值。
type Choice struct {
	// Name 是 TS 侧的字符串。
	Name string
	// Go 是传给 Setter 的表达式，只能引用控件自己的包。
	Go string
}

// TypeScriptType 返回该属性在 TS 侧的写法。
func (p Prop) TypeScriptType() string {
	if p.Type != ValueEnum {
		return p.Type.TypeScriptType()
	}
	names := make([]string, len(p.Choices))
	for i, choice := range p.Choices {
		names[i] = strconv.Quote(choice.Name)
	}
	return strings.Join(names, " | ")
}

// CallbackArg 是事件回调传给脚本的一个参数。
type CallbackArg struct {
	Name string
	Type ValueType
}

// Event 是一个可在声明里绑定的事件。
type Event struct {
	// Name 是 TS 侧的属性名，例如 onTap。
	Name string
	// Method 是 Go 侧的注册方法名，例如 OnTouchUpInside。
	Method string
	// Args 是回调参数，空表示回调无参。
	Args []CallbackArg
}

// Control 是一个对外暴露的控件。
type Control struct {
	// Kind 是脚本侧的控件名，同时用作声明里的 kind。
	Kind string
	// GoPackage 是控件所在包的 import path。
	GoPackage string
	// GoPackageName 是该包的包名，与目录名不一定相同，例如 uikit/switch 的包名是 switchview。
	GoPackageName string
	// GoType 是控件的 Go 类型名，不带包名与指针，例如 UILabel。
	GoType      string
	Constructor Constructor
	Props       []Prop
	Events      []Event
	// Container 为真表示该控件可以装子控件。
	Container bool
	// AddChildMethod 是容器加子控件的方法名。
	AddChildMethod string
}

// rectArg 是最常见的构造参数形态：一个 *foundation.Rect。
func rectArg() ConstructorArg { return ConstructorArg{Rect: true} }

// Controls 是全部对外暴露的控件。加控件只改这里。
var Controls = []Control{
	{
		Kind:          "label",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/label",
		GoPackageName: "label",
		GoType:        "UILabel",
		Constructor: Constructor{
			Call: "label.NewUILabel",
			Args: []ConstructorArg{rectArg(), {Prop: "text", Type: ValueString}},
		},
		Props: []Prop{
			{Name: "text", Type: ValueString, Setter: "SetText", Required: true},
			// textStyle 设置整套样式，必须排在单项样式前面。
			{Name: "textStyle", Type: ValueEnum, Setter: "ApplyStyle", Choices: []Choice{
				{Name: "body", Go: "label.StyleFor(label.Body)"},
				{Name: "caption", Go: "label.StyleFor(label.Caption)"},
				{Name: "heading", Go: "label.StyleFor(label.Heading)"},
				{Name: "title", Go: "label.StyleFor(label.Title)"},
			}},
			{Name: "alignment", Type: ValueEnum, Setter: "SetAlignment", Choices: []Choice{
				{Name: "left", Go: "label.AlignLeft"},
				{Name: "center", Go: "label.AlignCenter"},
				{Name: "right", Go: "label.AlignRight"},
			}},
			{Name: "fontSize", Type: ValuePixel, Setter: "SetFontSize"},
			{Name: "textColor", Type: ValueColor, Setter: "SetTextColor"},
		},
	},
	{
		Kind:          "button",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/button",
		GoPackageName: "button",
		GoType:        "UIButton",
		Constructor: Constructor{
			Call: "button.NewUIButton",
			Args: []ConstructorArg{rectArg(), {Prop: "title", Type: ValueString}},
		},
		Props: []Prop{
			{Name: "title", Type: ValueString, Setter: "SetTitle", Required: true},
			// variant 设置整套颜色，必须排在单项颜色前面。
			{Name: "variant", Type: ValueEnum, Setter: "SetVariant", Choices: []Choice{
				{Name: "secondary", Go: "button.Secondary"},
				{Name: "primary", Go: "button.Primary"},
				{Name: "destructive", Go: "button.Destructive"},
				{Name: "plain", Go: "button.Plain"},
			}},
			{Name: "backgroundColor", Type: ValueColor, Setter: "SetBackgroundColor"},
			{Name: "titleColor", Type: ValueColor, Setter: "SetTitleColor"},
		},
		Events: []Event{
			{Name: "onTap", Method: "OnTouchUpInside"},
		},
	},
	{
		Kind:          "textField",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/textfield",
		GoPackageName: "textfield",
		GoType:        "UITextField",
		Constructor: Constructor{
			Call: "textfield.NewUITextField",
			Args: []ConstructorArg{{RectFields: true}, {Prop: "placeholder", Type: ValueString}},
		},
		Props: []Prop{
			{Name: "placeholder", Type: ValueString, Setter: "SetPlaceholder"},
			{Name: "text", Type: ValueString, Setter: "SetText"},
			{Name: "fontSize", Type: ValuePixel, Setter: "SetFontSize"},
			{Name: "textColor", Type: ValueColor, Setter: "SetTextColor"},
			{Name: "backgroundColor", Type: ValueColor, Setter: "SetBackgroundColor"},
			{Name: "enabled", Type: ValueBool, Setter: "SetEnabled"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnChange"},
		},
	},
	{
		Kind:          "checkbox",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/checkbox",
		GoPackageName: "checkbox",
		GoType:        "UICheckbox",
		Constructor: Constructor{
			Call: "checkbox.NewUICheckbox",
			Args: []ConstructorArg{rectArg(), {Prop: "title", Type: ValueString}},
		},
		Props: []Prop{
			{Name: "title", Type: ValueString, Required: true},
			{Name: "checked", Type: ValueBool, Setter: "SetValue"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnValueChanged", Args: []CallbackArg{{Name: "checked", Type: ValueBool}}},
		},
	},
	{
		Kind:          "toggle",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/switch",
		GoPackageName: "switchview",
		GoType:        "UISwitch",
		Constructor: Constructor{
			Call: "switchview.NewUISwitch",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "on", Type: ValueBool, Setter: "SetOn"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnValueChanged", Args: []CallbackArg{{Name: "on", Type: ValueBool}}},
		},
	},
	{
		Kind:          "slider",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/slider",
		GoPackageName: "slider",
		GoType:        "UISlider",
		Constructor: Constructor{
			Call: "slider.NewUISlider",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "minimumValue", Type: ValueNumber, Setter: "SetMinimumValue"},
			{Name: "maximumValue", Type: ValueNumber, Setter: "SetMaximumValue"},
			{Name: "value", Type: ValueNumber, Setter: "SetValue"},
			{Name: "step", Type: ValueNumber, Setter: "SetStep"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnValueChanged", Args: []CallbackArg{{Name: "value", Type: ValueNumber}}},
		},
	},
	{
		Kind:          "progress",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/progress",
		GoPackageName: "progress",
		GoType:        "UIProgressView",
		Constructor: Constructor{
			Call: "progress.NewUIProgressView",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "minimumValue", Type: ValueNumber, Setter: "SetMinimumValue"},
			{Name: "maximumValue", Type: ValueNumber, Setter: "SetMaximumValue"},
			{Name: "progress", Type: ValueNumber, Setter: "SetProgress"},
			{Name: "trackColor", Type: ValueColor, Setter: "SetTrackColor"},
			{Name: "tintColor", Type: ValueColor, Setter: "SetProgressTintColor"},
		},
	},
	{
		Kind:          "dropdown",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/dropdown",
		GoPackageName: "dropdown",
		GoType:        "UIDropdown",
		Constructor: Constructor{
			Call: "dropdown.NewUIDropdown",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "options", Type: ValueStringList, Setter: "SetOptions", Required: true},
			{Name: "selectedIndex", Type: ValueIndex, Setter: "SetSelectedIndex"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnSelectionChanged", Args: []CallbackArg{
				{Name: "index", Type: ValueIndex},
				{Name: "option", Type: ValueString},
			}},
		},
	},
	{
		Kind:          "textView",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/textview",
		GoPackageName: "textview",
		GoType:        "UITextView",
		Constructor: Constructor{
			Call: "textview.NewUITextView",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "text", Type: ValueString, Setter: "SetText"},
			{Name: "fontSize", Type: ValuePixel, Setter: "SetFontSize"},
			{Name: "textColor", Type: ValueColor, Setter: "SetTextColor"},
			{Name: "backgroundColor", Type: ValueColor, Setter: "SetBackgroundColor"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnTextChanged"},
		},
	},
	{
		Kind:          "group",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/group",
		GoPackageName: "group",
		GoType:        "UIGroup",
		Constructor: Constructor{
			Call: "group.NewUIGroup",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "backgroundColor", Type: ValueColor, Setter: "SetBackgroundColor"},
		},
		Container:      true,
		AddChildMethod: "AddSubview",
	},
	{
		Kind:          "scrollView",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/scrollview",
		GoPackageName: "scrollview",
		GoType:        "UIScrollView",
		Constructor: Constructor{
			Call: "scrollview.NewUIScrollView",
			Args: []ConstructorArg{rectArg()},
		},
		Container:      true,
		AddChildMethod: "AddSubview",
	},
	{
		Kind:          "stackView",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/stackview",
		GoPackageName: "stackview",
		GoType:        "UIStackView",
		Constructor: Constructor{
			Call: "stackview.NewUIStackView",
			Args: []ConstructorArg{rectArg(), {Literal: "stackview.AxisVertical"}},
		},
		Props: []Prop{
			{Name: "axis", Type: ValueEnum, Setter: "SetAxis", Choices: []Choice{
				{Name: "vertical", Go: "stackview.AxisVertical"},
				{Name: "horizontal", Go: "stackview.AxisHorizontal"},
			}},
			{Name: "spacing", Type: ValuePixel, Setter: "SetSpacing"},
			{Name: "margin", Type: ValuePixel, Setter: "SetMargin"},
		},
		Container:      true,
		AddChildMethod: "AddArrangedSubview",
	},
	{
		Kind:          "gridView",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/gridview",
		GoPackageName: "gridview",
		GoType:        "UIGridView",
		Constructor: Constructor{
			Call: "gridview.NewUIGridView",
			Args: []ConstructorArg{rectArg(), {Prop: "columns", Type: ValueIndex}},
		},
		Props: []Prop{
			{Name: "columns", Type: ValueIndex, Required: true},
			{Name: "backgroundColor", Type: ValueColor, Setter: "SetBackgroundColor"},
			{Name: "spacing", Type: ValuePixel, Setter: "SetSpacing"},
			{Name: "margin", Type: ValuePixel, Setter: "SetMargin"},
		},
		Container:      true,
		AddChildMethod: "AddArrangedSubview",
	},
	{
		Kind:          "segmentedControl",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/segmentedcontrol",
		GoPackageName: "segmentedcontrol",
		GoType:        "UISegmentedControl",
		Constructor: Constructor{
			Call: "segmentedcontrol.NewUISegmentedControl",
			Args: []ConstructorArg{rectArg()},
		},
		Props: []Prop{
			{Name: "options", Type: ValueStringList, Setter: "SetOptions", Required: true},
			{Name: "selectedIndex", Type: ValueIndex, Setter: "SetSelectedIndex"},
		},
		Events: []Event{
			{Name: "onChange", Method: "OnSelectionChanged", Args: []CallbackArg{
				{Name: "index", Type: ValueIndex},
				{Name: "option", Type: ValueString},
			}},
		},
	},
	{
		// 数据由 Go 代码填入：声明只在构建期执行。
		Kind:          "chart",
		GoPackage:     "github.com/0xdevelop/fltk2go/uikit/chart",
		GoPackageName: "chart",
		GoType:        "UIChart",
		Constructor: Constructor{
			Call: "chart.NewUIChart",
			Args: []ConstructorArg{rectArg(), {Literal: "chart.Bar"}},
		},
		Props: []Prop{
			{Name: "form", Type: ValueEnum, Setter: "SetKind", Choices: []Choice{
				{Name: "bar", Go: "chart.Bar"},
				{Name: "line", Go: "chart.Line"},
				{Name: "area", Go: "chart.Area"},
				{Name: "donut", Go: "chart.Donut"},
			}},
			{Name: "categories", Type: ValueStringList, Setter: "SetCategories"},
		},
	},
}

// Lookup 按脚本侧控件名取控件定义。
func Lookup(kind string) (Control, bool) {
	for _, control := range Controls {
		if control.Kind == kind {
			return control, true
		}
	}
	return Control{}, false
}
