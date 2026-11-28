import { test } from "node:test";
import assert from "node:assert/strict";
import { attachmentName, base64, pastedName, quotePath, transferFiles, withAttachments } from "../src/modules/attachments/attach.ts";

const now = new Date(2026, 10, 28, 14, 30, 5);

test("pasted images are named from the time", () => {
  assert.equal(pastedName("image/png", now), "pasted-20261128-143005.png");
  assert.equal(pastedName("image/jpeg", now), "pasted-20261128-143005.jpg");
  assert.equal(pastedName("", now), "pasted-20261128-143005.png");
});

test("attachment names", () => {
  assert.equal(attachmentName({ name: "", type: "image/png" }, true, now), "pasted-20261128-143005.png");
  assert.equal(attachmentName({ name: "image.png", type: "image/png" }, true, now), "pasted-20261128-143005.png");
  assert.equal(attachmentName({ name: "image.png", type: "image/png" }, false, now), "image.png");
  assert.equal(attachmentName({ name: "report.pdf", type: "application/pdf" }, true, now), "report.pdf");
});

test("appended text quotes paths with spaces", () => {
  const a = String.raw`C:\Users\me\.moa\state\attachments\2026-11-28\ab12cd34-shot.png`;
  const b = String.raw`C:\Users\John Doe\.moa\state\attachments\2026-11-28\ab12cd34-my file.pdf`;
  assert.equal(quotePath(a), a);
  assert.equal(quotePath(b), `"${b}"`);
  assert.equal(withAttachments("  look at this ", [a, b]), `look at this\n${a}\n"${b}"`);
  assert.equal(withAttachments("", [a]), a);
  assert.equal(withAttachments("just text", []), "just text");
});

test("files from paste and drop data", () => {
  const f = { name: "x.png" } as File;
  const files = { length: 1, 0: f };
  assert.deepEqual(transferFiles({ files, getData: () => "" }, true), [f]);
  // Copied cells come with text and a picture: keep it a text paste.
  assert.deepEqual(transferFiles({ files, getData: () => "A1\tB1" }, true), []);
  assert.deepEqual(transferFiles({ files, getData: () => "dropped text" }, false), [f]);
  const items = { length: 2, 0: { kind: "string", getAsFile: () => null }, 1: { kind: "file", getAsFile: () => f } };
  assert.deepEqual(transferFiles({ files: { length: 0 }, items }, false), [f]);
  assert.deepEqual(transferFiles(null, true), []);
});

test("base64 matches Buffer", () => {
  const bytes = new Uint8Array(100_000).map((_, i) => i * 7);
  assert.equal(base64(bytes), Buffer.from(bytes).toString("base64"));
});
