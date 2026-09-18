// 构建期驱动：执行一个界面声明模块，把它的默认导出打印成声明文档 JSON。
//
// 用法：bun run emit_declaration.ts <界面声明文件>
// 由 Go 生成器调用，不在运行期出现。

import { resolve } from "node:path";

import { FORMAT_VERSION, type ViewDocument } from "./index.ts";

const [, , entry] = Bun.argv;

if (!entry) {
  console.error("usage: bun run emit_declaration.ts <view-file.ts>");
  process.exit(2);
}

const module = await import(resolve(entry));
const document = module.default as ViewDocument | undefined;

if (!document) {
  console.error(`${entry}: missing default export`);
  process.exit(1);
}

if (document.formatVersion !== FORMAT_VERSION) {
  console.error(
    `${entry}: declaration format version ${document.formatVersion}, expected ${FORMAT_VERSION}`,
  );
  process.exit(1);
}

process.stdout.write(JSON.stringify(document, null, 2));
