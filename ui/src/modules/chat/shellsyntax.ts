import type { HLJSApi, Language } from "highlight.js";
import bash from "highlight.js/lib/languages/bash";

// highlight.js's bash grammar knows only the shell's keywords and builtins,
// so a line like `pkill -INT -f "x"` came out with just its string coloured.
// This adds the command word (at a line start, after | ; & or "(", or after
// a keyword that starts a command: `then echo`) and its flags. No lookbehind: WKWebView on macOS 11 cannot compile it.
const shellReserved = "(?!(?:if|then|else|elif|fi|for|while|until|do|done|case|esac|function|in|select|time)\\b)";
export function shell(h: HLJSApi): Language {
  const base = bash(h);
  return {
    ...base,
    contains: [
      ...(base.contains ?? []),
      {
        begin: [
          /(?:^|[|;&(])[ \t]*/,
          /(?:(?:if|then|else|elif|while|until|do|time)[ \t]+)?/,
          new RegExp(`${shellReserved}(?![\\w./~+-]*=)[A-Za-z_./~][\\w./~+-]*`),
        ],
        beginScope: { 2: "keyword", 3: "title.function" },
        relevance: 0,
      },
      { begin: [/\s/, /--?[A-Za-z0-9][\w-]*/], beginScope: { 2: "params" }, relevance: 0 },
    ],
  };
}
