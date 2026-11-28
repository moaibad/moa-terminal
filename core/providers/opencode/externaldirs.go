package opencode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// withExternalDirs allows reading the given folders (moa's attachments)
// without opencode's external_directory prompt, by merging
//
//	{"permission":{"external_directory":{"<dir>\\*":"allow"}}}
//
// into OPENCODE_CONFIG_CONTENT. opencode 1.19 checks `<parent dir>\*` against
// these keys with `*` matching across separators, case-insensitively on
// Windows, and the last matching rule wins. So rule order matters: the
// existing content's order is kept, and the new rules go last.
func withExternalDirs(content string, dirs []string) (string, error) {
	var rules []member
	for _, d := range dirs {
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			continue
		}
		// opencode resolves the real path before asking, so a junction in
		// MOA_HOME would otherwise never match.
		if real, err := filepath.EvalSymlinks(d); err == nil {
			d = real
		}
		rules = append(rules, member{filepath.Join(d, "*"), json.RawMessage(`"allow"`)})
	}
	if len(rules) == 0 {
		return content, nil
	}
	if strings.TrimSpace(content) == "" {
		content = "{}"
	}
	top, ok := objectMembers([]byte(content))
	if !ok {
		return "", errors.New("OPENCODE_CONFIG_CONTENT is not a JSON object, so the attachments folder can't be allowed in it")
	}
	i := find(top, "permission")
	var perm []member
	if i >= 0 {
		var err error
		if perm, err = asRuleObject(top[i].val); err != nil {
			return "", fmt.Errorf("OPENCODE_CONFIG_CONTENT permission: %w", err)
		}
	}
	var ext []member
	if j := find(perm, "external_directory"); j >= 0 {
		var err error
		if ext, err = asRuleObject(perm[j].val); err != nil {
			return "", fmt.Errorf("OPENCODE_CONFIG_CONTENT permission.external_directory: %w", err)
		}
		perm = append(perm[:j], perm[j+1:]...)
	}
	for _, r := range rules {
		if k := find(ext, r.key); k >= 0 {
			ext = append(ext[:k], ext[k+1:]...)
		}
		ext = append(ext, r)
	}
	// Last, so a "*" rule the user put after it can't override it.
	perm = append(perm, member{"external_directory", encodeObject(ext)})
	if i >= 0 {
		top[i].val = encodeObject(perm)
	} else {
		top = append(top, member{"permission", encodeObject(perm)})
	}
	return string(encodeObject(top)), nil
}

type member struct {
	key string
	val json.RawMessage
}

// asRuleObject reads a permission value in opencode's object form, in
// order. A plain action ("allow") means {"*": action}, exactly as opencode
// itself expands it; null or absent means no rules.
func asRuleObject(raw json.RawMessage) ([]member, error) {
	t := bytes.TrimSpace(raw)
	switch {
	case len(t) == 0, string(t) == "null":
		return nil, nil
	case t[0] == '"':
		return []member{{"*", t}}, nil
	}
	ms, ok := objectMembers(t)
	if !ok {
		return nil, errors.New("must be an action string or an object")
	}
	return ms, nil
}

// objectMembers decodes a JSON object keeping its key order (a Go map
// would sort it, and rule order is meaningful to opencode).
func objectMembers(raw []byte) ([]member, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, false
	}
	ms := []member{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, false
		}
		key, _ := tok.(string)
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		// A duplicate key keeps its first place and its last value, as in
		// JSON.parse.
		if k := find(ms, key); k >= 0 {
			ms[k].val = v
			continue
		}
		ms = append(ms, member{key, v})
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return nil, false
	}
	if _, err := dec.Token(); err == nil { // trailing data
		return nil, false
	}
	return ms, true
}

func encodeObject(ms []member) json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range ms {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(m.key)
		b.Write(k)
		b.WriteByte(':')
		b.Write(m.val)
	}
	b.WriteByte('}')
	return b.Bytes()
}

func find(ms []member, key string) int {
	for i, m := range ms {
		if m.key == key {
			return i
		}
	}
	return -1
}
