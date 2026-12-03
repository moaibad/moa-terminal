import { test } from "node:test";
import assert from "node:assert/strict";
import { languageOf } from "../src/modules/files/language.ts";

test("the extension decides, wherever the file sits", () => {
  assert.equal(languageOf("core/files/dir.go"), "go");
  assert.equal(languageOf("ui/src/modules/files/store.svelte.ts"), "typescript");
  assert.equal(languageOf("FileView.svelte"), "html");
  assert.equal(languageOf("ui/package.json"), "json");
  assert.equal(languageOf("docs/features/files.md"), "markdown");
  assert.equal(languageOf("Taskfile.yml"), "yaml");
  assert.equal(languageOf("scripts/install.sh"), "shell");
  assert.equal(languageOf("app/webpane/view_darwin.h"), "cpp");
});

test("case does not matter, and nor does the folder it is in", () => {
  assert.equal(languageOf("README.MD"), "markdown");
  assert.equal(languageOf("a/b/c/Main.JAVA"), "java");
});

test("a file with no extension is known by its whole name", () => {
  assert.equal(languageOf("Dockerfile"), "dockerfile");
  assert.equal(languageOf("build/Containerfile"), "dockerfile");
  assert.equal(languageOf(".zshrc"), "shell");
  assert.equal(languageOf("Gemfile"), "ruby");
  // Dockerfile.dev is still a Dockerfile, though "dev" is no extension.
  assert.equal(languageOf("Dockerfile.dev"), "dockerfile");
});

test("anything unknown opens without colour rather than guessing", () => {
  assert.equal(languageOf("LICENSE"), "");
  assert.equal(languageOf("go.sum"), "");
  assert.equal(languageOf("notes.txt"), "");
  assert.equal(languageOf(""), "");
  assert.equal(languageOf("x/"), "");
});
