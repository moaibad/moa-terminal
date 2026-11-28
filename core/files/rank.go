package files

import (
	"sort"
	"strings"

	"moa/proto"
)

// Match tiers, best first.
const (
	tierBasePrefix = iota
	tierBaseSub
	tierPathSub
	tierBaseFuzzy
	tierPathFuzzy
	noMatch
)

// Rank returns at most limit entries matching query: a case-insensitive
// subsequence of the path. Matches on the file name beat matches elsewhere
// in the path, then shorter paths win. An empty query lists the shallowest
// entries first.
func Rank(entries []proto.FileEntry, query string, limit int) []proto.FileEntry {
	q := normalizeQuery(query)
	type hit struct {
		e    proto.FileEntry
		tier int
	}
	hits := make([]hit, 0, min(len(entries), 1024))
	for _, e := range entries {
		t := tier(strings.ToLower(e.Path), q)
		if t == noMatch {
			continue
		}
		hits = append(hits, hit{e, t})
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if q == "" {
			if da, db := strings.Count(a.e.Path, "/"), strings.Count(b.e.Path, "/"); da != db {
				return da < db
			}
		}
		if len(a.e.Path) != len(b.e.Path) {
			return len(a.e.Path) < len(b.e.Path)
		}
		return a.e.Path < b.e.Path
	})
	out := make([]proto.FileEntry, 0, min(limit, len(hits)))
	for _, h := range hits {
		if len(out) >= limit {
			break
		}
		out = append(out, h.e)
	}
	return out
}

// normalizeQuery lowercases and accepts what a user may type after "@":
// backslashes, a leading "./", an opening quote, a trailing "/".
func normalizeQuery(q string) string {
	q = strings.ToLower(strings.TrimSpace(q))
	q = strings.Trim(q, `"`)
	q = strings.ReplaceAll(q, `\`, "/")
	q = strings.TrimPrefix(q, "./")
	return strings.TrimSuffix(q, "/")
}

func tier(path, q string) int {
	if q == "" {
		return tierBasePrefix
	}
	base := path[strings.LastIndexByte(path, '/')+1:]
	switch {
	case strings.HasPrefix(base, q):
		return tierBasePrefix
	case strings.Contains(base, q):
		return tierBaseSub
	case strings.Contains(path, q):
		return tierPathSub
	case subsequence(base, q):
		return tierBaseFuzzy
	case subsequence(path, q):
		return tierPathFuzzy
	}
	return noMatch
}

func subsequence(s, q string) bool {
	i := 0
	for j := 0; j < len(s) && i < len(q); j++ {
		if s[j] == q[i] {
			i++
		}
	}
	return i == len(q)
}
