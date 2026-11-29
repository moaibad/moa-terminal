package browser

import (
	"fmt"
	"sort"
	"strings"
)

// argNames lists each action's arguments, in order. The window implements the
// actions; checking them here gives the agent a clear error at once instead of
// a round trip to the window (or a 30 s wait when it isn't open).
var argNames = map[string][]string{
	"open":       {"URL"},
	"snapshot":   nil,
	"click":      {"REF"},
	"fill":       {"REF", "TEXT"},
	"screenshot": nil,
	"back":       nil,
	"forward":    nil,
	"reload":     nil,
}

// Actions is the sorted list of known actions.
func Actions() []string {
	out := make([]string, 0, len(argNames))
	for a := range argNames {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// Validate checks the action is known and has its arguments. TEXT may be
// empty (fill can clear a field); the others may not.
func Validate(action string, args []string) error {
	names, ok := argNames[action]
	if !ok {
		return fmt.Errorf("unknown browser action %q (known: %s)", action, strings.Join(Actions(), ", "))
	}
	if len(args) != len(names) {
		usage := strings.TrimSpace(action + " " + strings.Join(names, " "))
		return fmt.Errorf("browser %s takes %d argument(s): %s", action, len(names), usage)
	}
	for i, n := range names {
		if n != "TEXT" && strings.TrimSpace(args[i]) == "" {
			return fmt.Errorf("browser %s: %s is empty", action, n)
		}
	}
	return nil
}
