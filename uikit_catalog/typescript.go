package uikit_catalog

import (
	"fmt"
	"strings"
)

// TypeScriptHeader 写在生成文件开头，提醒读者事实源在哪里。
const TypeScriptHeader = `// Code generated from uikit_catalog. DO NOT EDIT.
//
// 控件面的事实源是 Go 侧的 uikit_catalog，本文件由它派生。
// 要增删控件或属性，改目录后重新生成，不要直接改这里。
`

// EmitTypeScript 产出 TS 侧的类型声明与控件构造函数签名。
func EmitTypeScript() string {
	var buf strings.Builder

	buf.WriteString(TypeScriptHeader)
	buf.WriteString(`
/** 颜色是 0xRRGGBB，不带 alpha。 */
export type Color = number;

/** 控件位置与尺寸，单位像素。声明里写 number，落到原生时四舍五入成整数。 */
export interface Frame {
  x: number;
  y: number;
  width: number;
  height: number;
}

/** 所有控件的公共属性。 */
export interface ViewOptions extends Frame {
  /** 稳定标识，用于自动化测试与业务侧取用，同一窗口内唯一。 */
  id: string;
}

/** 控件句柄。方法由绑定层提供，直接落到原生调用。 */
export interface ViewHandle {
  readonly id: string;
  readonly kind: ControlKind;
}
`)

	buf.WriteString("\nexport type ControlKind =\n")
	for i, control := range Controls {
		terminator := ""
		if i == len(Controls)-1 {
			terminator = ";"
		}
		fmt.Fprintf(&buf, "  | %q%s\n", control.Kind, terminator)
	}

	for _, control := range Controls {
		buf.WriteString("\n")
		buf.WriteString(emitControlOptions(control))
		buf.WriteString("\n")
		buf.WriteString(emitControlSignature(control))
	}

	return buf.String()
}

// EmitDeclarationModule 产出 ts_view/controls.ts：构建期声明用的控件函数。
// 这些函数只构造数据。事件的值是 Go 处理函数名，不是 TS 函数。
func EmitDeclarationModule() string {
	var buf strings.Builder

	buf.WriteString(TypeScriptHeader)
	buf.WriteString(`
import { node, type Color, type Frame, type ViewNode } from "./node.ts";
`)
	for _, control := range Controls {
		name := optionsTypeName(control)
		fmt.Fprintf(&buf, "\nexport interface %s extends Frame {\n", name)
		buf.WriteString("  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */\n  id: string;\n")
		for _, prop := range control.Props {
			optional, tsType := "?", prop.TypeScriptType()
			if prop.Required {
				optional = ""
			}
			if prop.Type == ValueColor {
				tsType = "Color"
			}
			fmt.Fprintf(&buf, "  %s%s: %s;\n", prop.Name, optional, tsType)
		}
		for _, event := range control.Events {
			fmt.Fprintf(&buf, "  /** Go 处理函数名，参数：(%s)。 */\n  %s?: string;\n", emitGoParams(event), event.Name)
		}
		buf.WriteString("}\n\n")
		if control.Container {
			fmt.Fprintf(&buf, "export function %s(options: %s, children: ViewNode[] = []): ViewNode {\n  return node(%q, options, children);\n}\n",
				control.Kind, name, control.Kind)
		} else {
			fmt.Fprintf(&buf, "export function %s(options: %s): ViewNode {\n  return node(%q, options);\n}\n",
				control.Kind, name, control.Kind)
		}
	}
	return buf.String()
}

func emitGoParams(event Event) string {
	params := make([]string, len(event.Args))
	for i, arg := range event.Args {
		params[i] = arg.Name + " " + arg.Type.GoType()
	}
	return strings.Join(params, ", ")
}

func emitControlOptions(control Control) string {
	var buf strings.Builder

	name := optionsTypeName(control)
	fmt.Fprintf(&buf, "export interface %s extends ViewOptions {\n", name)

	for _, prop := range control.Props {
		optional := "?"
		if prop.Required {
			optional = ""
		}
		fmt.Fprintf(&buf, "  %s%s: %s;\n", prop.Name, optional, prop.TypeScriptType())
	}

	for _, event := range control.Events {
		fmt.Fprintf(&buf, "  %s?: (%s) => void;\n", event.Name, emitCallbackParams(event))
	}

	buf.WriteString("}\n")
	return buf.String()
}

func emitControlSignature(control Control) string {
	options := optionsTypeName(control)

	if control.Container {
		return fmt.Sprintf("export declare function %s(options: %s, children?: ViewHandle[]): ViewHandle;\n",
			control.Kind, options)
	}
	return fmt.Sprintf("export declare function %s(options: %s): ViewHandle;\n", control.Kind, options)
}

func emitCallbackParams(event Event) string {
	if len(event.Args) == 0 {
		return ""
	}

	params := make([]string, 0, len(event.Args))
	for _, arg := range event.Args {
		params = append(params, fmt.Sprintf("%s: %s", arg.Name, arg.Type.TypeScriptType()))
	}
	return strings.Join(params, ", ")
}

// optionsTypeName 把控件名转成 TS 接口名：textField -> TextFieldOptions。
func optionsTypeName(control Control) string {
	runes := []rune(control.Kind)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes) + "Options"
}
