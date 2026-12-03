# Git

The Folder panel's second tab, and one line over the chat bar. moa runs the **user's own git binary**; it never speaks the protocol itself, and it never invents a commit, a branch or a remote.

A folder that is not a repository is not an error — plenty of project folders are not — so the tab says so and offers nothing.

## The Git tab

- **Branch** opens the switcher: every local and remote branch, most recently committed to first, each with the subject of its last commit so a branch says what it is and not only what it is called. The box filters them, and offers to make the name typed into a branch from the current one. A branch picked from the remote list is switched to by its short name, which is how git sets up the tracking branch rather than landing on a detached head. Escape, or a click outside it, closes the switcher: it covers the changed files under it, and a click meant for one of them must not land on a branch and switch to it.
- **Pull** and **Push** carry the counts from `# branch.ab`. Pull is **`--ff-only`** on purpose: a plain pull merges or rebases depending on config the user may never have set, and either can leave a half-finished state that a side panel is the wrong place to get out of. Fast-forward, or a clear refusal in git's own words. Push sets the upstream the first time, so nobody has to know that git wants `--set-upstream` once.
- **Changes** is one row per path, with a tick that stages it (`git add -A`, so a deletion stages as a deletion) and ⋯ that discards it. The letter at the end is git's: `M`, `A`, `D`, `R`, `?`, `U`. Untracked files are listed **one by one** (`--untracked-files=all`), not collapsed into their folder: a panel whose point is ticking files cannot stage `core/`.
- **Commit** commits what is ticked, with **Commit and push** as one button beside it. Nothing is staged on the user's behalf.
- **History** is the last commits of the branch, under the changes.
- Whatever git printed is shown underneath, as it is. git explains a refusal better than moa could paraphrase it.

**Discard asks first**, names the files, and says that it cannot be undone and that it throws away work the agent may have just done. Where a file is untracked, git has nothing to put it back to, so discarding it removes it from the disk — the dialog says that too.

## The branch strip

One line over the chat bar in the Chat view: the branch, ↓ behind, ↑ ahead, how many files changed, and **Commit**. Committing what the agent has just finished is wanted right there, not a panel away; the file list stays in the Git tab, and the strip's Commit opens a small card with the message box and the two buttons, which Escape or a click outside it closes (the message is kept). The branch and the change count open the Git tab.

## How it stays current

Polling, not watching: the tab every 4 seconds while it shows, the strip every 8, and both collapse into **one read at a time per session** — the agent commits and switches branches itself, and git has no cheap way to say so.

## What moa refuses to let through

- Every path and branch name from the panel is checked before it reaches a command line: a leading `-` would be read as an option, and `..` would act on a folder the panel never showed. Every call that takes paths also passes `--` before them.
- `GIT_TERMINAL_PROMPT=0`, and no askpass: nothing moa runs may stop to ask for a password, since there is no terminal behind the panel to answer on and the call would hang until its budget ran out. A remote that needs one fails, and says so.
- `GIT_OPTIONAL_LOCKS=0` on reads: the agent in the tab is very likely running git in the same folder at the same moment.
- Reads get 10 seconds; fetch, pull and push get three minutes, which is generous but finite.
