package opencode

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// withInstructions adds the file holding moa's agent kit to opencode's
// top-level "instructions" (paths whose contents reach the agent as ambient
// instructions), merged into OPENCODE_CONFIG_CONTENT. opencode has no
// --append-system-prompt, so this is its only way in. The user's own
// entries and their order are kept: replacing the list would drop them.
func withInstructions(content, path string) (string, error) {
	if path == "" {
		return content, nil
	}
	if strings.TrimSpace(content) == "" {
		content = "{}"
	}
	top, ok := objectMembers([]byte(content))
	if !ok {
		return "", errors.New("OPENCODE_CONFIG_CONTENT is not a JSON object, so moa's instructions can't be added to it")
	}
	var list []json.RawMessage
	i := find(top, "instructions")
	if i >= 0 && len(strings.TrimSpace(string(top[i].val))) > 0 && string(top[i].val) != "null" {
		if err := json.Unmarshal(top[i].val, &list); err != nil {
			return "", fmt.Errorf("OPENCODE_CONFIG_CONTENT instructions: must be an array of paths")
		}
	}
	entry, err := json.Marshal(path)
	if err != nil {
		return "", err
	}
	for _, e := range list {
		if string(e) == string(entry) {
			return content, nil // a restart must not add it twice
		}
	}
	val, err := json.Marshal(append(list, entry))
	if err != nil {
		return "", err
	}
	if i >= 0 {
		top[i].val = val
	} else {
		top = append(top, member{"instructions", val})
	}
	return string(encodeObject(top)), nil
}
