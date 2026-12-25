// Code generated from uikit_catalog. DO NOT EDIT.
//
// 控件面的事实源是 Go 侧的 uikit_catalog，本文件由它派生。
// 要增删控件或属性，改目录后重新生成，不要直接改这里。

import { node, type Color, type Frame, type ViewNode } from "./node.ts";

export interface LabelOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  text: string;
  textStyle?: "body" | "caption" | "heading" | "title";
  alignment?: "left" | "center" | "right";
  fontSize?: number;
  textColor?: Color;
}

export function label(options: LabelOptions): ViewNode {
  return node("label", options);
}

export interface ButtonOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  title: string;
  variant?: "secondary" | "primary" | "destructive" | "plain";
  backgroundColor?: Color;
  titleColor?: Color;
  /** Go 处理函数名，参数：()。 */
  onTap?: string;
}

export function button(options: ButtonOptions): ViewNode {
  return node("button", options);
}

export interface TextFieldOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  placeholder?: string;
  text?: string;
  fontSize?: number;
  textColor?: Color;
  backgroundColor?: Color;
  enabled?: boolean;
  /** Go 处理函数名，参数：()。 */
  onChange?: string;
}

export function textField(options: TextFieldOptions): ViewNode {
  return node("textField", options);
}

export interface CheckboxOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  title: string;
  checked?: boolean;
  /** Go 处理函数名，参数：(checked bool)。 */
  onChange?: string;
}

export function checkbox(options: CheckboxOptions): ViewNode {
  return node("checkbox", options);
}

export interface ToggleOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  on?: boolean;
  /** Go 处理函数名，参数：(on bool)。 */
  onChange?: string;
}

export function toggle(options: ToggleOptions): ViewNode {
  return node("toggle", options);
}

export interface SliderOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  minimumValue?: number;
  maximumValue?: number;
  value?: number;
  step?: number;
  /** Go 处理函数名，参数：(value float64)。 */
  onChange?: string;
}

export function slider(options: SliderOptions): ViewNode {
  return node("slider", options);
}

export interface ProgressOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  minimumValue?: number;
  maximumValue?: number;
  progress?: number;
  trackColor?: Color;
  tintColor?: Color;
}

export function progress(options: ProgressOptions): ViewNode {
  return node("progress", options);
}

export interface DropdownOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  options: string[];
  selectedIndex?: number;
  /** Go 处理函数名，参数：(index int, option string)。 */
  onChange?: string;
}

export function dropdown(options: DropdownOptions): ViewNode {
  return node("dropdown", options);
}

export interface TextViewOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  text?: string;
  fontSize?: number;
  textColor?: Color;
  backgroundColor?: Color;
  /** Go 处理函数名，参数：()。 */
  onChange?: string;
}

export function textView(options: TextViewOptions): ViewNode {
  return node("textView", options);
}

export interface GroupOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  backgroundColor?: Color;
}

export function group(options: GroupOptions, children: ViewNode[] = []): ViewNode {
  return node("group", options, children);
}

export interface ScrollViewOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
}

export function scrollView(options: ScrollViewOptions, children: ViewNode[] = []): ViewNode {
  return node("scrollView", options, children);
}

export interface StackViewOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  axis?: "vertical" | "horizontal";
  spacing?: number;
  margin?: number;
}

export function stackView(options: StackViewOptions, children: ViewNode[] = []): ViewNode {
  return node("stackView", options, children);
}

export interface GridViewOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  columns: number;
  backgroundColor?: Color;
  spacing?: number;
  margin?: number;
}

export function gridView(options: GridViewOptions, children: ViewNode[] = []): ViewNode {
  return node("gridView", options, children);
}

export interface SegmentedControlOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  options: string[];
  selectedIndex?: number;
  /** Go 处理函数名，参数：(index int, option string)。 */
  onChange?: string;
}

export function segmentedControl(options: SegmentedControlOptions): ViewNode {
  return node("segmentedControl", options);
}

export interface ChartOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  form?: "bar" | "line" | "area" | "donut";
  categories?: string[];
}

export function chart(options: ChartOptions): ViewNode {
  return node("chart", options);
}
