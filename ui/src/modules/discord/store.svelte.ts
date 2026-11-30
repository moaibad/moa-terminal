import { rpc } from "../../core/rpc";
import { onConnected } from "../connection/store.svelte";
import { tabs } from "../tabs/store.svelte";
import type { DiscordSettings, DiscordSnapshot } from "./presence";

export const discord = $state({ snap: null as DiscordSnapshot | null });

function focus() {
  if (discord.snap?.settings.enabled) void rpc.call("discord.focus", { sessionId: tabs.activeId }).catch(() => {});
}

export function initDiscord() {
  rpc.on("discord.updated", (s: DiscordSnapshot) => (discord.snap = s));
  onConnected(async () => {
    discord.snap = await rpc.call<DiscordSnapshot>("discord.get").catch(() => null);
    focus();
  });
  // The presence names the tab on screen; the daemon only hears about it
  // while the feature is on.
  $effect.root(() => {
    $effect(focus);
  });
}

/** Saves the settings; a rejection (a bad button link) is thrown. */
export async function saveDiscord(s: DiscordSettings) {
  discord.snap = await rpc.call<DiscordSnapshot>("discord.set", s);
}
