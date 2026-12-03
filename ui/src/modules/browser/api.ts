// The Browser pane's native web views live in the Go app (moa/app.Service,
// app/browser.go); these call it through the Wails runtime. In a plain
// browser tab (the vite dev server, ?daemon=…) there is no native side.
import { Call, Events } from "@wailsio/runtime";
import type { Hole } from "./overlays";

const svc = "moa/app.Service.";

/** Whether this window can show native pages (false in a plain browser). */
export const nativePane = !new URLSearchParams(location.search).get("daemon");

function call<T = void>(method: string, ...args: unknown[]): Promise<T> {
  if (!nativePane) return Promise.reject(new Error("The Browser needs moa's own window."));
  return Call.ByName(svc + method, ...args) as Promise<T>;
}

export interface Rect { x: number; y: number; width: number; height: number; zoom: number }

export const show = (id: string, r: Rect, url: string) => call("BrowserShow", id, r.x, r.y, r.width, r.height, devicePixelRatio, url, r.zoom);
export const hide = (id: string) => call("BrowserHide", id).catch(() => {});
export const hideAll = () => call("BrowserHideAll").catch(() => {});
export const navigate = (id: string, url: string) => call("BrowserNavigate", id, url);
export const go = (id: string, how: "back" | "forward" | "reload") => call("BrowserGo", id, how).catch(() => {});
export const setZoom = (id: string, factor: number) => call("BrowserZoom", id, factor).catch(() => {});
/** Opens the page's developer tools, and says whether they opened: macOS
 *  has no public call for Web Inspector, so moa may have no way in. */
export const devTools = (id: string) => call<boolean>("BrowserDevTools", id).catch(() => false);
export const close = (id: string) => call("BrowserClose", id).catch(() => {});
export const has = (id: string) => call<boolean>("BrowserHas", id).catch(() => false);
export const run = (id: string, action: string, args: string[] = []) => call<string>("BrowserRun", id, action, args);
export const screenshot = (id: string) => call<string>("BrowserScreenshot", id);
export const setHoles = (id: string, holes: Hole[]) => call("BrowserHoles", id, holes).catch(() => {});

/** Whether pages can let moa's menus show through them (asked once). */
let cuts: Promise<boolean> | null = null;
export const cutsHoles = () => (cuts ??= call<boolean>("BrowserCutsHoles").catch(() => false));

/** What pages report: "nav" {url, title}, "console" {level, text, url},
 *  "pick" {url, selector, html, styles, png?} or {cancelled}, "loaded" {url},
 *  "error" {url, code}. */
export interface PageEvent { sessionId: string; kind: "nav" | "console" | "pick" | "loaded" | "error"; data: Record<string, unknown> }

export function onPageEvent(f: (e: PageEvent) => void): () => void {
  if (!nativePane) return () => {};
  return Events.On("browser:event", (ev: { data: PageEvent }) => f(ev.data));
}
