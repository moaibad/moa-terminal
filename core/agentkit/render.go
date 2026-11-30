package agentkit

import "strings"

// Instructions renders the catalogue as the markdown moa appends to an
// agent's system prompt. It returns "" for an empty kit, so a provider can
// skip the file entirely.
//
// daemonExe is written out in full: ~/.moa/bin is on the session's PATH,
// but a profile that rebuilds PATH can drop it, and an agent that has to
// guess the command is no better off than one that was never told.
func (k Kit) Instructions(daemonExe string) string {
	if len(k.tools) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`# moa

You are running in a tab of moa, a desktop app that holds several agent
sessions. Besides your own tools, moa gives this tab the commands below. Run
them with your shell tool, as you would any other program.

`)
	b.WriteString("The program is `moa_daemon`")
	if daemonExe != "" {
		b.WriteString(", at `" + daemonExe + "` when it is not on your PATH")
	}
	b.WriteString(".\n`$MOA_SESSION_ID` is already set in this tab, so each command knows\nwhich tab it belongs to.\n")

	for _, n := range k.notes {
		b.WriteString("\n## " + n.Title + "\n\n" + strings.TrimRight(n.Body, "\n") + "\n")
	}

	for _, t := range k.tools {
		b.WriteString("\n## " + t.Name + "\n")
		if t.Summary != "" {
			b.WriteString("\n" + t.Summary + "\n")
		}
		if h := t.Help(); h != "" {
			b.WriteString("\n```\n" + h + "\n```\n")
		}
	}
	return b.String()
}
