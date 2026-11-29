<script lang="ts">
  // Small inline stroke icons (no icon font to load).
  const paths: Record<string, string> = {
    "sidebar": "M4 4h16v16H4z M9 4v16",
    "chevron-right": "M9 6l6 6-6 6",
    "chevron-down": "M6 9l6 6 6-6",
    "chevron-up": "M6 15l6-6 6 6",
    "maximize": "M4 9V4h5 M20 9V4h-5 M4 15v5h5 M20 15v5h-5",
    "minimize": "M9 4v5H4 M15 4v5h5 M9 20v-5H4 M15 20v-5h5",
    "x": "M18 6L6 18 M6 6l12 12",
    "plus": "M12 5v14 M5 12h14",
    "play": "M7 4v16l13-8z",
    "history": "M12 8v4l3 2 M3.05 11a9 9 0 1 1 .5 4 M3 4v5h5",
    "folder": "M4 6h5l2 2h9v10H4z",
    "refresh": "M20 11a8 8 0 1 0-2.3 5.7 M20 4v7h-7",
    "message": "M4 5h16v11H8l-4 4z",
    "terminal": "M5 7l5 5-5 5 M12 17h7",
    "send": "M4 12l16-8-6 16-2-7z",
    "stop": "M7 7h10v10H7z",
    "keyboard": "M3 6h18v12H3z M7 10h.01 M11 10h.01 M15 10h.01 M7 14h10",
    "check": "M5 12l5 5L20 7",
    "alert": "M12 9v4 M12 17h.01 M10.3 3.9L2 18a2 2 0 0 0 1.7 3h16.6a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z",
    "loader": "M12 3a9 9 0 1 0 9 9",
    "copy": "M8 8h12v12H8z M16 8V4H4v12h4",
    "arrow-down": "M12 5v14 M6 13l6 6 6-6",
    "arrow-left": "M19 12H5 M11 6l-6 6 6 6",
    "arrow-right": "M5 12h14 M13 6l6 6-6 6",
    "globe": "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18 M3 12h18 M12 3c2.5 2.7 3.8 5.7 3.8 9s-1.3 6.3-3.8 9 M12 3c-2.5 2.7-3.8 5.7-3.8 9s1.3 6.3 3.8 9",
    "globe-off": "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18 M3 12h18 M12 3c2.5 2.7 3.8 5.7 3.8 9s-1.3 6.3-3.8 9 M12 3c-2.5 2.7-3.8 5.7-3.8 9s1.3 6.3 3.8 9 M3 3l18 18",
    "camera": "M4 8h3l2-3h6l2 3h3v11H4z M12 10.5a3 3 0 1 0 0 6a3 3 0 1 0 0-6",
    // A mouse pointer, picking an element on a page: Lucide's
    // mouse-pointer-2 (ISC licence).
    "pointer": "M4.037 4.688a.495.495 0 0 1 .651-.651l16 6.5a.5.5 0 0 1-.063.947l-6.124 1.58a2 2 0 0 0-1.438 1.435l-1.579 6.126a.5.5 0 0 1-.947.063z",
    "crosshair": "M12 4a8 8 0 1 0 0 16a8 8 0 1 0 0-16 M12 1v5 M12 18v5 M1 12h5 M18 12h5",
    "code": "M8 8l-4 4 4 4 M16 8l4 4-4 4 M13.5 5l-3 14",
    "external": "M14 4h6v6 M20 4l-9 9 M18 14v6H4V6h6",
    "circle-check": "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z M8 12l3 3 5-6",
    "search": "M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14z M21 21l-5-5",
    "pencil": "M4 20h4L19 9l-4-4L4 16z M14 6l4 4",
    "trash": "M4 7h16 M10 11v6 M14 11v6 M6 7l1 13h10l1-13 M9 7V4h6v3",
    // Three small rings: dots drawn with "h.01" vanish at this stroke width.
    "more": "M5 11a1 1 0 1 0 0 2a1 1 0 1 0 0-2 M12 11a1 1 0 1 0 0 2a1 1 0 1 0 0-2 M19 11a1 1 0 1 0 0 2a1 1 0 1 0 0-2",
    "gauge": "m12 14 4-4M3.34 19a10 10 0 1 1 17.32 0",
    "paperclip": "M21.4 11.1l-9.2 9.2a6 6 0 0 1-8.5-8.5l8.6-8.6a4 4 0 0 1 5.7 5.7l-8.6 8.6a2 2 0 0 1-2.8-2.8l8.5-8.5",
    "file": "M14 3H6v18h12V7z M14 3v4h4",
    "settings": "M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1A1.7 1.7 0 0 0 9 19.4a1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1A1.7 1.7 0 0 0 19.4 9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z",
    "folder-plus": "M4 6h5l2 2h9v10H4z M12 11v4 M10 13h4",
    "collapse": "M7 4l5 5 5-5 M7 20l5-5 5 5",
    "palette": "M12 3a9 9 0 0 0 0 18c1.1 0 1.7-.8 1.7-1.7 0-.5-.2-.9-.5-1.2-.3-.3-.5-.7-.5-1.2 0-.9.8-1.7 1.7-1.7H16a5 5 0 0 0 5-5c0-4-4-7.2-9-7.2z M7.5 11.5h.01 M10 7.5h.01 M14.5 7.5h.01",
  };
  let { name, size = 16, spin = false }: { name: string; size?: number; spin?: boolean } = $props();
</script>

<svg
  class:spin
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="1.8"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  <path d={paths[name] ?? ""} />
</svg>

<style>
  svg { flex: none; vertical-align: -3px; }
  .spin { animation: spin 0.9s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
</style>
