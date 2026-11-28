import { test } from "node:test";
import assert from "node:assert/strict";
import { canonical, effortForModel, effortLabel, effortsFor, hasDefaultEffort } from "../src/modules/models/efforts.ts";

const all = ["low", "medium", "high", "xhigh", "max"];
const claude = { perModelEfforts: true, efforts: all, models: [{ id: "opus", name: "Opus", efforts: all }] };
const agy = {
  perModelEfforts: true,
  efforts: [],
  models: [
    { id: "gemini-4-hydrogen", name: "Gemini 4 Hydrogen", efforts: ["low", "medium", "high", "xhigh"] },
    { id: "gemini-3.8-flash", name: "Gemini 3.8 Flash", efforts: ["low", "medium", "high"] },
    { id: "claude-sonnet-4-6", name: "Claude Sonnet 4.6 (Thinking)" },
  ],
};
const shared = { perModelEfforts: false, efforts: ["low", "high"], models: [{ id: "x", name: "X" }] };

test("efforts per model", () => {
  assert.deepEqual(effortsFor(claude, "opus"), all);
  assert.deepEqual(effortsFor(claude, ""), all);
  assert.deepEqual(effortsFor(agy, ""), []);
  assert.deepEqual(effortsFor(agy, "claude-sonnet-4-6"), []);
  assert.deepEqual(effortsFor(agy, "gemini-3.8-flash"), ["low", "medium", "high"]);
  assert.deepEqual(effortsFor(shared, "x"), ["low", "high"]);
  assert.deepEqual(effortsFor(undefined, "x"), []);
});

test("Default effort only where the agent has one", () => {
  assert.equal(hasDefaultEffort(claude), true);
  assert.equal(hasDefaultEffort(agy), false);
  assert.equal(hasDefaultEffort(shared), true);
});

test("an older variant pick maps to its model", () => {
  assert.deepEqual(canonical(agy, "gemini-3.8-flash-low", ""), { model: "gemini-3.8-flash", effort: "low" });
  assert.deepEqual(canonical(agy, "gemini-3.8-flash-low", "high"), { model: "gemini-3.8-flash", effort: "high" });
  assert.deepEqual(canonical(agy, "gemini-3.8-flash", "low"), { model: "gemini-3.8-flash", effort: "low" });
  assert.deepEqual(canonical(agy, "unknown-high", ""), { model: "unknown-high", effort: "" });
  assert.deepEqual(canonical(undefined, "gemini-3.8-flash-low", ""), { model: "gemini-3.8-flash-low", effort: "" });
});

test("changing the model keeps or adjusts the effort", () => {
  assert.equal(effortForModel(claude, "opus", "max"), "max");
  assert.equal(effortForModel(claude, "opus", ""), "");
  assert.equal(effortForModel(agy, "gemini-3.8-flash", "max"), "high");
  assert.equal(effortForModel(agy, "gemini-4-hydrogen", "max"), "xhigh");
  assert.equal(effortForModel(agy, "gemini-4-hydrogen", ""), "high");
  assert.equal(effortForModel(agy, "gemini-3.8-flash", "low"), "low");
  assert.equal(effortForModel(agy, "claude-sonnet-4-6", "high"), "");
  assert.equal(effortForModel(agy, "", "high"), "");
  assert.equal(effortForModel(shared, "x", "medium"), "");
});

test("labels", () => {
  assert.equal(effortLabel("high"), "High effort");
  assert.equal(effortLabel("xhigh"), "XHigh effort");
  assert.equal(effortLabel(""), "Default effort");
});
