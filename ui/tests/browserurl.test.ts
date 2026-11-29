import { test } from "node:test";
import assert from "node:assert/strict";
import { pickPort, resolveUrl } from "../src/modules/browser/url.ts";

test("the address bar takes paths, local addresses, hosts, URLs and words", () => {
  assert.equal(resolveUrl("/settings", "http://localhost:5173/app?x=1"), "http://localhost:5173/settings");
  assert.equal(resolveUrl("/settings", "", 3000), "http://localhost:3000/settings");
  assert.equal(resolveUrl("/settings", "https://example.com/a"), "https://example.com/settings");
  assert.equal(resolveUrl("/x"), "");
  assert.equal(resolveUrl("localhost:3000"), "http://localhost:3000");
  assert.equal(resolveUrl("127.0.0.1:8080/api"), "http://127.0.0.1:8080/api");
  assert.equal(resolveUrl(":5173"), "http://localhost:5173");
  assert.equal(resolveUrl("example.com"), "https://example.com");
  assert.equal(resolveUrl("docs.rs/serde"), "https://docs.rs/serde");
  assert.equal(resolveUrl("http://x.test/a"), "http://x.test/a");
  assert.equal(resolveUrl("svelte runes"), "https://www.google.com/search?q=svelte%20runes");
});

test("the port shown first", () => {
  assert.equal(pickPort([5173, 3000], 0, 0), 3000);
  assert.equal(pickPort([5173, 3000], 5173, 0), 5173);
  assert.equal(pickPort([5173, 3000], 4000, 5173), 5173);
  assert.equal(pickPort([], 5173, 5173), 0);
});

test("a floating box over the pane covers it; one beside it doesn't", async () => {
  const { covers } = await import("../src/modules/browser/overlays.ts");
  const pane = { left: 500, top: 60, right: 1000, bottom: 700 };
  assert.equal(covers(pane, [{ left: 100, top: 100, right: 300, bottom: 300 }]), false);
  assert.equal(covers(pane, [{ left: 450, top: 100, right: 520, bottom: 300 }]), true);
  assert.equal(covers(pane, [{ left: 0, top: 0, right: 2000, bottom: 2000 }]), true);
});

test("holes are the floating boxes over the pane, from its corner", async () => {
  const { holesOver } = await import("../src/modules/browser/overlays.ts");
  const pane = { left: 400, top: 50, right: 1000, bottom: 800 };
  const menu = { box: { left: 380, top: 90, right: 560, bottom: 260 }, radius: 10 };
  const aside = { box: { left: 10, top: 10, right: 200, bottom: 200 }, radius: 0 };
  assert.deepEqual(holesOver(pane, [menu, aside]), [{ x: -20, y: 40, width: 180, height: 170, radius: 10 }]);
  assert.deepEqual(holesOver(pane, []), []);
});
