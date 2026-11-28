package claude

import "encoding/json"

// chain follows claude's record tree (uuid -> parentUuid). Rewinding in the
// TUI starts a new branch from an earlier record but leaves the old one in
// the file; only the branch that ends in the newest record is shown.
type chain struct {
	parent map[string]string   // record uuid -> parent uuid ("" = a root)
	seq    map[string]int      // record uuid -> position in the file
	owner  map[string][]string // message id -> the records it came from
	last   string              // newest record
}

func newChain() chain {
	return chain{parent: map[string]string{}, seq: map[string]int{}, owner: map[string][]string{}}
}

// link records e and reports whether it starts a new branch, which can
// change what is visible even when no message changed.
func (c *chain) link(e rawEntry) bool {
	if e.UUID == "" {
		return false
	}
	if _, seen := c.parent[e.UUID]; seen {
		return false
	}
	parent := c.last // an old transcript without parentUuid: one straight line
	if len(e.ParentUUID) > 0 {
		var s *string
		_ = json.Unmarshal(e.ParentUUID, &s)
		switch {
		case s != nil:
			parent = *s
		default:
			// A compaction boundary has no parent, but names the record
			// it continues from.
			parent = e.LogicalUUID
		}
	}
	branched := c.last != "" && parent != c.last
	c.parent[e.UUID] = parent
	c.seq[e.UUID] = len(c.seq)
	c.last = e.UUID
	return branched
}

func (c *chain) own(msgID, rec string) {
	if rec != "" {
		c.owner[msgID] = append(c.owner[msgID], rec)
	}
}

// visible reports which messages are on the active branch. The walk back
// from the newest record ends at a root; everything before that root in the
// file is kept, since a compaction boundary can point at a record that is
// not in this file. A message with no known record is always shown.
func (c *chain) visible() func(msgID string) bool {
	on := map[string]bool{}
	root := c.last
	for u := c.last; u != "" && !on[u]; u = c.parent[u] {
		if _, known := c.parent[u]; !known {
			break
		}
		on[u] = true
		root = u
	}
	rootSeq, ok := c.seq[root]
	if !ok {
		return func(string) bool { return true }
	}
	return func(msgID string) bool {
		recs := c.owner[msgID]
		if len(recs) == 0 {
			return true
		}
		for _, r := range recs {
			if s, known := c.seq[r]; on[r] || !known || s < rootSeq {
				return true
			}
		}
		return false
	}
}
