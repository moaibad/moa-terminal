# Chat view

How a tab shows its conversation. The chat bar under it is [chatbar.md](chatbar.md); what the agent waits on is [prompts.md](prompts.md).

- **Chat | Terminal per tab** (toggle top right). New claude tabs open in Chat. New agy and opencode tabs open in Terminal, and their Chat is labelled **beta** (`ProfileCapabilities.transcriptBeta`). Their chat is rebuilt from sources that lag or miss turns (agy: an ACP load; opencode: its TUI API), while claude's reads its own transcript file.
- **Terminal** is the terminal alone, filling the tab and typed into directly. Menus, approvals and trust dialogs are answered there.
- **Chat** is the conversation (markdown, code blocks, collapsible tool calls and thinking) plus the **chat bar**. The terminal keeps running behind it.
  - **Turns:** consecutive assistant messages render as one turn. Its tool calls fold into a "Ran N tools" row with a spinner while one runs and "· N failed". Failed tools and the last edit stay visible, and failed tools open by default. A faint footer shows the turn's stats ("2m 14s · 38k tokens · $0.12"). Hovering shows the time and **Copy reply**; tool output has a Copy button.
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
