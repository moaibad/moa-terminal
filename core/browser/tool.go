package browser

import "moa/core/agentkit"

// usage is read by `moa_daemon browser --help` and by the instructions moa
// gives every agent, so it is written for an agent: what each action does
// and what comes back, not just the syntax.
const usage = `Usage: moa_daemon browser [--session ID] ACTION [ARGS]

Actions:
  open URL           load a URL, a host (example.com) or a path on the tab's
                     dev server (/settings)
  snapshot           print the page's title, address, text and its controls,
                     each with a number to use as REF
  click REF          click a control: its number from snapshot, or a CSS selector
  fill REF TEXT      put TEXT into a field (REF as for click); the words after
                     REF are joined, so quoting TEXT is optional
  screenshot [FILE]  save a PNG of the page to FILE, or to moa's attachments
                     folder, and print the file's path (open it to look)
  back, forward      move through the pane's history
  reload             reload the page

The session is $MOA_SESSION_ID, set in every moa tab; --session ID overrides it.
Run snapshot before click or fill to get the numbers.`

// Tool describes the Browser pane for moa's agent kit. Assembled into the
// catalogue in cmd/moa_daemon/modules.go.
func Tool() agentkit.Tool {
	return agentkit.Tool{
		Name:        "browser",
		Summary:     "Drive this tab's Browser pane: a web page shown beside your terminal, which the user is watching. You can open pages, read them as text and click through them.",
		Usage:       usage,
		NeedsWindow: true,
	}
}
