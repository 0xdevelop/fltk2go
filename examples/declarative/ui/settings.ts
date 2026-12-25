// 修改后在 examples 目录运行：go generate ./declarative/ui
import { button, checkbox, dropdown, group, label, progress, slider, textField, window } from "../../../ts_view/index.ts";

const left = 24;
const fieldWidth = 320;

function field(id: string, y: number, text: string) {
  return label({ id: `${id}.label`, x: left, y, width: fieldWidth, height: 20, text, textStyle: "caption" });
}

export default window({ id: "settings", title: "Declarative UI", width: 640, height: 420 }, [
  label({ id: "heading", x: left, y: 20, width: 560, height: 32, text: "Settings", textStyle: "title" }),

  group({ id: "form", x: 0, y: 64, width: 640, height: 270 }, [
    field("name", 72, "Name"),
    textField({ id: "name", x: left, y: 94, width: fieldWidth, height: 36, placeholder: "Your name", onChange: "NameChanged" }),

    field("unit", 142, "Speed unit"),
    dropdown({ id: "unit", x: left, y: 164, width: fieldWidth, height: 36, options: ["km/h", "m/s", "mph"], selectedIndex: 0, onChange: "UnitChanged" }),

    field("volume", 212, "Volume"),
    slider({ id: "volume", x: left, y: 234, width: fieldWidth, height: 24, minimumValue: 0, maximumValue: 100, value: 40, onChange: "VolumeChanged" }),
    progress({ id: "level", x: left, y: 266, width: fieldWidth, height: 8, minimumValue: 0, maximumValue: 100, progress: 40 }),

    checkbox({ id: "notify", x: left, y: 290, width: fieldWidth, height: 28, title: "Send notifications", checked: true, onChange: "NotifyChanged" }),
  ]),

  button({ id: "save", x: left, y: 344, width: 120, height: 36, title: "Save", variant: "primary", onTap: "Save" }),
  label({ id: "status", x: 160, y: 348, width: 440, height: 28, text: "Not saved", textStyle: "body" }),
]);
