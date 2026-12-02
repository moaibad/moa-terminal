import { test } from "node:test";
import assert from "node:assert/strict";
import { pageZoom, viewWidth } from "../src/modules/browser/viewport.ts";

test("Fit scales a picked width down to the room the pane has", () => {
  // Desktop 1920 in a pane 520 px wide: a quarter, and the view takes the
  // whole pane (1920 × 0.27 ≈ 520).
  assert.equal(pageZoom("desktop", 0, 520), 0.27);
  assert.equal(Math.round(viewWidth("desktop", 0, 520)), 518);
  // Half the width needs half the room.
  assert.equal(pageZoom("desktop", 0, 960), 0.5);
  assert.equal(viewWidth("desktop", 0, 960), 960);
});

test("Fit never zooms in, and leaves the pane's own width alone", () => {
  assert.equal(pageZoom("phone", 0, 900), 1); // 390 fits as it is
  assert.equal(viewWidth("phone", 0, 900), 390);
  assert.equal(pageZoom("fit", 0, 400), 1);
  assert.equal(viewWidth("fit", 0, 400), 400);
  assert.equal(pageZoom("desktop", 0, 0), 1); // not measured yet
});

test("a picked zoom is used as it is, and the view keeps to the pane", () => {
  // 1920 at half zoom asks for 960 px; in a pane of 1400 it gets them.
  assert.equal(pageZoom("desktop", 0.5, 1400), 0.5);
  assert.equal(viewWidth("desktop", 0.5, 1400), 960);
  // In a pane of 520 it can't have them: the page lays out narrower.
  assert.equal(viewWidth("desktop", 0.5, 520), 520);
  // Zoomed in, the pane's own width is the view's; the page sees half of it.
  assert.equal(pageZoom("fit", 2, 520), 2);
  assert.equal(viewWidth("fit", 2, 520), 520);
});
