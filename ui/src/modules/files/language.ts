// Which language a file is, from its name alone. Kept apart from the
// editor so the mapping can be tested without loading CodeMirror, and so
// adding a language is one line here and one in editor.ts.

/** The language names editor.ts knows how to load. "" is no language:
 *  the file still opens, just without colour. */
export type Lang =
  | ""
  | "cpp" | "css" | "dockerfile" | "go" | "html" | "java" | "javascript" | "json"
  | "jsx" | "lua" | "markdown" | "php" | "powershell" | "python" | "ruby" | "rust"
  | "shell" | "sql" | "toml" | "tsx" | "typescript" | "xml" | "yaml";

// By extension, lower case and without the dot.
const byExt: Record<string, Lang> = {
  bash: "shell", c: "cpp", cc: "cpp", cjs: "javascript", cpp: "cpp", cs: "java",
  css: "css", cxx: "cpp", go: "go", h: "cpp", hpp: "cpp", htm: "html", html: "html",
  java: "java", js: "javascript", json: "json", jsonc: "json", jsx: "jsx",
  kt: "java", less: "css", lua: "lua", markdown: "markdown", md: "markdown",
  mjs: "javascript", mts: "typescript", php: "php", ps1: "powershell", psm1: "powershell",
  py: "python", pyi: "python", rb: "ruby", rs: "rust", sass: "css", scss: "css",
  sh: "shell", sql: "sql", svg: "xml", toml: "toml", ts: "typescript", tsx: "tsx",
  xml: "xml", yaml: "yaml", yml: "yaml", zsh: "shell",
  // Svelte and Vue are HTML with script and style blocks, which is what
  // the HTML parser already handles; its own parser is not worth a package.
  svelte: "html", vue: "html",
};

// By whole name, for the files that carry no extension at all.
const byName: Record<string, Lang> = {
  ".bash_profile": "shell", ".bashrc": "shell", ".zshrc": "shell",
  "containerfile": "dockerfile", dockerfile: "dockerfile",
  gemfile: "ruby", rakefile: "ruby", vagrantfile: "ruby",
};

/** The language for a path, or "" when nothing fits. The path may be a
 *  full relative path; only its last segment is looked at. */
export function languageOf(path: string): Lang {
  const base = (path.split("/").pop() ?? "").toLowerCase();
  if (!base) return "";
  if (byName[base]) return byName[base];
  // "Dockerfile.dev" and ".gitignore" both end in something that is not
  // an extension in the usual sense, so the whole name is tried first.
  const dot = base.lastIndexOf(".");
  if (dot <= 0) return byName[base] ?? "";
  const stem = base.slice(0, dot);
  return byExt[base.slice(dot + 1)] ?? byName[stem] ?? "";
}
