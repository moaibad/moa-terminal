// The file view's editor: CodeMirror 6, dressed in moa's own tokens.
//
// The colours are the ones the chat's code blocks already use
// (--hl-* in theme.css), so a Go file reads the same in the editor as it
// does in a diff the agent printed. Without that, moa would carry two
// code palettes and the themes would stop agreeing with each other.
//
// Languages are loaded on demand. Every parser in one bundle would be
// most of a megabyte of code for a file nobody opened; Vite splits each
// import() into its own chunk, which is read from disk when a file of
// that kind is first opened.
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { HighlightStyle, StreamLanguage, bracketMatching, foldGutter, foldKeymap, indentOnInput, syntaxHighlighting } from "@codemirror/language";
import { highlightSelectionMatches, search, searchKeymap } from "@codemirror/search";
import { Compartment, EditorState, type Extension } from "@codemirror/state";
import {
  EditorView, drawSelection, highlightActiveLine, highlightActiveLineGutter,
  highlightSpecialChars, keymap, lineNumbers, rectangularSelection,
} from "@codemirror/view";
import { tags as t } from "@lezer/highlight";
import type { Lang } from "./language";

/** Reconfigured when the language arrives, which is after the editor is
 *  already on screen: the file shows at once and gains colour a tick
 *  later, rather than waiting for a parser to load. */
export const language = new Compartment();
export const editable = new Compartment();

const palette = HighlightStyle.define([
  { tag: [t.keyword, t.controlKeyword, t.moduleKeyword, t.operatorKeyword, t.self], color: "var(--hl-keyword)" },
  { tag: [t.string, t.special(t.string), t.regexp, t.character], color: "var(--hl-string)" },
  { tag: [t.number, t.bool, t.null, t.integer, t.float, t.atom], color: "var(--hl-number)" },
  { tag: [t.comment, t.lineComment, t.blockComment, t.docComment], color: "var(--hl-comment)", fontStyle: "italic" },
  { tag: [t.function(t.variableName), t.function(t.propertyName), t.definition(t.function(t.variableName)), t.macroName], color: "var(--hl-title)" },
  { tag: [t.typeName, t.className, t.namespace, t.standard(t.typeName), t.definition(t.typeName)], color: "var(--hl-type)" },
  { tag: [t.propertyName, t.attributeName, t.definition(t.propertyName), t.labelName], color: "var(--hl-attr)" },
  { tag: [t.variableName, t.tagName, t.special(t.variableName)], color: "var(--hl-variable)" },
  { tag: [t.meta, t.operator, t.annotation, t.processingInstruction, t.link, t.escape], color: "var(--hl-meta)" },
  { tag: [t.heading, t.strong], color: "var(--hl-title)", fontWeight: "600" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through" },
  { tag: t.inserted, color: "var(--success)" },
  { tag: t.deleted, color: "var(--danger)" },
  { tag: t.invalid, color: "var(--danger)" },
]);

// Every colour is a token, so switching theme restyles the editor with
// the rest of the window and nothing here has to know which theme it is.
const dress = EditorView.theme(
  {
    "&": { color: "var(--text)", backgroundColor: "transparent", height: "100%", fontSize: "12px" },
    "&.cm-focused": { outline: "none" },
    ".cm-scroller": { fontFamily: "var(--mono, monospace)", lineHeight: "1.6", overflow: "auto" },
    ".cm-content": { padding: "10px 0", caretColor: "var(--text)" },
    ".cm-gutters": { backgroundColor: "transparent", color: "var(--text-3)", border: "0", borderRight: "1px solid var(--border)", paddingRight: "2px" },
    ".cm-activeLineGutter": { backgroundColor: "transparent", color: "var(--text-2)" },
    ".cm-activeLine": { backgroundColor: "var(--bg-1)" },
    ".cm-cursor, .cm-dropCursor": { borderLeftColor: "var(--text)", borderLeftWidth: "2px" },
    "&.cm-focused .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection": { backgroundColor: "var(--bg-3)" },
    ".cm-selectionMatch": { backgroundColor: "var(--bg-2)" },
    "&.cm-focused .cm-matchingBracket": { backgroundColor: "var(--bg-3)", outline: "1px solid var(--border-strong)" },
    "&.cm-focused .cm-nonmatchingBracket": { color: "var(--danger)" },
    ".cm-foldPlaceholder": { backgroundColor: "var(--bg-3)", border: "0", color: "var(--text-3)" },
    // CodeMirror's find panel draws its own buttons, and they come out as
    // the browser's grey squares against moa's dark, rounded ones.
    ".cm-panels": { backgroundColor: "var(--pop-bg)", color: "var(--text)", border: "0", borderBottom: "1px solid var(--border)" },
    ".cm-panel.cm-search": { padding: "7px 10px", display: "flex", alignItems: "center", gap: "6px", flexWrap: "wrap" },
    ".cm-panel input, .cm-panel button, .cm-panel label": { fontFamily: "var(--sans)", fontSize: "12px" },
    ".cm-panel input[type=text]": {
      backgroundColor: "var(--input-bg)", border: "1px solid var(--border)", borderRadius: "7px",
      color: "var(--text)", padding: "3px 9px", outline: "none",
    },
    ".cm-panel button, .cm-panel .cm-button": {
      backgroundColor: "var(--bg-2)", backgroundImage: "none", border: "1px solid var(--border-strong)",
      borderRadius: "7px", color: "var(--text-2)", padding: "3px 9px", cursor: "pointer",
    },
    ".cm-panel button:hover, .cm-panel .cm-button:hover": { backgroundColor: "var(--bg-3)", color: "var(--text)" },
    ".cm-panel label": { color: "var(--text-3)", display: "inline-flex", alignItems: "center", gap: "4px" },
    ".cm-panel button[name=close]": { backgroundColor: "transparent", border: "0", color: "var(--text-3)", fontSize: "15px", padding: "0 6px" },
    ".cm-searchMatch": { backgroundColor: "var(--warning-bg)", outline: "1px solid var(--warning)" },
    ".cm-searchMatch.cm-searchMatch-selected": { backgroundColor: "var(--warning)", color: "var(--bg)" },
    ".cm-tooltip": { backgroundColor: "var(--pop-bg)", border: "1px solid var(--pop-border)", color: "var(--text)" },
  },
  { dark: true },
);

// Each legacy mode is imported by its own literal path. Built from a
// variable, the bundler cannot tell which one is wanted and puts every
// mode in the main chunk — which is most of what a lazy import was for.
const loaders: Record<Exclude<Lang, "">, () => Promise<Extension>> = {
  cpp: async () => (await import("@codemirror/lang-cpp")).cpp(),
  css: async () => (await import("@codemirror/lang-css")).css(),
  dockerfile: async () => StreamLanguage.define((await import("@codemirror/legacy-modes/mode/dockerfile")).dockerFile),
  go: async () => (await import("@codemirror/lang-go")).go(),
  html: async () => (await import("@codemirror/lang-html")).html(),
  java: async () => (await import("@codemirror/lang-java")).java(),
  javascript: async () => (await import("@codemirror/lang-javascript")).javascript(),
  json: async () => (await import("@codemirror/lang-json")).json(),
  jsx: async () => (await import("@codemirror/lang-javascript")).javascript({ jsx: true }),
  lua: async () => StreamLanguage.define((await import("@codemirror/legacy-modes/mode/lua")).lua),
  markdown: async () => (await import("@codemirror/lang-markdown")).markdown(),
  php: async () => (await import("@codemirror/lang-php")).php(),
  powershell: async () => StreamLanguage.define((await import("@codemirror/legacy-modes/mode/powershell")).powerShell),
  python: async () => (await import("@codemirror/lang-python")).python(),
  ruby: async () => StreamLanguage.define((await import("@codemirror/legacy-modes/mode/ruby")).ruby),
  rust: async () => (await import("@codemirror/lang-rust")).rust(),
  shell: async () => StreamLanguage.define((await import("@codemirror/legacy-modes/mode/shell")).shell),
  sql: async () => (await import("@codemirror/lang-sql")).sql(),
  toml: async () => StreamLanguage.define((await import("@codemirror/legacy-modes/mode/toml")).toml),
  tsx: async () => (await import("@codemirror/lang-javascript")).javascript({ typescript: true, jsx: true }),
  typescript: async () => (await import("@codemirror/lang-javascript")).javascript({ typescript: true }),
  xml: async () => (await import("@codemirror/lang-xml")).xml(),
  yaml: async () => (await import("@codemirror/lang-yaml")).yaml(),
};

/** The parser for a language, or nothing when there is none for it or it
 *  failed to load — an uncoloured file is better than no file. */
export async function languageFor(lang: Lang): Promise<Extension> {
  if (!lang) return [];
  try {
    return await loaders[lang]();
  } catch {
    return [];
  }
}

/** What the editor is made of. No autocompletion and no linting: this is
 *  for reading what the agent wrote and patching a line, and a box that
 *  guesses at the next word while someone reads is in the way. */
export function extensions(onChange: (text: string) => void, onSave: () => void): Extension[] {
  return [
    lineNumbers(),
    highlightActiveLineGutter(),
    highlightActiveLine(),
    highlightSpecialChars(),
    foldGutter(),
    history(),
    drawSelection(),
    rectangularSelection(),
    indentOnInput(),
    bracketMatching(),
    highlightSelectionMatches(),
    search({ top: true }),
    syntaxHighlighting(palette),
    dress,
    language.of([]),
    editable.of([]),
    keymap.of([
      { key: "Mod-s", preventDefault: true, run: () => (onSave(), true) },
      ...searchKeymap,
      ...foldKeymap,
      ...historyKeymap,
      indentWithTab,
      ...defaultKeymap,
    ]),
    EditorView.updateListener.of((u) => {
      if (u.docChanged) onChange(u.state.doc.toString());
    }),
    EditorState.allowMultipleSelections.of(true),
  ];
}
