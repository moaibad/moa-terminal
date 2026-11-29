import { rpc } from "../../core/rpc";
import { appInfo, ensureDaemon } from "../../core/wails";

export const connection = $state({
  status: "connecting" as "connecting" | "connected" | "disconnected",
  error: "",
  dev: false,
  version: "",
  // True after the user stopped the daemon from the title bar: the dropped
  // connection is then expected, and the way back is Start, not Reconnect.
  stopped: false,
});

let stopping = false;

const onReady: Array<() => void> = [];

/** Register work to do every time the daemon (re)connects. */
export function onConnected(fn: () => void) {
  onReady.push(fn);
}

export async function connect() {
  connection.status = "connecting";
  connection.error = "";
  connection.stopped = false;
  stopping = false;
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
    connection.stopped = stopping;
    connection.error = stopping ? "" : "The daemon connection dropped.";
  });
}

/** Asks the daemon to end every session and exit. It stays stopped until
 *  connect() starts a new one. */
export async function stopDaemon() {
  stopping = true;
  try {
    await rpc.call("daemon.shutdown", {});
  } catch (e) {
    // A dropped socket is the expected answer (onClose settles the state);
    // an error while still connected means it refused, e.g. an older daemon.
    if (rpc.connected) {
      stopping = false;
      throw e;
    }
  }
}
