# Canvas

Design before you build: a board of HTML frames in the work area, one file per
design option, written by the agent in the tab while the user watches.

A canvas is a **plain folder**. Nothing about it is stored anywhere else: the
order of its pages and frames comes from their names, a frame's title from its
`<title>`, its size from a `<meta>`. So a canvas can be moved, copied,
diffed, `git init`-ed and read without moa, and a frame added by hand lands
exactly where its name says it should.

```
~/.moa/canvas/<canvas>/
├── tokens.css                     the colours every frame links
└── <NN-page>/<x-frame>.html       one design option per file
```

- **Canvases are global.** They sit beside `config/` rather than under
  `state/`, because they are the user's own work and not moa's bookkeeping:
  one outlives any session, several sessions and projects can open the same
  one, and a `state` folder wiped to fix a daemon must not take a month of
  design with it.
- **A page is a folder, a frame is a file.** Every folder that is not hidden
  is a page, empty or not — a page made a moment ago must not vanish before
  anything is written into it. Names starting with `.` or `_` are left off the
  board, which is where a draft or a note goes.
- **Order comes from the name.** Pages `01-`, `02-`; frames `a-`, `b-`, `c-`.
  Insert one with `01b-`, move one by renaming it. There is no index file to
  disagree with the folder.
- **A frame's name on the board is its `<title>`**, and its size is
  `<meta name="moa-frame" content="420x330">`, both read in Go when the folder
  is scanned, so no cross-origin rule can get in the way of either. Without a
  title the file name is made readable (`a-rail-panel.html` → "Rail panel").
- **moa writes no HTML.** `canvas new` makes the folders and prints where they
  are; `tokens.css` and every frame are the user's and the agent's. A starter
  file of moa's would only be deleted, or worse, copied.

## The board

The board is a **view of the work area**, like an open file, not a pane: a
300 px panel is no place to judge a design. The tab bar's **Canvas**
(Ctrl/⌘+Shift+D) opens it, and picking Chat, Terminal or a file leaves it —
the two takeover views clear each other, so only one can win.

Frames are laid out by [`layout.ts`](../../ui/src/modules/canvas/layout.ts),
a pure module with no DOM: left to right in the folder's order, wrapping at a
fixed board width, each row as tall as its tallest frame. A frame wider than
the whole board gets a row to itself and keeps its size, because shrinking it
would mean judging a design at a size nobody asked for.

**The camera is free, the layout is not.** Panning and zooming go anywhere
(drag, wheel, ⌘/Ctrl+wheel to zoom, arrows and `+`/`-`/`0` from the keyboard),
but nothing a camera does is written into the canvas folder: where someone
left off looking is kept per window in `localStorage`. Free *positions* would
have needed a coordinate file, which is the one thing that cannot be derived
from a folder — and an agent adding a frame could then land it on top of one.

Only the frames near the room get a live `<iframe>`; the rest are outlines
until they are scrolled towards. Twenty live documents at once is how a board
of designs turns into a slideshow.

**Nothing watches the filesystem.** The agent in the tab is what changes these
files, and it prints while it does, so the board reads the canvas again every
two seconds while it shows — the bargain the Files panel and the Browser
pane's port list already make. A frame whose mtime moved is re-fetched (its
URL carries the mtime: an iframe cannot be reloaded from a parent of another
origin, but changing its `src` reloads it). That is what makes a design appear
as the agent writes it. Two tabs editing one canvas is last-write-wins with no
lock: the window shows the collision within seconds, and a stale lock after a
crash would cost more than the rare clobber.

## The canvas server

Frames are loaded over HTTP from a **second, read-only server** on the
loopback (`core/canvas/server.go`), not from `file://` and not from the
daemon's own port.

- **Not `file://`**, because the board is an iframe per frame inside moa's own
  window, and a custom-scheme page may not frame a `file://` one.
- **Not the daemon's port**, because a page served from it would share the
  daemon's origin. The Browser pane is deliberately kept away from that and
  the board is no different.
- It answers **GET and HEAD only**, serves one folder, lists no directories,
  and every path is opened through `os.Root` — which refuses `..`, an absolute
  path and a link whose target leaves the root, and does so for every segment
  as it walks. The scan opens through the same root, so what the board lists
  and what the board can load are always the same set: a link out of the
  folder is neither.
- The first path segment is a **token** made fresh each run, so another
  program on the machine cannot read the user's designs by guessing the port.
- Frames are framed with `sandbox="allow-scripts"`, which gives them an opaque
  origin: a design with a script in it can reach neither moa's page nor
  another frame. They take no pointer events either — the board is read only,
  and a drag that started over a design must still pan the board.

Verified in both engines moa ships on (Chromium for WebView2, WebKit for
WKWebView): a cross-origin loopback iframe renders with its stylesheet, at the
size the frame asked for.

## What the agent is told

`moa_daemon canvas list | new | show | where`, through the agent kit
([agents.md](../system/agents.md)), plus `$MOA_CANVAS_HOME` in every tab.
`list`, `new` and `where` answer from the daemon alone; only `show` needs the
window, and it reaches it the way a Browser action does.

**`canvas new` refuses a second canvas for a project that already has one**,
and says so in a message that tells the agent to ask the user first
(`--separate` is the way through). moa cannot make a model ask; it can make
the shortcut fail, and this is the one place where that is worth doing,
because the damage is permanent: a project quietly collecting half a dozen
near-identical canvases is the duplicate-Figma-file disease.

**The agent may move the board.** The Browser pane's rule is that a page never
opens or moves for an agent, and the canvas inverts it on purpose: on a page
the user is the driver and the agent a visitor, while on a canvas the agent is
the author and the user the audience — watching the design appear is the
point. The rule that covers both is one sentence: *the agent never takes the
work area away from what the user is looking at, and inside what the user is
looking at it is free.* So `show` opens the board in its own tab and marks it,
and a tab whose user is reading a terminal keeps the terminal.

To look at a frame itself, an agent opens the frame's URL (printed by `where`
and `show`) with the browser tool and screenshots it. There is no `canvas
check`: two tools that already work compose into it, and a third way to take
a picture of a web page would be a third thing to keep correct.

## What is not here

Clicking a component to ask about it (the Browser pane's element picker over a
frame), dragging frames to arbitrary positions, sticky notes and pen tools,
and per-frame download. The first needs the board and the frames to share an
origin; the rest are human annotation tools, and in moa the agent in the tab
is the annotation tool.
