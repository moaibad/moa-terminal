package agy

import (
	"strings"

	"moa/proto"
)

const (
	diffContext  = 2
	maxDiffLines = 400
	// maxDiffCells bounds the line-matching table; a bigger change shows as
	// "all removed, all added" instead of a minimal diff.
	maxDiffCells = 1 << 20
)

// lineHunks diffs two versions of a file (ACP sends whole files) into hunks
// with line numbers and a little context.
func lineHunks(oldText, newText string) (hunks []proto.DiffHunk, truncated bool) {
	a, b := splitLines(oldText), splitLines(newText)
	ops := lineOps(a, b)
	type at struct {
		op, line string
		o, n     int
	}
	var rows []at
	o, n := 1, 1
	for _, op := range ops {
		rows = append(rows, at{op: op[:1], line: op[1:], o: o, n: n})
		switch op[0] {
		case ' ':
			o, n = o+1, n+1
		case '-':
			o++
		case '+':
			n++
		}
	}
	lines := 0
	for i := 0; i < len(rows); {
		if rows[i].op == " " {
			i++
			continue
		}
		start := max(0, i-diffContext)
		end := i
		// Extend while the next change is close enough to share context.
		for j := i; j < len(rows); j++ {
			if rows[j].op != " " {
				end = j
				continue
			}
			if j-end > 2*diffContext {
				break
			}
		}
		end = min(len(rows)-1, end+diffContext)
		h := proto.DiffHunk{OldStart: rows[start].o, NewStart: rows[start].n}
		for _, r := range rows[start : end+1] {
			if lines >= maxDiffLines {
				return append(hunks, h), true
			}
			h.Lines = append(h.Lines, r.op+r.line)
			lines++
		}
		hunks = append(hunks, h)
		i = end + 1
	}
	return hunks, false
}

// lineOps is the edit script turning a into b, one " ", "-" or "+" prefixed
// line per entry.
func lineOps(a, b []string) []string {
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	s := 0
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	var ops []string
	for _, l := range a[:p] {
		ops = append(ops, " "+l)
	}
	ma, mb := a[p:len(a)-s], b[p:len(b)-s]
	if len(ma)*len(mb) > maxDiffCells {
		for _, l := range ma {
			ops = append(ops, "-"+l)
		}
		for _, l := range mb {
			ops = append(ops, "+"+l)
		}
	} else {
		ops = append(ops, lcsOps(ma, mb)...)
	}
	for _, l := range a[len(a)-s:] {
		ops = append(ops, " "+l)
	}
	return ops
}

func lcsOps(a, b []string) []string {
	w := len(b) + 1
	t := make([]int32, (len(a)+1)*w)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				t[i*w+j] = t[(i+1)*w+j+1] + 1
			} else {
				t[i*w+j] = max(t[(i+1)*w+j], t[i*w+j+1])
			}
		}
	}
	var ops []string
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			ops = append(ops, " "+a[i])
			i, j = i+1, j+1
		case t[(i+1)*w+j] >= t[i*w+j+1]:
			ops = append(ops, "-"+a[i])
			i++
		default:
			ops = append(ops, "+"+b[j])
			j++
		}
	}
	for ; i < len(a); i++ {
		ops = append(ops, "-"+a[i])
	}
	for ; j < len(b); j++ {
		ops = append(ops, "+"+b[j])
	}
	return ops
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
