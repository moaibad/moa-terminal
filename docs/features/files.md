# Files

The sidebar rail's third view is **Folder**: the project folder of the tab that is open, as files and as git ([git.md](git.md)). One rail icon rather than two, because both are about the same folder, and the rail already carries Sessions and Projects.

The view follows the **active tab**. The rail is one list for the whole window, but a project folder belongs to a session, so switching tabs switches what the panel shows. A tab with no project folder gets a line saying so.

## The tree

- **One directory per read** (`files.dir`). A folder's contents are fetched when it is first opened and kept after that, so a deep tree costs nothing until it is walked into. More than 2000 entries in one folder are cut off, with a line saying so: a folder that big is generated, not read.
- **Folders first, then names**, case ignored for the order but still breaking a tie, so the list is the same every time.
- **What git says** rides on every entry: `M`, `A`, `D`, `R`, `?`. A **folder shows the roll-up** of everything under it, so a change can never hide inside one that is shut. Entries git ignores are dimmed, not dropped — `node_modules` is still there to look in. One `git status` per folder answers all of it, cached two seconds, so opening a tree is one git call and not one per directory.
- `.git` itself is never listed: the Git tab is how moa shows the repository, and nothing should be able to rename it from a file tree.
- A **link is an entry, never a door**: it is listed, and opening it as a folder is not offered. Following one is how a tree walks into a loop, or out of the project altogether.
- **Filter** matches the whole path of the rows already loaded, so it narrows what is open rather than searching the project. The chat bar's `@` menu is the whole-project search, and it is unchanged.

**Nothing watches the filesystem.** The agent in the tab is what changes these files, and it prints while it does, so the panel reads the folders it has open again **every 4 seconds while it shows** — the bargain the Browser pane's port list already makes. A watcher would be a dependency, a thread and a reconcile loop for a panel that is only ever open a few folders deep.

## Making, renaming, removing

Each row's ⋯ (and its right click, as in the sidebar) offers **New file**, **New folder**, **Rename**, **Duplicate**, **Mention in the chat bar**, and **Delete**. A name is typed into the row itself; Enter commits, Escape drops it.

- A **name is a name**: a slash in it is refused, since it would place the entry somewhere the panel never showed.
- **Duplicate** is "name copy", then "name copy 2", keeping the extension, so a copy of `main.go` is still a Go file.
- **Delete asks first** and says what it will remove — for a folder, how many files and folders are in it (`files.stat`, which stops counting at 50 000 and says "more than") — and that moa cannot undo it.
- **Mention** puts `@path` into the tab's chat bar, which is how a file gets to the agent.

This is the one place moa writes the user's own files, and it is allowed by the rule in [AGENTS.md](../../AGENTS.md): the user asked, and it is the project folder of the session doing it. Every path goes through one guard (`core/files/path.go`) before anything is opened: a `..` segment, an absolute path, a Windows drive letter or a NUL is refused outright rather than cleaned away, and a link whose target leaves the folder is refused too, with both sides resolved through their own links (a Mac's `/var` is `/private/var`, and comparing one resolved path against an unresolved root would refuse everything).

## The file itself

A file opens in the **work area**, as a third view beside Chat and Terminal, not inside the 300 px panel — reading code in a sidebar is miserable. The view toggle gains the file's name while it is open, and an × that closes it. A tab whose agent has no chat view (a plain terminal) still gets the toggle once a file is open in it, since the toggle is also how the file is left.

It is **CodeMirror 6** ([`editor.ts`](../../ui/src/modules/files/editor.ts)): colour, line numbers, folding, bracket matching, find in file (⌘/Ctrl+F), multiple selections and a proper undo history. A textarea with highlighted HTML laid under it was the other option and was rejected — it re-colours the whole buffer on every keystroke, so it has to give up on big files, and the two layers drift apart the moment a glyph falls to a fallback font.

**The colours are moa's own.** CodeMirror's highlight tags are bound to the `--hl-*` tokens the chat's code blocks already use, so a Go file reads the same in the editor as in a diff the agent printed, and switching theme restyles the editor with the rest of the window. Dropping CodeMirror's own palette in would have given moa two code colour schemes.

**Languages load when they are needed.** `language.ts` names one from the file's extension (or its whole name, for a `Dockerfile`), and `editor.ts` imports that parser on its own: every parser in one bundle is most of a megabyte of code for files nobody opened. The file shows at once and gains its colour a tick later. An extension nothing matches opens without colour rather than being guessed at, and a parser that fails to load is no colour, never no file.

There is no autocompletion and no linting: this view is for reading what the agent wrote and patching a line, and a box that guesses at the next word while someone reads is in the way. There is no diff gutter either, which would want a `git diff` per file.

- A file over **2 MB** comes back cut and cannot be saved from here; one that is not text is not shown at all.
- ⌘/Ctrl+S saves. The write goes to a temporary file beside the original and is renamed over it, so a crash or a full disk loses the change and never the file, and the original's mode survives.
- **The agent edits the same file.** While the view shows, the file is read again with the mtime the editor holds: unchanged, that costs one round trip and no text; changed while nothing was typed, the new text is taken straight in; changed while something *was* typed, the header says **Changed on disk** and offers **Reload** or **Overwrite**. A save onto a file that moved on is refused by the daemon (`files.write` without `force`), so the user's work and the agent's can never overwrite each other without somebody choosing.
