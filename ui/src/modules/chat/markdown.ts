import { Marked } from "marked";
import DOMPurify from "dompurify";
import hljs from "highlight.js/lib/core";
import css from "highlight.js/lib/languages/css";
import diff from "highlight.js/lib/languages/diff";
import go from "highlight.js/lib/languages/go";
import javascript from "highlight.js/lib/languages/javascript";
import json from "highlight.js/lib/languages/json";
import markdown from "highlight.js/lib/languages/markdown";
import powershell from "highlight.js/lib/languages/powershell";
import python from "highlight.js/lib/languages/python";
import sql from "highlight.js/lib/languages/sql";
import typescript from "highlight.js/lib/languages/typescript";
import xml from "highlight.js/lib/languages/xml";
import yaml from "highlight.js/lib/languages/yaml";
import { imageAllowed, opensInBrowser } from "./links";
import { Lru } from "./lru";
import { shell } from "./shellsyntax";

const langs = { bash: shell, sh: shell, shell, zsh: shell, console: shell, css, diff, go, javascript, js: javascript, json, markdown, md: markdown, powershell, ps1: powershell, python, py: python, sql, typescript, ts: typescript, tsx: typescript, jsx: javascript, xml, html: xml, svelte: xml, yaml, yml: yaml };
for (const [name, fn] of Object.entries(langs)) hljs.registerLanguage(name, fn);

function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!);
}

export function highlight(code: string, lang = ""): string {
  const l = lang.toLowerCase();
  if (l && hljs.getLanguage(l)) {
    try {
      return hljs.highlight(code, { language: l, ignoreIllegals: true }).value;
    } catch {
      // fall through
    }
  }
  return escapeHtml(code);
}

const md = new Marked({
  gfm: true,
  breaks: true,
  renderer: {
    code({ text, lang }) {
      const l = (lang ?? "").split(/\s/)[0];
      return `<div class="code"><div class="code-head"><span>${escapeHtml(l)}</span><span class="copy" data-copy role="button" tabindex="0">Copy</span></div><pre><code class="hljs">${highlight(text, l)}</code></pre></div>`;
    },
    // A task list keeps its state as a mark: the sanitizer allows no inputs.
    checkbox({ checked }) {
      return `<span class="task${checked ? " done" : ""}" aria-label="${checked ? "done" : "to do"}">${checked ? "☑" : "☐"}</span> `;
    },
  },
});

// Agent output is untrusted and lands in the window that holds the chat bar
// and the session controls, so nothing interactive or styled may get
// through: a form or button could post or trigger page actions, and style
// could overlay a fake dialog. (The code block's Copy is a span for this
// reason; ChatView handles its clicks.)
const forbidTags = ["form", "button", "input", "textarea", "select", "option", "optgroup", "fieldset", "label", "dialog", "style", "iframe", "object", "embed"];
const forbidAttr = ["style", "action", "formaction", "method", "enctype", "form", "popover", "popovertarget", "popovertargetaction", "command", "commandfor", "autofocus"];

function plainSpan(text: string, title: string): HTMLSpanElement {
  const s = document.createElement("span");
  s.className = "file-link";
  s.textContent = text;
  if (title) s.title = title;
  return s;
}

// fixLinks keeps the browser from loading or opening what it shouldn't
// (see links.ts): a remote image becomes a link to it, a local link text.
function fixLinks(root: DocumentFragment) {
  for (const img of Array.from(root.querySelectorAll("img"))) {
    const src = img.getAttribute("src") ?? "";
    if (imageAllowed(src)) {
      img.classList.add("md-img");
      continue;
    }
    const label = img.getAttribute("alt") || src;
    if (opensInBrowser(src)) {
      const a = document.createElement("a");
      a.href = src;
      a.textContent = `🖼 ${label}`;
      img.replaceWith(a);
    } else {
      img.replaceWith(plainSpan(label, src));
    }
  }
  for (const a of Array.from(root.querySelectorAll("a"))) {
    const href = a.getAttribute("href") ?? "";
    if (!opensInBrowser(href)) a.replaceWith(plainSpan(a.textContent ?? "", href));
  }
}

function render(src: string): string {
  const html = md.parse(src, { async: false }) as string;
  const frag = DOMPurify.sanitize(html, { FORBID_TAGS: forbidTags, FORBID_ATTR: forbidAttr, RETURN_DOM_FRAGMENT: true });
  fixLinks(frag);
  const box = document.createElement("div");
  box.append(frag);
  return box.innerHTML;
}

// A full reset re-renders every message: parsing and highlighting the same
// text again is most of that cost.
const cache = new Lru<string, string>(400);
const MAX_CACHED = 200_000;

/** Markdown → sanitized HTML (agent output is untrusted text). */
export function renderMarkdown(src: string): string {
  const hit = cache.get(src);
  if (hit !== undefined) return hit;
  const out = render(src);
  if (src.length <= MAX_CACHED) cache.set(src, out);
  return out;
}
