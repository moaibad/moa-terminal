import { rpc } from "../../core/rpc";
import { appInfo, ensureDaemon } from "../../core/wails";

export const connection = $state({
  status: "connecting" as "connecting" | "connected" | "disconnected",
  error: "",
  dev: false,
  version: "",
});

const onReady: Array<() => void> = [];

/** Register work to do every time the daemon (re)connects. */
export function onConnected(fn: () => void) {
  onReady.push(fn);
}

export async function connect() {
  connection.status = "connecting";
  connection.error = "";
  try {
    const info = await appInfo().catch(() => null);
    if (info) {
      connection.dev = info.dev;
      connection.version = info.version;
    }
    const d = await ensureDaemon();
    await rpc.connect(d.url, d.token);
    await rpc.call("hello", { protocolVersion: 1, client: "moa-ui" });
    connection.status = "connected";
    for (const fn of onReady) {
      try {
        fn();
      } catch (e) {
        console.error(e);
      }
    }
  } catch (e) {
    connection.status = "disconnected";
    connection.error = e instanceof Error ? e.message : String(e);
  }
}

export function initConnection() {
  rpc.onClose(() => {
    connection.status = "disconnected";
    connection.error = "The daemon connection dropped.";
  });
}
