// UI modules to start. Adding a UI feature: one line here (plus its folder
// under modules/). Removing one: delete its line.
import { initConnection } from "../modules/connection/store.svelte";
import { initConfig } from "../modules/profiles/store.svelte";
import { initTabs } from "../modules/tabs/store.svelte";
import { initUsage } from "../modules/usage/store.svelte";
import { initChat } from "../modules/chat/store.svelte";
import { initPrompts } from "../modules/prompts/store.svelte";
import { initTerminals } from "../modules/terminal/terminal";
import { initDrafts } from "../modules/chatbar/drafts";
import { initThemes } from "../modules/themes/store.svelte";
import { initBrowser } from "../modules/browser/store.svelte";
import { initFiles } from "../modules/files/store.svelte";
import { initCanvas } from "../modules/canvas/store.svelte";
import { initGit } from "../modules/git/store.svelte";
import { initDiscord } from "../modules/discord/store.svelte";

export const modules: Array<() => void> = [
  initThemes,
  initConnection,
  initConfig,
  initTabs,
  initTerminals,
  initUsage,
  initChat,
  initPrompts,
  initDrafts,
  initBrowser,
  initFiles,
  initCanvas,
  initGit,
  initDiscord,
];
