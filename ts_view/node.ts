// 声明文档的公共结构，与 Go 侧 uikit_declaration 一一对应。

export const FORMAT_VERSION = 1;

/** 颜色是 0xRRGGBB，不带 alpha。 */
export type Color = number;

/** 控件位置与尺寸，单位像素，相对窗口左上角。 */
export interface Frame {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface ViewNode {
  kind: string;
  id: string;
  props: Record<string, unknown>;
  children?: ViewNode[];
}

export interface WindowOptions {
  id: string;
  title: string;
  width: number;
  height: number;
}

export interface ViewDocument {
  formatVersion: number;
  window: WindowOptions & { children: ViewNode[] };
}

export function node(kind: string, options: Frame & { id: string }, children: ViewNode[] = []): ViewNode {
  const { id, x, y, width, height, ...props } = options;
  const result: ViewNode = { kind, id, props: { frame: { x, y, width, height }, ...props } };
  if (children.length > 0) {
    result.children = children;
  }
  return result;
}

export function window(options: WindowOptions, children: ViewNode[]): ViewDocument {
  const { id, title, width, height } = options;
  return { formatVersion: FORMAT_VERSION, window: { id, title, width, height, children } };
}
