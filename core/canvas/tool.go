package canvas

import "moa/core/agentkit"

// usage is read by `moa_daemon canvas --help` and by the instructions moa
// gives every agent, so it is written for an agent: what a canvas is made of
// and who writes which part, not just the syntax.
const usage = `Usage: moa_daemon canvas [--session ID] ACTION [ARGS]

Actions:
  list                      the canvases: name, title, pages, frames, folder
  new TITLE                 make a canvas and its first page; prints the folder
       --separate           make one even though this project already has a canvas
  new --page TITLE          add a page to this project's canvas
       --canvas NAME        to a named canvas instead
  show [NAME [PAGE]]        put a canvas on moa's board, where the user sees it
  where [NAME]              print the folder (and the URL of each frame)

A canvas is a plain folder. moa makes the folders and shows them; you write
the frames yourself, with your own file tools.

  <canvas>/tokens.css
  <canvas>/<NN-page>/<x-frame>.html

  - A frame is one design option: a whole standalone HTML file.
  - A page is a folder of frames, shown side by side on the board.
  - Order comes from the name: pages 01-, 02-; frames a-, b-, c-. Insert
    one with 01b-, move one by renaming it. Nothing else records the order.
  - A frame is named on the board by its <title>.
  - Its size on the board is <meta name="moa-frame" content="420x330">;
    without one it is 420x330.
  - tokens.css is yours to write, and every frame should link it
    (<link rel="stylesheet" href="../tokens.css">), so the options share one
    set of colours instead of each inventing its own.
  - Names starting with "." or "_" are left off the board, which is where a
    draft or a note goes.

The board reloads a frame a second or two after you write it, so the user
watches the design appear. To look at one yourself, open the frame's URL
(printed by where and show) with the browser tool, then screenshot it.

$MOA_CANVAS_HOME is the folder all canvases live in, set in every moa tab.
The session is $MOA_SESSION_ID; --session ID overrides it. Only show needs
moa's window to be open.`

// Tool describes the canvas for moa's agent kit. Assembled into the
// catalogue in cmd/moa_daemon/modules.go.
func Tool() agentkit.Tool {
	return agentkit.Tool{
		Name:    "canvas",
		Summary: "Design before you build: a board of HTML frames beside the user, one file per design option. Make the folders here, write the frames with your own tools, and the user watches them appear.",
		Usage:   usage,
	}
}
