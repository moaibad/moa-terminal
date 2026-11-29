package ports

import (
	"path/filepath"
	"strings"

	"moa/proto"
)

// runtimes are roots whose name says nothing about who listens: a terminal
// tab's shell, or an agent started as `node cli.js`. A dev server under them
// may well be the same program (node under node), so only the root's own
// sockets are left out for them, not every process of that name.
var runtimes = map[string]bool{
	"powershell": true, "pwsh": true, "cmd": true, "bash": true, "zsh": true, "sh": true, "fish": true,
	"node": true, "bun": true, "deno": true, "python": true, "python3": true,
}

func baseName(process string) string {
	return strings.ToLower(strings.TrimSuffix(filepath.Base(process), filepath.Ext(process)))
}

// dropAgent leaves out what the agent itself listens on: agy and opencode
// run servers of their own (opencode's is the API moa reads the chat from),
// and the Browser pane opened those as if they were the session's dev
// server. The root process is the agent (or a terminal tab's shell); its
// helpers carry its executable's name.
func dropAgent(ls []proto.ListeningPort, root int) []proto.ListeningPort {
	agent := ""
	for _, l := range ls {
		if l.PID == root && l.Process != "" {
			agent = baseName(l.Process)
			break
		}
	}
	out := ls[:0:0]
	for _, l := range ls {
		if l.PID == root {
			continue
		}
		if agent != "" && !runtimes[agent] && baseName(l.Process) == agent {
			continue
		}
		out = append(out, l)
	}
	return out
}
