# Chat view

How a tab shows its conversation. The chat bar under it is [chatbar.md](chatbar.md); what the agent waits on is [prompts.md](prompts.md).

- **Chat | Terminal per tab** (toggle top right). New claude tabs open in Chat. New agy and opencode tabs open in Terminal, and their Chat is labelled **beta** (`ProfileCapabilities.transcriptBeta`). Their chat is rebuilt from sources that lag or miss turns (agy: an ACP load; opencode: its TUI API), while claude's reads its own transcript file.
- **Terminal** is the terminal alone, filling the tab and typed into directly. Menus, approvals and trust dialogs are answered there.
- **Chat** is the conversation (markdown, code blocks, collapsible tool calls and thinking) plus the **chat bar**. The terminal keeps running behind it.
  - **Turns:** consecutive assistant messages render as one turn. A faint footer shows the turn's stats ("2m 14s · 38k tokens · $0.12"). Hovering shows the time and **Copy reply**; tool output has a Copy button.
  - **What the agent did reads as quiet lines** (`Line.svelte`), not cards: an icon, the verb for what it did (`Edited`, `Ran`, `Searched` — `Reading…` while it runs), the path or command in the code font, and `+N −N` at the right. A path inside the session's folder shows relative to it, one outside it by name with its folder faint after. The verb comes from the tool's name in the window (`toolline.ts`), the path from `ToolBlock.detail` — claude and opencode send it; agy, whose titles come from ACP, has it read back out of its title. A Bash call's description rides along as `ToolBlock.note`, since its detail is the command.
    - A **shell command is read by what it does**: `cat x.go` is "Read", `rg TODO` is "Searched", `ls` is "Listed", past a leading `cd`, `pwd` or `echo` and any `VAR=…`; `git grep` counts as a search, not as git.
    - **Three or more calls in a row** (`GROUP_FROM`) fold into one line that sums them up — "Read 3 files, searched twice, ran 1 command" — with the run's figures and `N failed` at its right. Fewer read fine one by one.
    - Once a turn is **done, everything it did folds behind one line**: "Worked for 2m 14s · 4 tools · 2 files edited", its icon and a `· 1 failed` in the colour of a failure when one failed, the words themselves staying quiet. A line that stands in for rows out of sight — this one and a group's — keeps its chevron in sight; a single call's row shows one only under the pointer, so a run of them stays still. The answer stays in the open under it. A turn still under way shows its steps as they happen, and the line at the foot of the chat says what it is at now ("Editing ui/chat/Turn.svelte"). A plan, a to-do list, an image and the agent's own words are never folded: they stand where the agent wrote them, so a turn with a plan in the middle has a fold on either side of it.
  - **What is folded open belongs to the session** (`ChatState.open`, keyed by row), not to the row's component, which Svelte may build again whenever the conversation changes: a call opened used to close itself when the next turn arrived.
  - **Diffs** come from the agents' own hunks: claude's `structuredPatch` (MultiEdit's `edits[]` without line numbers), opencode's `metadata.diff`, and for agy a line diff of the whole old and new file it sends (verified end to end: an edit of line 30 starts its hunk at 28). Hunks have line numbers, 2 context lines and +N/−N, capped at 400 lines.
  - **Special tools:** ExitPlanMode's plan renders as markdown, TodoWrite and agy's plan as checklists, and Agent output as markdown. Bash shows its description as the title and the command as the detail. MCP tools read "Server Name · tool". Inputs show as key: value with real newlines.
  - **Images** (screenshots in tool results, images the user sent) are thumbnails, click to enlarge. A block carries only an id and the window fetches the image with `transcript.image`, so snapshots stay small.
  - **Not the user's messages:**
    - claude's compaction summary is a "Conversation compacted" divider with the summary folded;
    - `[Request interrupted…]` is a faint "Interrupted";
    - a `<task-notification>` (a background command or subagent reporting back) is a faint notice with its summary;
    - a message typed while claude works is recorded as `attachment/queued_command` (origin human), which the chat shows as the user's (verified with the CLI);
    - `!cmd` shows as a command with its output.
  - **Rewinds:** after a rewind, only the branch ending at the newest record shows (claude `parentUuid`, `logicalParentUuid` across compaction).
  - **Markdown:** task lists keep ☐/☑. Remote images never load (shown as a link). Links other than http(s)/mailto are plain text, since a relative link opened a dead `wails://` page. Rendered markdown is cached (LRU).
  - **opencode:** errors show as an error notice, and an abort as "Interrupted".
