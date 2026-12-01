// One xterm per session, kept alive for the session's whole life (also while
// the tab shows the chat view) so output is never lost and the generic
// prompt popup can read the screen. Plain TS on purpose: terminals are
// imperative widgets and must not be re-created by reactivity.
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { WebglAddon } from "@xterm/addon-webgl";
import { WebLinksAddon } from "@xterm/addon-web-links";
import { isWindows } from "../../core/platform";
import { rpc } from "../../core/rpc";
import { PtyStream } from "../../core/stream";
import { openURL } from "../../core/wails";
import { onSessionRemoved } from "../tabs/store.svelte";
import { keyHandler } from "./keys";
import { guessSize, loadFit, saveFit, type Fit } from "./size";

export interface TerminalSettings { fontFamily: string; fontSize: number; scrollback: number }

// The ANSI colors stay the same in every UI theme: agents' TUIs pick them
// and must stay legible. The theme only sets the ground colors.
const ansi = {
  red: "#f7768e", green: "#9ece6a", yellow: "#e0af68", blue: "#7aa2f7", magenta: "#bb9af7",
  cyan: "#7dcfff", white: "#c0caf5", brightRed: "#ff8fa3", brightGreen: "#b9f27c",
  brightYellow: "#ffc777", brightBlue: "#8db4ff", brightMagenta: "#c9a8ff", brightCyan: "#a4e2ff", brightWhite: "#ffffff",
};

export interface TerminalColors {
  background: string; foreground: string; cursor: string; selectionBackground: string; black: string; brightBlack: string;
  /** A see-through theme (Frosted): xterm paints no ground of its own, so the
   *  panel's glass shows behind the text. Off elsewhere, because it costs
   *  xterm its subpixel text rendering on Windows. */
  transparent?: boolean;
}

let colors: TerminalColors = {
  background: "#121215", foreground: "#e4e4e7", cursor: "#e4e4e7", selectionBackground: "#3a3a42", black: "#1f1f23", brightBlack: "#5c5c66",
};

function theme() {
  const { transparent: _, ...ground } = colors;
  return { ...ansi, ...ground };
}

function fontFamily(s: TerminalSettings): string {
  return `"${s.fontFamily}", "Cascadia Mono", Consolas, monospace`;
}

class Entry {
  term: Terminal;
  fit = new FitAddon();
  el: HTMLDivElement;
  stream: PtyStream;
  webgl: WebglAddon | null = null;
  lastData = 0;
  opened = false;
  fitTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(public id: string, s: TerminalSettings) {
    this.term = new Terminal({
      // Replaced by sizeHidden() right away; only a fallback.
      cols: 120,
      rows: 32,
      fontFamily: fontFamily(s),
      fontSize: s.fontSize,
      scrollback: s.scrollback,
      cursorBlink: true,
      allowProposedApi: true,
      theme: theme(),
      allowTransparency: !!colors.transparent,
      // ConPTY reflows on its own; telling xterm avoids double-wrapping.
      // A Unix PTY does not, so xterm must keep its own reflow there.
      ...(isWindows ? { windowsPty: { backend: "conpty" as const, buildNumber: 22621 } } : {}),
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
      recordFit(this);
    } catch {
      // element not measurable yet
    }
  }

  /** A size for a terminal that is not on screen, so the agent's PTY (and
   *  the replayed screen menus are parsed from) wraps like it will look. */
  sizeHidden(force = false) {
    const g = guessSize(frame, lastFit, settings.fontSize, fontFamily(settings));
    if (!g) {
      if (force) this.stream.resize(this.term.cols, this.term.rows);
      return;
    }
    if (!force && g.cols === this.term.cols && g.rows === this.term.rows) return;
    this.term.resize(g.cols, g.rows);
    this.stream.resize(g.cols, g.rows);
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
    clearTimeout(this.fitTimer);
    this.stream.close();
    this.setWebgl(false);
    this.term.dispose();
    this.el.remove();
  }
}

// Long enough to outlast the gaps between a resize animation's frames, short
// enough that a finished drag-resize refits without a visible wait.
const FIT_SETTLE_MS = 90;

const entries = new Map<string, Entry>();
let settings: TerminalSettings = { fontFamily: "Cascadia Mono", fontSize: 14, scrollback: 10000 };
let frame: HTMLElement | null = null; // the area a terminal fills when shown
let visibleId = "";
let lastFit: Fit | null = loadFit();

// The cell size of a fitted terminal makes later guesses exact.
function recordFit(e: Entry) {
  const screen = e.el.querySelector<HTMLElement>(".xterm-screen");
  if (!frame || !screen || !e.term.cols || !e.term.rows) return;
  lastFit = {
    cols: e.term.cols, rows: e.term.rows, w: frame.clientWidth, h: frame.clientHeight,
    cellW: screen.clientWidth / e.term.cols, cellH: screen.clientHeight / e.term.rows, font: `${settings.fontSize} ${fontFamily(settings)}`,
  };
  saveFit(lastFit);
}

function sizeAllHidden() {
  for (const e of entries.values()) if (e.id !== visibleId) e.sizeHidden();
}

/** Free a tab's terminal when its session is removed. */
export function initTerminals() {
  onSessionRemoved((id) => terminals.dispose(id));
  let t: ReturnType<typeof setTimeout> | undefined;
  window.addEventListener("resize", () => {
    clearTimeout(t);
    t = setTimeout(sizeAllHidden, 250);
  });
}

export const terminals = {
  /** Applies the config's terminal settings, also to open terminals (a
   *  terminal may exist before config.get answers, and Reload changes it). */
  configure(s: TerminalSettings) {
    const same = s.fontFamily === settings.fontFamily && s.fontSize === settings.fontSize && s.scrollback === settings.scrollback;
    settings = { ...s };
    if (same) return;
    for (const e of entries.values()) {
      e.term.options.fontFamily = fontFamily(s);
      e.term.options.fontSize = s.fontSize;
      e.term.options.scrollback = s.scrollback;
      // The new cell size is measured on the next render.
      if (e.id === visibleId) requestAnimationFrame(() => e.fitNow());
      else e.sizeHidden();
    }
  },
  /** Ground colors of the UI theme, also for terminals already open. */
  setColors(c: TerminalColors) {
    colors = { ...c };
    for (const e of entries.values()) {
      e.term.options.allowTransparency = !!c.transparent;
      e.term.options.theme = theme();
    }
  },
  /** The element a shown terminal fills, used to size hidden ones. */
  setFrame(el: HTMLElement | null) {
    frame = el;
    if (el) sizeAllHidden();
  },
  ensure(id: string): Entry {
    let e = entries.get(id);
    if (!e) {
      e = new Entry(id, settings);
      entries.set(id, e);
      // The stream sends this once it opens, before the tab is ever shown.
      e.sizeHidden(true);
    }
    return e;
  },
  get(id: string) {
    return entries.get(id);
  },
  /** Show a session's terminal inside container (WebGL only while visible). */
  attach(id: string, container: HTMLElement) {
    const e = this.ensure(id);
    visibleId = id;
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
    if (visibleId === id) visibleId = "";
    entries.get(id)?.setWebgl(false);
  },
  /** Fits a shown terminal once its size stops changing. A window zoom
   *  animates the frame (dozens of sizes in a few hundred ms); fitting each
   *  one resized the PTY each time, and the agent cleared and redrew its
   *  whole screen for every one of them, so the terminal flickered. */
  fit(id: string) {
    const e = entries.get(id);
    if (!e) return;
    clearTimeout(e.fitTimer);
    e.fitTimer = setTimeout(() => e.fitNow(), FIT_SETTLE_MS);
  },
  focus(id: string) {
    entries.get(id)?.term.focus();
  },
  dispose(id: string) {
    entries.get(id)?.dispose();
    entries.delete(id);
    if (visibleId === id) visibleId = "";
  },
  reconnectAll() {
    for (const e of entries.values()) e.stream.reconnect();
  },
  /** Raw keystrokes to the session (as if typed in its terminal). Does
   *  nothing once the tab is gone: a late menu pick must not open a new
   *  stream to a removed session. */
  write(id: string, data: string) {
    entries.get(id)?.stream.write(data);
  },
  /** Resolves once xterm has parsed everything received so far, so a
   *  screen read sees the latest output. */
  flush(id: string): Promise<void> {
    const e = entries.get(id);
    if (!e) return Promise.resolve();
    return new Promise((resolve) => {
      const t = setTimeout(resolve, 500);
      e.term.write("", () => {
        clearTimeout(t);
        resolve();
      });
    });
  },
  /** Arrow key bytes as this TUI expects them (application cursor mode). */
  arrow(id: string, dir: "up" | "down" | "left" | "right"): string {
    const app = entries.get(id)?.term.modes.applicationCursorKeysMode;
    return (app ? "\x1bO" : "\x1b[") + { up: "A", down: "B", right: "C", left: "D" }[dir];
  },
  lastData(id: string): number {
    return entries.get(id)?.lastData ?? 0;
  },
  /** The last n lines that have anything on them — the window the daemon's
   *  own checks read (core/sessions/screen.go returns non-blank lines). A
   *  TUI that pads the inside of its frame with blank rows would otherwise
   *  push its menu out of a window counted in raw lines: in a tall terminal
   *  claude's "Review your answers" sat above it (2026-12-01). */
  screenLines(id: string, n = 6): string[] {
    return terminals.screenTail(id, Math.max(n * 8, 48)).filter((l) => l.trim() !== "").slice(-n);
  },
  /** Last lines on screen, blank rows between them kept: a menu's options
   *  are told from their descriptions by where the blanks fall. */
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
