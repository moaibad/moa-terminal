// Connects again (starting a daemon if none runs) and reattaches every
// terminal: shared by the lost-connection banner and the daemon chip.
import { terminals } from "../terminal/terminal";
import { connect, connection, stopDaemon } from "./store.svelte";

export async function reconnect() {
  await connect();
  if (connection.status === "connected") terminals.reconnectAll();
}

const pause = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** Stops the daemon (every session ends) and starts a new one, e.g. to run
 *  a freshly installed build. */
export async function restartDaemon() {
  await stopDaemon();
  // The old daemon drops the socket before it exits and lets go of its
  // instance lock; a new one started before that would see it still
  // running and quit. So wait a moment, and try again if it was too soon.
  for (let i = 0; i < 6; i++) {
    await pause(i === 0 ? 800 : 1500);
    await reconnect();
    if (connection.status === "connected") return;
  }
  throw new Error(connection.error || "the new daemon did not start");
}
