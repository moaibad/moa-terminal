// The Browser pane per session: whether it shows, what it shows, the
// session's dev server ports, and what its page reported. The native view
// itself is the Go app's (api.ts); this keeps the UI's side of it.
import { rpc } from "../../core/rpc";
import type { Session } from "../../core/types";
import { addElement, addFiles, type PickedElement } from "../attachments/store.svelte";
import { handBack } from "../chatbar/handback.svelte";
import { onSessionRemoved, tabs } from "../tabs/store.svelte";
import * as api from "./api";
import { pickPort, resolveUrl } from "./url";
import type { Screen, Size } from "./viewport";

export interface ListeningPort { port: number; pid: number; process?: string; address?: string }
export interface ConsoleLine { level: string; text: string; url: string; at: number }
export { shown, SCREENS, ZOOMS, type Screen, type Shown, type Size } from "./viewport";

export interface Pane {
  open: boolean; // shown next to the session's chat or terminal
  url: string; // what the page shows ("" before anything loaded)
  title: string;
  port: number; // the dev server port the page belongs to (0: none)
  ports: ListeningPort[];
  screen: Screen; // the screen a visitor is taken to have ("fit": the pane's own room)
  zoom: number; // the zoom a visitor set in their browser, which divides their viewport
  viewport: Size; // the window the page lays out for, as the pane last worked it out
  scale: number; // the page zoom in force, as the pane last applied it
  fit: number; // how far the screen was shrunk to fit the pane (1: not at all)
  console: ConsoleLine[];
  picking: boolean;
  agentMark: boolean; // an agent used the page while it wasn't shown
  error: string; // the last action that failed (a screenshot, a pick)
  loadError: { url: string; code: string } | null; // the page didn't load: moa's own screen shows instead
  full: boolean; // covers the chat and terminal below the tab bar (they stay laid out beneath)
}

export const browser = $state({
  panes: {} as Record<string, Pane>,
  panelWidth: Number(localStorage.getItem("moa.browserWidth")) || 520,
});

const blank = (): Pane => ({ open: false, url: "", title: "", port: 0, ports: [], screen: "fit", zoom: 1, viewport: { w: 0, h: 0 }, scale: 1, fit: 1, console: [], picking: false, agentMark: false, error: "", loadError: null, full: false });

// Chromium's own error page reports itself as the page's address; the
// address bar keeps what was asked for instead.
const internal = (url: string) => /^(chrome-error:|about:blank)/i.test(url);
const CLOSED: Pane = Object.freeze(blank()) as Pane;

/** The session's pane state, made on first use. Only for actions: a
 *  template or $derived must read it with paneOf (state can't be created
 *  while rendering). */
export function paneFor(id: string): Pane {
  // Assigned, then read back: `x[id] ??= {}` hands back the plain object,
  // not the state proxy, and changes to it wouldn't show.
  if (!browser.panes[id]) browser.panes[id] = blank();
  return browser.panes[id];
}

/** The session's pane state to show; a closed one when it has none. */
export function paneOf(id: string): Pane {
  return browser.panes[id] ?? CLOSED;
}

export function setPanelWidth(w: number) {
  browser.panelWidth = Math.round(w);
  localStorage.setItem("moa.browserWidth", String(browser.panelWidth));
}

// The port a project's sessions preview first, remembered per project.
const rememberKey = (projectId: string) => `moa.previewPort.${projectId}`;
export const rememberedPort = (projectId: string) => Number(localStorage.getItem(rememberKey(projectId))) || 0;
export function rememberPort(projectId: string, port: number) {
  if (port) localStorage.setItem(rememberKey(projectId), String(port));
  else localStorage.removeItem(rememberKey(projectId));
}

export function togglePane(s: Session) {
  const p = paneFor(s.id);
  p.open = !p.open;
  p.agentMark = false;
  if (!p.open) p.full = false;
  if (p.open) void refreshPorts(s);
}

/** The pane over the whole work area, or back beside the chat/terminal. */
export function toggleFull(id: string) {
  const p = paneFor(id);
  p.full = !p.full;
}

/** Loads what the user (or an agent) typed. */
export async function openAddress(s: Session, input: string) {
  const p = paneFor(s.id);
  const url = resolveUrl(input, p.url, p.port || pickPort(p.ports.map((x) => x.port), 0, rememberedPort(s.projectId)));
  if (!url) throw new Error("No dev server to open a path on yet: start one, or type a full address.");
  p.error = "";
  p.url = url;
  const m = /^http:\/\/(localhost|127\.0\.0\.1):(\d+)/i.exec(url);
  p.port = m ? Number(m[2]) : 0;
  await api.navigate(s.id, url);
}

/** Asks the daemon which ports the session listens on; the first one
 *  found loads when nothing shows yet. */
export async function refreshPorts(s: Session) {
  const p = paneFor(s.id);
  let ports: ListeningPort[];
  try {
    ports = (await rpc.call<ListeningPort[]>("ports.list", { sessionId: s.id })) ?? [];
  } catch {
    return;
  }
  p.ports = ports;
  const nums = ports.map((x) => x.port);
  if (!p.url && nums.length) {
    const port = pickPort(nums, p.port, rememberedPort(s.projectId));
    await openAddress(s, `http://localhost:${port}`).catch((e) => (p.error = String(e)));
  }
}

// ---- what pages report ----

function onPage(e: api.PageEvent) {
  const p = browser.panes[e.sessionId];
  if (!p) return;
  const d = e.data;
  switch (e.kind) {
    case "nav":
      if (typeof d.url !== "string" || internal(d.url)) break;
      p.url = d.url;
      if (typeof d.title === "string") p.title = d.title;
      break;
    case "loaded":
      if (typeof d.url === "string" && !internal(d.url)) {
        p.url = d.url;
        p.loadError = null;
      }
      // WebView2 drops its zoom factor when a page of another origin loads.
      if (p.scale !== 1) void api.setZoom(e.sessionId, p.scale);
      break;
    case "error":
      if (typeof d.url === "string" && !internal(d.url)) p.url = d.url;
      p.loadError = { url: p.url, code: String(d.code || "ERR_FAILED") };
      break;
    case "console":
      p.console = [...p.console.slice(-49), { level: String(d.level), text: String(d.text), url: String(d.url ?? ""), at: Date.now() }];
      break;
    case "pick":
      p.picking = false;
      if (!d.cancelled) {
        // Only once something is picked: it lands in the chat bar, which
        // fullscreen covers (picking itself happens on the page).
        p.full = false;
        handPick(e.sessionId, d);
      }
      break;
  }
}

function pngFile(b64: string, name: string): File {
  const bin = atob(b64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new File([bytes], name, { type: "image/png" });
}

function stamp() {
  return new Date().toISOString().replace(/[-:]/g, "").replace("T", "-").slice(0, 15);
}

// A picked element goes into the chat bar as one chip, as Claude Code
// shows it: its details and picture are sent as files the agent reads,
// not pasted into the message (which filled the box with HTML). The user
// then says what to change.
function handPick(sessionId: string, d: Record<string, unknown>) {
  const html = String(d.html ?? "");
  const tag = typeof d.tag === "string" && d.tag ? d.tag : (/^<([a-z][\w-]*)/i.exec(html)?.[1]?.toLowerCase() ?? "element");
  const attributes: Record<string, string> =
    d.attributes && typeof d.attributes === "object" ? Object.fromEntries(Object.entries(d.attributes as Record<string, unknown>).map(([k, v]) => [k, String(v)])) : {};
  const styles: [string, string][] =
    d.styles && typeof d.styles === "object" ? Object.entries(d.styles as Record<string, string>).filter(([, v]) => v && v !== "none" && v !== "normal" && v !== "auto") : [];
  const text = String(d.text ?? "");
  const siblings = String(d.siblings ?? "");
  // The chip reads like the element's opening tag, as Claude Code shows it.
  const named = attributes.class ? ` class="${attributes.class}"` : attributes.id ? ` id="${attributes.id}"` : "";
  const element: PickedElement = { label: `<${tag}${named}>`, url: String(d.url ?? ""), selector: String(d.selector ?? ""), text, attributes, styles, html, siblings };
  const details = [
    "# Element picked in moa's Browser",
    "",
    `Page: ${element.url}`,
    `Selector: \`${element.selector}\``,
    ...(text ? ["", "## Text", text] : []),
    ...(Object.keys(attributes).length ? ["", "## Attributes", ...Object.entries(attributes).map(([k, v]) => `- ${k}: ${v}`)] : []),
    "",
    "## HTML",
    "```html",
    html,
    "```",
    ...(siblings ? ["", "## Siblings", "```html", siblings, "```"] : []),
    ...(styles.length ? ["", "## Computed styles", ...styles.map(([k, v]) => `- ${k}: ${v}`)] : []),
    "",
  ].join("\n");
  const picture = typeof d.png === "string" && d.png ? pngFile(d.png, `element-${stamp()}.png`) : undefined;
  addElement(sessionId, element, details, picture);
}

/** A screenshot of the page into the session's chat bar. Fullscreen ends,
 *  so the chat bar it lands in shows. */
export async function screenshotToChat(sessionId: string) {
  const b64 = await api.screenshot(sessionId);
  paneFor(sessionId).full = false;
  addFiles(sessionId, [pngFile(b64, `browser-${stamp()}.png`)], false);
}

/** The console's errors into the chat bar, for the agent to look at. */
export function consoleToChat(sessionId: string) {
  const p = paneFor(sessionId);
  const lines = p.console.filter((c) => c.level === "error").slice(-15);
  if (!lines.length) return;
  handBack(sessionId, `The page ${p.url} logs these errors:\n\`\`\`\n${lines.map((c) => c.text).join("\n")}\n\`\`\`\n`);
}

export async function togglePick(sessionId: string) {
  const p = paneFor(sessionId);
  const on = !p.picking;
  try {
    await api.run(sessionId, on ? "pickStart" : "pickStop");
    p.picking = on;
  } catch (e) {
    p.error = e instanceof Error ? e.message : String(e);
  }
}

// ---- agents (moa_daemon browser …) ----

interface BrowserRequest { id: string; sessionId: string; action: string; args?: string[] }

async function act(r: BrowserRequest): Promise<{ text?: string; data?: string; mime?: string }> {
  const s = tabs.sessions.find((x) => x.id === r.sessionId);
  if (!s) throw new Error("the session isn't open in moa's window");
  const p = paneFor(s.id);
  // Never opens or moves for the agent: a mark tells the user it was used.
  if (!p.open || tabs.activeId !== s.id) p.agentMark = true;
  const a = r.args ?? [];
  switch (r.action) {
    case "open": {
      if (!p.ports.length) await refreshPorts(s);
      // An agent's path is one of its dev server, whatever page shows now
      // (the address bar's path stays on the page's own site).
      let target = a[0] ?? "";
      const port = p.port || pickPort(p.ports.map((x) => x.port), 0, rememberedPort(s.projectId));
      if (target.startsWith("/") && port) target = `http://localhost:${port}${target}`;
      await openAddress(s, target);
      return { text: `opened ${p.url}` };
    }
    case "snapshot":
      return { text: await api.run(s.id, "snapshot") };
    case "click":
      return { text: await api.run(s.id, "click", [a[0] ?? ""]) };
    case "fill":
      return { text: await api.run(s.id, "fill", [a[0] ?? "", a.slice(1).join(" ")]) };
    case "screenshot":
      return { data: await api.screenshot(s.id), mime: "image/png" };
    case "back":
    case "forward":
    case "reload":
      await api.go(s.id, r.action);
      return { text: r.action };
  }
  throw new Error(`unknown action ${r.action}`);
}

async function onRequest(r: BrowserRequest) {
  // Only a window with native pages answers: a plain browser tab can't.
  if (!api.nativePane) return;
  try {
    const res = await act(r);
    await rpc.call("browser.reply", { id: r.id, ...res });
  } catch (e) {
    await rpc.call("browser.reply", { id: r.id, error: e instanceof Error ? e.message : String(e) }).catch(() => {});
  }
}

export function initBrowser() {
  api.onPageEvent(onPage);
  rpc.on("browser.request", (r: BrowserRequest) => void onRequest(r));
  onSessionRemoved((id) => {
    if (browser.panes[id]) void api.close(id);
    delete browser.panes[id];
  });
}
