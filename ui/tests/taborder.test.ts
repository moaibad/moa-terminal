import { test } from "node:test";
import assert from "node:assert/strict";
import { dropIndex, sortByOrder } from "../src/modules/tabs/order.ts";

const ids = (xs: { id: string }[]) => xs.map((x) => x.id).join(",");

test("tabs follow the saved order; new ones go last", () => {
  const items = [{ id: "a" }, { id: "b" }, { id: "c" }, { id: "new" }];
  assert.equal(ids(sortByOrder(items, ["c", "a", "b"])), "c,a,b,new");
  assert.equal(ids(sortByOrder(items, [])), "a,b,c,new");
});

test("dropping a tab before or after another", () => {
  const order = ["a", "b", "c", "d"];
  assert.equal(dropIndex(order, "a", "c", false), 2); // a after c → b,c,a,d
  assert.equal(dropIndex(order, "d", "a", true), 0); // d before a
  assert.equal(dropIndex(order, "b", "b", true), -1);
  assert.equal(dropIndex(order, "b", "c", true), -1); // already right before c
});
