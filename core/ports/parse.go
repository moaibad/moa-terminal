package ports

import (
	"bufio"
	"bytes"
	"strconv"
	"strings"

	"moa/proto"
)

// parsePs reads `ps -A -o pid= -o ppid=`: two numbers per line. Lines that
// do not parse are skipped, never fatal.
func parsePs(out []byte) []proc {
	var procs []proc
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		procs = append(procs, proc{pid: pid, ppid: ppid})
	}
	return procs
}

// parseLsof reads `lsof -F pctn` output: one field per line, its first
// character naming it. 'p' starts a process set, 'f' a file within it;
// fields lsof adds on its own (or a newer lsof invents) are ignored.
func parseLsof(out []byte) []proto.ListeningPort {
	var (
		res     []proto.ListeningPort
		pid     int
		command string
		typ     string
		name    string
	)
	flush := func() {
		if pid > 0 && name != "" {
			if addr, port, ok := splitLsofName(name, typ); ok {
				res = append(res, proto.ListeningPort{Port: port, PID: pid, Process: command, Address: addr})
			}
		}
		typ, name = "", ""
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			continue
		}
		v := line[1:]
		switch line[0] {
		case 'p':
			flush()
			pid, _ = strconv.Atoi(v)
			command = ""
		case 'c':
			command = v
		case 'f':
			flush()
		case 't':
			typ = v
		case 'n':
			name = v
		}
	}
	flush()
	return res
}

// splitLsofName turns "127.0.0.1:3000", "[::1]:5173" or "*:8080" into an
// address and port. lsof prints the any-address as "*" for both families,
// so the file type ("IPv4"/"IPv6") tells which one it was.
func splitLsofName(name, typ string) (string, int, bool) {
	if i := strings.Index(name, "->"); i >= 0 { // a connection, not a listener
		name = name[:i]
	}
	i := strings.LastIndexByte(name, ':')
	if i <= 0 {
		return "", 0, false
	}
	port, err := strconv.Atoi(name[i+1:])
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, false
	}
	host := strings.TrimSuffix(strings.TrimPrefix(name[:i], "["), "]")
	if host == "*" {
		host = "0.0.0.0"
		if typ == "IPv6" {
			host = "::"
		}
	}
	return host, port, true
}
