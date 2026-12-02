import { test } from "node:test";
import assert from "node:assert/strict";
import { shown } from "../src/modules/browser/viewport.ts";

// The pane a 1920 screen does not fit in, which is the interesting case.
const pane = { w: 1560, h: 800 };

test("a visitor's zoom divides their viewport, it does not magnify the page", () => {
  // The whole point of the picker: at 150% a 1920 monitor lays out as 1280
  // CSS pixels, so the site's tablet breakpoints fire on a desktop screen.
  assert.deepEqual(shown("desktop", 1, pane).viewport, { w: 1920, h: 937 });
  assert.deepEqual(shown("desktop", 1.25, pane).viewport, { w: 1536, h: 750 });
  assert.deepEqual(shown("desktop", 1.5, pane).viewport, { w: 1280, h: 625 });
  // Zoomed out, the viewport grows instead.
  assert.deepEqual(shown("desktop", 0.8, pane).viewport, { w: 2400, h: 1171 });
});

test("the screen is what has to fit the pane, not the viewport", () => {
  // 1920 of screen in 1560 of pane: 81%, and the view takes that much.
  const d = shown("desktop", 1, pane);
  assert.equal(d.fit, 0.81);
  assert.equal(Math.round(d.view.w), 1555);
  assert.equal(Math.round(d.view.h), 759);
  // The zoom plays no part in the fit: the same screen is drawn at the same
  // size however the visitor zoomed inside it.
  assert.equal(shown("desktop", 1.5, pane).fit, 0.81);
  assert.equal(Math.round(shown("desktop", 1.5, pane).view.w), 1555);
  // A tablet is narrow but tall, so here it is the height that binds.
  assert.equal(shown("tablet", 1, pane).fit, 0.83);
  // A screen that fits is left alone, and never drawn larger than life.
  assert.equal(shown("laptop", 1, pane).fit, 1);
  assert.deepEqual(shown("phone", 1, pane).view, { w: 390, h: 664 });
});

test("the viewport a page gets does not depend on the pane's size", () => {
  // The same phone in a pane too small for it: drawn at 75%, but the page
  // is still asked to lay out for the whole 390 × 664.
  const small = shown("phone", 1, { w: 300, h: 500 });
  assert.equal(small.fit, 0.75);
  assert.deepEqual(small.view, { w: 292.5, h: 498 });
  assert.deepEqual(small.viewport, { w: 390, h: 664 });
});

test("Fit takes the pane itself for the screen", () => {
  const f = shown("fit", 1, pane);
  assert.deepEqual(f.view, pane);
  assert.deepEqual(f.viewport, pane);
  assert.equal(f.scale, 1);
  // A visitor zoomed in on a window this size sees fewer CSS pixels.
  assert.deepEqual(shown("fit", 1.25, pane).viewport, { w: 1248, h: 640 });
  assert.equal(shown("fit", 1.25, pane).scale, 1.25);
  // Before the slot is measured there is nothing to divide.
  assert.deepEqual(shown("fit", 1, { w: 0, h: 0 }).view, { w: 0, h: 0 });
});

test("the page works its viewport back out of the view exactly", () => {
  // view ÷ scale is what the page reports as its window, and a developer
  // testing a breakpoint at 1536 must get 1536, not 1535. That is why the
  // view is derived from the viewport and left fractional.
  for (const screen of ["fit", "desktop", "laptop", "small", "tablet", "phone"] as const) {
    for (const zoom of [0.5, 0.8, 1, 1.1, 1.25, 1.5, 2]) {
      const v = shown(screen, zoom, pane);
      assert.ok(Math.abs(v.view.w / v.scale - v.viewport.w) < 1e-9, `${screen} at ${zoom}: ${v.view.w} / ${v.scale} is not ${v.viewport.w}`);
      assert.ok(Math.abs(v.view.h / v.scale - v.viewport.h) < 1e-9, `${screen} at ${zoom}: ${v.view.h} / ${v.scale} is not ${v.viewport.h}`);
      // And it never hangs out of the pane, where it would cover moa's UI.
      assert.ok(v.view.w <= pane.w + 1e-9 && v.view.h <= pane.h + 1e-9, `${screen} at ${zoom}: ${v.view.w} × ${v.view.h} is bigger than the pane`);
    }
  }
});
