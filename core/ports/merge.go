package ports

import (
	"slices"

	"moa/proto"
)

// proc is one row of the OS process table: enough to walk a tree.
type proc struct {
	pid, ppid int
}

// descendants is root and every process below it. Without a job this is
// the only link between a session and the dev server its shell started.
func descendants(root int, procs []proc) map[int]bool {
	children := map[int][]int{}
	for _, p := range procs {
		if p.pid != p.ppid { // pid 0 on Windows is its own parent
			children[p.ppid] = append(children[p.ppid], p.pid)
		}
	}
	out := map[int]bool{root: true}
	queue := []int{root}
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		for _, c := range children[pid] {
			if !out[c] {
				out[c] = true
				queue = append(queue, c)
			}
		}
	}
	return out
}

// addrRank orders the addresses one port may be listened on by how surely
// the Browser pane reaches it at localhost: IPv4 loopback first, a LAN-only
// address last.
func addrRank(addr string) int {
	switch addr {
	case "127.0.0.1":
		return 0
	case "0.0.0.0":
		return 1
	case "::1":
		return 2
	case "::":
		return 3
	}
	return 4
}

// merge keeps the listeners owned by pids, one per port (a server listening
// on both IPv4 and IPv6 shows once), sorted by port.
func merge(ls []proto.ListeningPort, pids map[int]bool) []proto.ListeningPort {
	best := map[int]proto.ListeningPort{}
	for _, l := range ls {
		if !pids[l.PID] || l.Port <= 0 {
			continue
		}
		cur, ok := best[l.Port]
		if !ok || better(l, cur) {
			best[l.Port] = l
		}
	}
	out := make([]proto.ListeningPort, 0, len(best))
	for _, l := range best {
		out = append(out, l)
	}
	slices.SortFunc(out, func(a, b proto.ListeningPort) int { return a.Port - b.Port })
	return out
}

func better(a, b proto.ListeningPort) bool {
	if ra, rb := addrRank(a.Address), addrRank(b.Address); ra != rb {
		return ra < rb
	}
	return a.PID < b.PID
}
