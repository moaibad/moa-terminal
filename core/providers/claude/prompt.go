package claude

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"moa/core/providers"
)

// userPromptFile is the user's own addition to claude's system prompt,
// kept in moa's central config folder for the provider.
const userPromptFile = "append-prompt.md"

// appendPrompt builds the single file --append-system-prompt-file gets:
// moa's agent kit first, then the user's own text. One flag and one file,
// merged the way writeSettings merges the user's settings — a second flag
// is undocumented, and the user's text must not silently replace moa's.
func appendPrompt(stateDir, cfgDir, instructions string) (string, error) {
	user, err := os.ReadFile(filepath.Join(cfgDir, userPromptFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	var parts []string
	for _, s := range []string{instructions, string(user)} {
		if s = strings.TrimSpace(s); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	return providers.WriteInstructions(stateDir, strings.Join(parts, "\n\n")+"\n")
}
