import { test } from "node:test";
import assert from "node:assert/strict";
import hljs from "highlight.js/lib/core";
import { shell } from "../src/modules/chat/shellsyntax.ts";

hljs.registerLanguage("sh", shell);
const html = (code: string) => hljs.highlight(code, { language: "sh" }).value;
const commands = (code: string) => [...html(code).matchAll(/<span class="hljs-title function_">([^<]*)<\/span>/g)].map((m) => m[1]);
const flags = (code: string) => [...html(code).matchAll(/<span class="hljs-params">([^<]*)<\/span>/g)].map((m) => m[1]);

test("the command words of a pipeline are coloured", () => {
  assert.deepEqual(commands(`ps -ax | grep -E "moa" | grep -v grep`), ["ps", "grep", "grep"]);
  assert.deepEqual(commands("cd /tmp && npm install; ./run.sh"), ["cd", "npm", "./run.sh"]);
});

test("flags are coloured, the string stays a string", () => {
  assert.deepEqual(flags(`pkill -INT -f "moa_daemon serve"`), ["-INT", "-f"]);
  assert.match(html(`pkill -INT -f "moa_daemon serve"`), /hljs-string/);
  assert.deepEqual(flags("git commit --amend -m x"), ["--amend", "-m"]);
});

test("keywords and assignments are not taken for commands", () => {
  assert.deepEqual(commands("if true; then echo hi; fi"), ["true", "echo"]);
  assert.deepEqual(commands("FOO=1 make build"), []);
  assert.match(html("if true; then echo hi; fi"), /hljs-keyword">if/);
});
