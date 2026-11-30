package providers

import (
	"os"
	"path/filepath"
)

// InstructionsFile is the name every provider writes moa's agent kit to,
// inside the session's own state folder. One name, so a session's folder
// reads the same whichever agent it runs.
const InstructionsFile = "moa-instructions.md"

// WriteInstructions saves text in the session's state folder and returns
// its path, or "" when there is nothing to write. The folder is moa's own
// (~/.moa/state/sessions/<id>), never the user's project, and it goes when
// the session does.
func WriteInstructions(stateDir, text string) (string, error) {
	if text == "" || stateDir == "" {
		return "", nil
	}
	path := filepath.Join(stateDir, InstructionsFile)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
