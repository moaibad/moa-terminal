// Connects again (starting a daemon if none runs) and reattaches every
// terminal: shared by the lost-connection banner and the daemon chip.
import { terminals } from "../terminal/terminal";
import { connect, connection } from "./store.svelte";

export async function reconnect() {
  await connect();
  if (connection.status === "connected") terminals.reconnectAll();
}
