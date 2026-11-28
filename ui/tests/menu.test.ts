import { test } from "node:test";
import assert from "node:assert/strict";
import { fitMenu } from "../src/core/ui/menu.ts";

test("a menu opened near an edge stays on screen", () => {
  assert.deepEqual(fitMenu(100, 100, 180, 120, 800, 600), { x: 100, y: 100 });
  assert.deepEqual(fitMenu(760, 560, 180, 120, 800, 600), { x: 614, y: 474 });
  assert.deepEqual(fitMenu(-20, -5, 180, 120, 800, 600), { x: 6, y: 6 });
});

test("a submenu opens to the right, or to the left when there is no room", async () => {
  const { placeSubmenu } = await import("../src/core/ui/menu.ts");
  assert.deepEqual(placeSubmenu({ left: 100, right: 280, top: 200 }, 190, 150, 800, 600), { x: 282, y: 196 });
  assert.deepEqual(placeSubmenu({ left: 500, right: 680, top: 200 }, 190, 150, 800, 600), { x: 308, y: 196 });
  assert.equal(placeSubmenu({ left: 100, right: 280, top: 560 }, 190, 150, 800, 600).y, 444);
});
