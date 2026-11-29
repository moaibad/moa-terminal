// Calls into the thin Go app service (moa/app.Service) via the Wails runtime.
import { Call, Browser, Window } from "@wailsio/runtime";

export interface DaemonConn { url: string; token: string; version: string }
export interface AppInfo { version: string; dev: boolean; home: string }

const svc = "moa/app.Service.";

// Development escape hatch: opened in a plain browser (vite dev server, no
// Wails runtime) the daemon address comes from ?daemon=ws://…&token=…. Only
// a daemon started with --dev accepts localhost origins, and the token is
// still required.
function fromQuery(): DaemonConn | null {
  const q = new URLSearchParams(location.search);
  const url = q.get("daemon");
  const token = q.get("token");
  return url && token ? { url, token, version: "dev" } : null;
}

export async function ensureDaemon(): Promise<DaemonConn> {
  const q = fromQuery();
  if (q) return q;
  return (await Call.ByName(svc + "EnsureDaemon")) as DaemonConn;
}

/** Opens a folder picker and adds the folder as a project. Returns its id ("" if cancelled). */
export async function addProject(): Promise<string> {
  if (fromQuery()) return ""; // no native dialog in a plain browser
  return (await Call.ByName(svc + "AddProject")) as string;
}

/** Shows a project's folder in Explorer (by project id: the window can only
 *  open folders the config lists). A plain browser has nothing to open. */
export function openProjectFolder(projectId: string): Promise<void> {
  if (fromQuery()) return Promise.resolve();
  return Call.ByName(svc + "OpenProjectFolder", projectId) as Promise<void>;
}

export function openConfigFolder(): Promise<void> {
  if (fromQuery()) return Promise.resolve();
  return Call.ByName(svc + "OpenConfigFolder") as Promise<void>;
}

export async function appInfo(): Promise<AppInfo> {
  if (fromQuery()) return { version: "dev", dev: true, home: "" };
  return (await Call.ByName(svc + "Info")) as AppInfo;
}

export function openURL(url: string): void {
  if (fromQuery()) {
    window.open(url, "_blank");
    return;
  }
  void Browser.OpenURL(url).catch(() => window.open(url, "_blank"));
}

/** Whether this page runs in moa's own (frameless) window, which then needs
 *  the UI's title bar buttons. False in a plain browser. */
export function inAppWindow(): boolean {
  return !fromQuery();
}

export const appWindow = {
  minimise: () => void Window.Minimise().catch(() => {}),
  toggleMaximise: () => void Window.ToggleMaximise().catch(() => {}),
  close: () => void Window.Close().catch(() => {}),
  isMaximised: (): Promise<boolean> => Window.IsMaximised().catch(() => false),
  isFullscreen: (): Promise<boolean> => Window.IsFullscreen().catch(() => false),
};
