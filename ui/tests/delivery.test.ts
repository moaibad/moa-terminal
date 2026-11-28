import { test } from "node:test";
import assert from "node:assert/strict";
import { deliver, Lanes, type Courier, type Outgoing } from "../src/modules/chatbar/delivery.ts";
import { mayHaveArrived } from "../src/modules/chat/pending.ts";
import type { Prompt } from "../src/core/types.ts";

// A courier that records what happened; `typed` decides input.text's fate.
function courier(typed: () => Promise<unknown>, screen = "") {
  const log: string[] = [];
  const c: Courier = {
    answer: async () => true,
    screenBlocks: async () => screen,
    type: async (p) => {
      log.push(`type ${p}`);
      return typed();
    },
    dropEcho: (e) => log.push(`drop ${e}`),
    unsureWhy: mayHaveArrived,
    unsure: (e, why) => log.push(`unsure ${e}: ${why}`),
    giveBack: (t, err) => log.push(`back ${t} | ${err}`),
  };
  return { c, log };
}

const msg: Outgoing = { text: "hi", payload: "hi\nC:\\a.png", echo: "pending-1" };

test("a delivered message leaves its bubble to the transcript", async () => {
  const { c, log } = courier(async () => undefined);
  await deliver(msg, c);
  assert.deepEqual(log, ["type hi\nC:\\a.png"]);
});

test("a refusal gives the text back with its attachments and drops the bubble", async () => {
  const err = "a dialog opened while your message was being typed: it was not sent";
  const { c, log } = courier(async () => {
    throw new Error(err);
  });
  await deliver(msg, c);
  assert.deepEqual(log.slice(1), ["drop pending-1", `back hi\nC:\\a.png | ${err}`]);
});

test("a menu on screen stops it before typing", async () => {
  const { c, log } = courier(async () => undefined, "A menu or dialog is open");
  await deliver(msg, c);
  assert.deepEqual(log, ["drop pending-1", "back hi\nC:\\a.png | A menu or dialog is open"]);
});

test("a lost connection or a timeout keeps the bubble instead of giving it back", async () => {
  for (const err of ["daemon connection lost", "no answer from the daemon (input.text)"]) {
    const { c, log } = courier(async () => {
      throw new Error(err);
    });
    await deliver(msg, c);
    assert.equal(log.length, 2);
    assert.match(log[1], /^unsure pending-1: .*Check the terminal/);
  }
});

test("a send that never left (not connected) is given back", async () => {
  const { c, log } = courier(async () => {
    throw new Error("daemon is not connected");
  });
  await deliver(msg, c);
  assert.deepEqual(log.slice(1), ["drop pending-1", "back hi\nC:\\a.png | daemon is not connected"]);
});

test("without a bubble, an unsure send comes back with the warning", async () => {
  const { c, log } = courier(async () => {
    throw new Error("daemon connection lost");
  });
  await deliver({ text: "/compact", payload: "/compact", echo: "" }, c);
  assert.match(log[log.length - 1], /^back \/compact \| .*may have arrived/);
});

test("a refused question answer comes back without an error of its own", async () => {
  const { c, log } = courier(async () => undefined);
  c.answer = async () => false;
  await deliver({ q: { id: "q1" } as Prompt, text: "my answer", payload: "my answer", echo: "" }, c);
  assert.deepEqual(log, ["back my answer | "]);
});

test("messages of one session go out one at a time, in order", async () => {
  const lanes = new Lanes();
  const order: string[] = [];
  let release!: () => void;
  const gate = new Promise<void>((r) => (release = r));
  const first = lanes.run("s1", async () => {
    order.push("a start");
    await gate;
    order.push("a end");
  });
  const second = lanes.run("s1", async () => {
    order.push("b");
  });
  await lanes.run("s2", async () => {
    order.push("other session");
  });
  assert.deepEqual(order, ["a start", "other session"]);
  release();
  await Promise.all([first, second]);
  assert.deepEqual(order, ["a start", "other session", "a end", "b"]);
});

test("a failing job doesn't stall the queue", async () => {
  const lanes = new Lanes();
  const ran: string[] = [];
  void lanes.run("s1", async () => {
    throw new Error("boom");
  });
  await lanes.run("s1", async () => {
    ran.push("next");
  });
  assert.deepEqual(ran, ["next"]);
});
