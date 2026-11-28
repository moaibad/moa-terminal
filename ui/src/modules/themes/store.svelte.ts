import { layout, onLayoutLoaded, rememberTheme } from "../layout/store.svelte";
import { terminals } from "../terminal/terminal";
import { defaultThemeId, themeById, type ThemeInfo } from "./registry";

// The daemon keeps the pick (ui.json). localStorage only paints the right
// theme before the daemon answers, so the window doesn't flash the default.
const LOCAL_KEY = "moa.theme";

export const theme = $state({ id: defaultThemeId });

function apply(id: string) {
  const t: ThemeInfo = themeById(id) ?? themeById(defaultThemeId)!;
  theme.id = t.id;
  document.documentElement.dataset.theme = t.id;
  localStorage.setItem(LOCAL_KEY, t.id);
  terminals.setColors(t.term);
}

export function initThemes() {
  apply(localStorage.getItem(LOCAL_KEY) ?? defaultThemeId);
  onLayoutLoaded(() => {
    if (layout.theme && layout.theme !== theme.id) apply(layout.theme);
  });
}

export function pickTheme(id: string) {
  apply(id);
  rememberTheme(theme.id);
}
