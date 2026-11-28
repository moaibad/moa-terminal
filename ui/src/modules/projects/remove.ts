// Deleting a project, in the order that loses nothing by surprise: its tabs
// close first (their agents stop), then its conversations go (when the user
// chose so), then the project leaves config.json. The folder itself is never
// touched. A tab that won't close stops everything; a conversation that
// can't be deleted (agy has it open outside moa) is reported, and the
// project is removed anyway.

export interface Conversation { id: string; title: string; profile: string }

export interface RemovalSteps {
  closeTab(id: string): Promise<boolean>;
  deleteConversation(c: Conversation): Promise<void>;
  removeFromConfig(): Promise<void>;
  progress(text: string): void;
}

export interface RemovalResult {
  ok: boolean; // the project left the config
  error: string; // why it didn't
  failed: { c: Conversation; error: string }[]; // conversations still there
}

export async function removeProject(tabIds: string[], conversations: Conversation[], s: RemovalSteps): Promise<RemovalResult> {
  const failed: RemovalResult["failed"] = [];
  for (const [i, id] of tabIds.entries()) {
    s.progress(`Closing tabs… ${i + 1}/${tabIds.length}`);
    if (!(await s.closeTab(id))) return { ok: false, error: "A tab of this project could not be closed; nothing was deleted.", failed };
  }
  for (const [i, c] of conversations.entries()) {
    s.progress(`Deleting conversations… ${i + 1}/${conversations.length}`);
    try {
      await s.deleteConversation(c);
    } catch (e) {
      failed.push({ c, error: e instanceof Error ? e.message : String(e) });
    }
  }
  s.progress("Removing the project…");
  try {
    await s.removeFromConfig();
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : String(e), failed };
  }
  return { ok: true, error: "", failed };
}
