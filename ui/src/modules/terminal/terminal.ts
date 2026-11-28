// One xterm per session, kept alive for the session's whole life (also while
// the tab shows the chat view) so output is never lost and the generic
// prompt popup can read the screen. Plain TS on purpose: terminals are
// imperative widgets and must not be re-created by reactivity.
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { WebglAddon } from "@xterm/addon-webgl";
import { WebLinksAddon } from "@xterm/addon-web-links";
import { rpc } from "../../core/rpc";
import { PtyStream } from "../../core/stream";
import { openURL } from "../../core/wails";
import { onSessionRemoved } from "../tabs/store.svelte";
import { keyHandler } from "./keys";

export interface TerminalSettings { fontFamily: string; fontSize: number; scrollback: number }

const theme = {
  background: "#141416", foreground: "#e4e4e7", cursor: "#e4e4e7", selectionBackground: "#3b4261",
  black: "#1f1f23", red: "#f7768e", green: "#9ece6a", yellow: "#e0af68", blue: "#7aa2f7", magenta: "#bb9af7",
  cyan: "#7dcfff", white: "#c0caf5", brightBlack: "#565f89", brightRed: "#ff8fa3", brightGreen: "#b9f27c",
  brightYellow: "#ffc777", brightBlue: "#8db4ff", brightMagenta: "#c9a8ff", brightCyan: "#a4e2ff", brightWhite: "#ffffff",
};

class Entry {
  term: Terminal;
  fit = new FitAddon();
  el: HTMLDivElement;
  stream: PtyStream;
  webgl: WebglAddon | null = null;
  lastData = 0;
  opened = false;

  constructor(public id: string, s: TerminalSettings) {
    this.term = new Terminal({
      // Match the daemon's initial PTY size so the screen buffer is right
      // even before this terminal is ever shown.
      cols: 120,
      rows: 32,
      fontFamily: `"${s.fontFamily}", "Cascadia Mono", Consolas, monospace`,
      fontSize: s.fontSize,
      scrollback: s.scrollback,
      cursorBlink: true,
      allowProposedApi: true,
      theme,
      // ConPTY reflows on its own; telling xterm avoids double-wrapping.
      windowsPty: { backend: "conpty", buildNumber: 22621 },
    });
    this.term.loadAddon(this.fit);
    this.term.loadAddon(new WebLinksAddon((_e, uri) => openURL(uri)));
    this.term.attachCustomKeyEventHandler(keyHandler(this.term));
    this.el = document.createElement("div");
    this.el.className = "xterm-host";
    this.stream = new PtyStream(() => rpc.base, () => rpc.token, id, {
      onReplayStart: () => this.term.reset(),
      onData: (b) => {
        this.lastData = Date.now();
        this.term.write(b);
      },
    });
    this.term.onData((d) => this.stream.write(d));
    this.term.onBinary((d) => this.stream.write(Uint8Array.from(d, (c) => c.charCodeAt(0) & 0xff)));
  }

  ensureOpen() {
    if (this.opened) return;
    this.term.open(this.el);
    this.opened = true;
  }

  fitNow() {
    if (!this.el.isConnected || this.el.clientWidth === 0) return;
    try {
      this.fit.fit();
      this.stream.resize(this.term.cols, this.term.rows);
    } catch {
      // element not measurable yet
    }
  }

  setWebgl(on: boolean) {
    if (on && !this.webgl) {
      try {
        const w = new WebglAddon();
        w.onContextLoss(() => this.setWebgl(false));
        this.term.loadAddon(w);
        this.webgl = w;
      } catch {
        this.webgl = null; // DOM renderer fallback
      }
    } else if (!on && this.webgl) {
      this.webgl.dispose();
      this.webgl = null;
    }
  }

  dispose() {
    this.stream.close();
    this.setWebgl(false);
    this.term.dispose();
    this.el.remove();
  }
}

/** Free a tab's terminal when its session is removed. */
export function initTerminals() {
  onSessionRemoved((id) => terminals.dispose(id));
}

const entries = new Map<string, Entry>();
let settings: TerminalSettings = { fontFamily: "Cascadia Mono", fontSize: 14, scrollback: 10000 };

export const terminals = {
  configure(s: TerminalSettings) {
    settings = s;
  },
  ensure(id: string): Entry {
    let e = entries.get(id);
    if (!e) {
      e = new Entry(id, settings);
      entries.set(id, e);
    }
    return e;
  },
  get(id: string) {
    return entries.get(id);
  },
  /** Show a session's terminal inside container (WebGL only while visible). */
  attach(id: string, container: HTMLElement) {
    const e = this.ensure(id);
    for (const other of entries.values()) if (other !== e) other.setWebgl(false);
    if (e.el.parentElement !== container) container.replaceChildren(e.el);
    e.ensureOpen();
    e.setWebgl(true);
    requestAnimationFrame(() => {
      e.fitNow();
      e.term.focus();
    });
  },
  detach(id: string) {
    entries.get(id)?.setWebgl(false);
  },
  fit(id: string) {
    entries.get(id)?.fitNow();
  },
  focus(id: string) {
    entries.get(id)?.term.focus();
  },
  dispose(id: string) {
    entries.get(id)?.dispose();
    entries.delete(id);
  },
  reconnectAll() {
    for (const e of entries.values()) e.stream.reconnect();
  },
  /** Raw keystrokes to the session (as if typed in its terminal). */
  write(id: string, data: string) {
    this.ensure(id).stream.write(data);
  },
  /** Arrow key bytes as this TUI expects them (application cursor mode). */
  arrow(id: string, dir: "up" | "down"): string {
    const app = entries.get(id)?.term.modes.applicationCursorKeysMode;
    return (app ? "\x1bO" : "\x1b[") + (dir === "up" ? "A" : "B");
  },
  lastData(id: string): number {
    return entries.get(id)?.lastData ?? 0;
  },
  /** Last non-empty lines on screen (for the generic prompt popup). */
  screenTail(id: string, n = 14): string[] {
    const e = entries.get(id);
    if (!e) return [];
    const buf = e.term.buffer.active;
    const lines: string[] = [];
    const end = buf.baseY + e.term.rows;
    for (let y = Math.max(0, end - e.term.rows); y < end; y++) {
      lines.push(buf.getLine(y)?.translateToString(true) ?? "");
    }
    while (lines.length && lines[lines.length - 1].trim() === "") lines.pop();
    return lines.slice(-n);
  },
};
