// What the Browser's address bar (and an agent's `browser open`) takes:
// a path of the session's dev server ("/settings"), a local address
// ("localhost:3000"), a host ("example.com"), a full URL, or else words to
// search for.

const LOCAL = /^(localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\])(:\d+)?(\/.*)?$/i;

/** The URL to load for what was typed. `current` is the page shown (its
 *  origin serves a path); `port` the session's dev server, used when no
 *  http page shows yet. */
export function resolveUrl(input: string, current = "", port = 0): string {
  const s = input.trim();
  if (!s) return "";
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(s) || /^(about|data|file):/i.test(s)) return s;
  if (s.startsWith("/")) {
    const base = /^https?:\/\//i.test(current) ? new URL(current).origin : port ? `http://localhost:${port}` : "";
    return base ? base + s : "";
  }
  if (/^:\d+(\/.*)?$/.test(s)) return `http://localhost${s}`;
  if (LOCAL.test(s)) return `http://${s}`;
  // A host: no spaces and a dot (example.com, docs.rs/serde).
  if (!/\s/.test(s) && /^[^/]+\.[a-z]{2,}(:\d+)?(\/.*)?$/i.test(s)) return `https://${s}`;
  return `https://www.google.com/search?q=${encodeURIComponent(s)}`;
}

/** The dev server port to show first: the one shown last if it is still
 *  open, else a remembered one, else the lowest. */
export function pickPort(ports: number[], last = 0, remembered = 0): number {
  if (last && ports.includes(last)) return last;
  if (remembered && ports.includes(remembered)) return remembered;
  return ports.length ? Math.min(...ports) : 0;
}
