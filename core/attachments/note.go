package attachments

import "moa/core/agentkit"

// Note tells an agent how what the user attaches in moa's chat bar reaches
// it, so a picked element's two files read as one thing and not as stray
// paths. Assembled into moa's agent kit in cmd/moa_daemon/modules.go.
func Note() agentkit.Note {
	return agentkit.Note{
		Title: "What the user attaches",
		Body: `Files the user attaches in moa's chat bar come as paths, one per line
after their message, in moa's attachments folder (~/.moa/state/attachments).
Open them: the user means you to look at them.

- Images, screenshots of the Browser pane among them (browser-<time>.png).
- An element the user picked on a page in the Browser pane comes as two files:
  element-<id>.md (the page's address, a CSS selector, the element's text,
  attributes and HTML, the elements around it with it marked
  <!-- SELECTED -->, and its main computed styles) and element-<id>.png, a
  picture of it. Read both: what the user asks is about that element.`,
	}
}
