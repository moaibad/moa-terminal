import { Marked } from "marked";
import DOMPurify from "dompurify";
import hljs from "highlight.js/lib/core";
import bash from "highlight.js/lib/languages/bash";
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

const langs = { bash, sh: bash, shell: bash, css, diff, go, javascript, js: javascript, json, markdown, md: markdown, powershell, ps1: powershell, python, py: python, sql, typescript, ts: typescript, tsx: typescript, jsx: javascript, xml, html: xml, svelte: xml, yaml, yml: yaml };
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
  },
});

// Agent output is untrusted and lands in the window that holds the chat bar
// and the session controls, so nothing interactive or styled may get
// through: a form or button could post or trigger page actions, and style
// could overlay a fake dialog. (The code block's Copy is a span for this
// reason; ChatView handles its clicks.)
const forbidTags = ["form", "button", "input", "textarea", "select", "option", "optgroup", "fieldset", "label", "dialog", "style", "iframe", "object", "embed"];
const forbidAttr = ["style", "action", "formaction", "method", "enctype", "form", "popover", "popovertarget", "popovertargetaction", "command", "commandfor", "autofocus"];

/** Markdown → sanitized HTML (agent output is untrusted text). */
export function renderMarkdown(src: string): string {
  const html = md.parse(src, { async: false }) as string;
  return DOMPurify.sanitize(html, { FORBID_TAGS: forbidTags, FORBID_ATTR: forbidAttr });
}
