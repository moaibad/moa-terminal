package providers

import "os"

// AddDirArgs turns LaunchRequest.AddDirs into `--add-dir <dir>` pairs (claude
// and agy), skipping folders that don't exist: an agent may refuse to start
// on a missing one. Callers put these first in the arguments because
// claude's --add-dir takes several values and only a following flag ends
// the list.
func AddDirArgs(dirs []string) []string {
	var args []string
	for _, d := range dirs {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			args = append(args, "--add-dir", d)
		}
	}
	return args
}
