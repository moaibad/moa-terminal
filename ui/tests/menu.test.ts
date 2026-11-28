import { test } from "node:test";
import assert from "node:assert/strict";
import { fitMenu } from "../src/core/ui/menu.ts";

test("a menu opened near an edge stays on screen", () => {
  assert.deepEqual(fitMenu(100, 100, 180, 120, 800, 600), { x: 100, y: 100 });
  assert.deepEqual(fitMenu(760, 560, 180, 120, 800, 600), { x: 614, y: 474 });
  assert.deepEqual(fitMenu(-20, -5, 180, 120, 800, 600), { x: 6, y: 6 });
});
