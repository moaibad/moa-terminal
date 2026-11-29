// A double click on the title bar's empty part maximises or restores the
// window, like a native title bar. Wails starts a window drag on the first
// press and then swallows the second mousedown (so "dblclick" never fires);
// pointer events reach us untouched, so the double click is counted here.
//
// Not on macOS: there the Wails runtime catches the dblclick on a drag region
// itself and does what the system setting says (zoom, minimise or nothing).
// Counting it here as well toggled the window twice, so it flickered back.
import { isMac } from "../../core/platform";
import { appWindow, inAppWindow } from "../../core/wails";

const DOUBLE_MS = 450;
const SLOP_PX = 6;
let last = { t: -Infinity, x: 0, y: 0 };

/** pointerdown handler for any element whose empty part drags the window. */
export function titleBarPointerDown(e: PointerEvent) {
  if (isMac || e.button !== 0 || !inAppWindow()) return;
  const el = e.target as HTMLElement;
  if (getComputedStyle(el).getPropertyValue("--wails-draggable").trim() !== "drag") return;
  const near = Math.abs(e.clientX - last.x) < SLOP_PX && Math.abs(e.clientY - last.y) < SLOP_PX;
  if (e.timeStamp - last.t < DOUBLE_MS && near) {
    last = { t: -Infinity, x: 0, y: 0 };
    appWindow.toggleMaximise();
    return;
  }
  last = { t: e.timeStamp, x: e.clientX, y: e.clientY };
}
