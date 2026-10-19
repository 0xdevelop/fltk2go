// fltk2go 的 TS 界面声明库。
//
// 这里的函数只构造数据，不做任何运行时的事：构建期由 bun 执行一次，
// 产出的声明文档交给 Go 生成器写成源码。运行期的二进制里没有 TS，也没有本文件。
//
// 数字一律是 number（float64），取整只发生在生成器写出 FLTK 调用那一行。

export const FORMAT_VERSION = 1;

/** 颜色是 0xRRGGBB，不带 alpha。 */
export type Color = number;

/** 控件位置与尺寸，单位像素。 */
export interface Frame {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface LabelOptions extends Frame {
  /** 生成的 Go 结构体字段名由它推导，同一窗口内必须唯一。 */
  id: string;
  text: string;
  fontSize?: number;
  textColor?: Color;
}

export interface ButtonOptions extends Frame {
  id: string;
  title: string;
  backgroundColor?: Color;
  /** 处理函数名。生成器据此产出 Go 接口方法，函数体由业务用 Go 实现。 */
  onTap?: string;
}

export interface WindowOptions {
  id: string;
  title: string;
  width: number;
  height: number;
}

export interface ViewNode {
  kind: "label" | "button";
  id: string;
  props: unknown;
}

export interface ViewDocument {
  formatVersion: number;
  window: {
    id: string;
    title: string;
    width: number;
    height: number;
    children: ViewNode[];
  };
}

function frameOf(options: Frame): Frame {
  return {
    x: options.x,
    y: options.y,
    width: options.width,
    height: options.height,
  };
}

export function label(options: LabelOptions): ViewNode {
  return {
    kind: "label",
    id: options.id,
    props: {
      frame: frameOf(options),
      text: options.text,
      fontSize: options.fontSize,
      textColor: options.textColor,
    },
  };
}

export function button(options: ButtonOptions): ViewNode {
  return {
    kind: "button",
    id: options.id,
    props: {
      frame: frameOf(options),
      title: options.title,
      backgroundColor: options.backgroundColor,
      onTap: options.onTap,
    },
  };
}

export function window(options: WindowOptions, children: ViewNode[]): ViewDocument {
  return {
    formatVersion: FORMAT_VERSION,
    window: {
      id: options.id,
      title: options.title,
      width: options.width,
      height: options.height,
      children,
    },
  };
}
