package sessions

import (
	"fmt"
	"strings"
)

var namedKeys = map[string]string{
	"up": "\x1b[A", "down": "\x1b[B", "right": "\x1b[C", "left": "\x1b[D",
	"enter": "\r", "esc": "\x1b", "tab": "\t", "shift+tab": "\x1b[Z",
	"space": " ", "backspace": "\x7f", "ctrl+c": "\x03",
}

// EncodeKeys turns popup key buttons into terminal bytes.
func EncodeKeys(keys []string) ([]byte, error) {
	var b strings.Builder
	for _, k := range keys {
		k = strings.ToLower(strings.TrimSpace(k))
		if s, ok := namedKeys[k]; ok {
			b.WriteString(s)
			continue
		}
		if len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
			b.WriteString(k)
			continue
		}
		return nil, fmt.Errorf("tombol tidak dikenal: %s", k)
	}
	return []byte(b.String()), nil
}
