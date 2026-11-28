// Terminal size for tabs whose terminal is not on screen. The agent's PTY
// must still match what the terminal will look like: TUIs wrap and lay out
// menus for the PTY size, and menu cards are parsed from that screen.

/** A fitted terminal's size and the frame it filled. */
export interface Fit { cols: number; rows: number; w: number; h: number; cellW: number; cellH: number; font: string }

// Mirrors TerminalView (.term padding: 6px top, 8px left) and the fit
// addon, which keeps 14px for the scrollbar.
const PAD_X = 8 + 14;
const PAD_Y = 6;
const KEY = "moa.termFit";

/** Columns and rows that fit a w×h frame with the given cell size. */
export function cellsFor(w: number, h: number, cellW: number, cellH: number): { cols: number; rows: number } | null {
  if (!(w > 0 && h > 0 && cellW > 0 && cellH > 0)) return null;
  return { cols: Math.max(20, Math.floor((w - PAD_X) / cellW)), rows: Math.max(5, Math.floor((h - PAD_Y) / cellH)) };
}

let measured: { font: string; w: number } | null = null;

// Before any terminal was ever fitted: the font's advance width, and a line
// height a bit above xterm's so the guess errs on fewer rows.
function estimateCell(fontSize: number, family: string): { w: number; h: number } {
  const font = `${fontSize}px ${family}`;
  if (measured?.font !== font) {
    const ctx = document.createElement("canvas").getContext("2d");
    let w = fontSize * 0.6;
    if (ctx) {
      ctx.font = font;
      w = ctx.measureText("W".repeat(40)).width / 40 || w;
    }
    measured = { font, w };
  }
  return { w: measured.w, h: Math.ceil(fontSize * 1.25) };
}

/** The best size for a hidden terminal: the last fit when the frame has not
 *  changed, else computed from the frame; the last fit without a frame. */
export function guessSize(frame: HTMLElement | null, last: Fit | null, fontSize: number, family: string): { cols: number; rows: number } | null {
  const font = `${fontSize} ${family}`;
  const fit = last && last.font === font ? last : null;
  const w = frame?.clientWidth ?? 0;
  const h = frame?.clientHeight ?? 0;
  if (!w || !h) return last ? { cols: last.cols, rows: last.rows } : null;
  if (fit && fit.w === w && fit.h === h) return { cols: fit.cols, rows: fit.rows };
  if (fit) return cellsFor(w, h, fit.cellW, fit.cellH);
  const cell = estimateCell(fontSize, family);
  return cellsFor(w, h, cell.w, cell.h);
}

export function loadFit(): Fit | null {
  try {
    const f = JSON.parse(localStorage.getItem(KEY) ?? "null");
    return f && f.cols > 0 && f.rows > 0 ? f : null;
  } catch {
    return null;
  }
}

export function saveFit(f: Fit) {
  try {
    localStorage.setItem(KEY, JSON.stringify(f));
  } catch {
    // storage unavailable: the guess just starts from the frame next time
  }
}
