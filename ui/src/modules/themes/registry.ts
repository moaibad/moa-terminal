// The UI themes. Adding one: a CSS file under styles/themes/ (tokens under
// :root[data-theme="<id>"]) plus one entry here. Removing one: delete both.
import "../../styles/themes/glass.css";
import "../../styles/themes/graphite.css";
import "../../styles/themes/floating.css";
import "../../styles/themes/oled.css";

import type { TerminalColors } from "../terminal/terminal";

export interface ThemeInfo {
  id: string;
  name: string;
  /** Two colors for the picker's swatch: background and panel. */
  swatch: [string, string];
  term: TerminalColors;
}

export const defaultThemeId = "glass";

export const themes: ThemeInfo[] = [
  {
    id: "glass", name: "Glass", swatch: ["#0a0c12", "#2a2e38"],
    term: { background: "#0d0f15", foreground: "#e8ebf1", cursor: "#e8ebf1", selectionBackground: "#3a3f4c", black: "#1a1d26", brightBlack: "#5c6272" },
  },
  {
    id: "graphite", name: "Graphite", swatch: ["#16161a", "#2c2c32"],
    term: { background: "#121215", foreground: "#e4e4e7", cursor: "#e4e4e7", selectionBackground: "#3a3a42", black: "#1f1f23", brightBlack: "#5c5c66" },
  },
  {
    id: "floating", name: "Floating", swatch: ["#0c0d10", "#25262c"],
    term: { background: "#111216", foreground: "#e6e6ec", cursor: "#e6e6ec", selectionBackground: "#383a44", black: "#1c1d22", brightBlack: "#5e606c" },
  },
  {
    id: "oled", name: "OLED", swatch: ["#000000", "#262626"],
    term: { background: "#000000", foreground: "#fafafa", cursor: "#fafafa", selectionBackground: "#333333", black: "#141414", brightBlack: "#666666" },
  },
];

export function themeById(id: string): ThemeInfo | undefined {
  return themes.find((t) => t.id === id);
}
