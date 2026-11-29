// The UI themes. Adding one: a CSS file under styles/themes/ (tokens under
// :root[data-theme="<id>"] and .theme-preview[data-theme="<id>"], the second
// for the picker's preview) plus one entry here. Removing one: delete both.
import "../../styles/themes/glass.css";
import "../../styles/themes/frosted.css";
import "../../styles/themes/graphite.css";
import "../../styles/themes/floating.css";
import "../../styles/themes/oled.css";

import type { TerminalColors } from "../terminal/terminal";

export interface ThemeInfo {
  id: string;
  name: string;
  /** One line under the preview in the picker. */
  description: string;
  term: TerminalColors;
}

export const defaultThemeId = "glass";

export const themes: ThemeInfo[] = [
  {
    id: "glass", name: "Glass", description: "Frosted panels over a soft glow",
    term: { background: "#0d0f15", foreground: "#e8ebf1", cursor: "#e8ebf1", selectionBackground: "#3a3f4c", black: "#1a1d26", brightBlack: "#5c6272" },
  },
  {
    id: "frosted", name: "Frosted", description: "See-through: your desktop, blurred",
    // No ground: the terminal's panel (--term-bg) tints the glass instead,
    // so the text area and the padding around it match.
    term: { background: "rgba(0, 0, 0, 0)", foreground: "#f4f6fa", cursor: "#f4f6fa", selectionBackground: "rgba(255, 255, 255, 0.22)", black: "#1a1d26", brightBlack: "#7a8193", transparent: true },
  },
  {
    id: "graphite", name: "Graphite", description: "Flat and flush, hairline borders",
    term: { background: "#121215", foreground: "#e4e4e7", cursor: "#e4e4e7", selectionBackground: "#3a3a42", black: "#1f1f23", brightBlack: "#5c5c66" },
  },
  {
    id: "floating", name: "Floating", description: "Two soft cards",
    term: { background: "#111216", foreground: "#e6e6ec", cursor: "#e6e6ec", selectionBackground: "#383a44", black: "#1c1d22", brightBlack: "#5e606c" },
  },
  {
    id: "oled", name: "OLED", description: "Pure black, the highest contrast",
    term: { background: "#000000", foreground: "#fafafa", cursor: "#fafafa", selectionBackground: "#333333", black: "#141414", brightBlack: "#666666" },
  },
];

export function themeById(id: string): ThemeInfo | undefined {
  return themes.find((t) => t.id === id);
}
