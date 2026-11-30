package sessions

import (
	"os"
	"strings"

	"moa/core/launcher"
)

// addMoaBin puts moa's own bin folder first on the session's PATH, so an
// agent can run `moa_daemon …` by name. A folder that isn't there (a build
// that was never installed, or a fresh MOA_HOME) is left out rather than
// added as a dead entry, and one that is already first is not repeated.
func addMoaBin(env *launcher.Env, bin string) {
	if bin == "" {
		return
	}
	if st, err := os.Stat(bin); err != nil || !st.IsDir() {
		return
	}
	path := env.Get("PATH")
	sep := string(os.PathListSeparator)
	if path == "" {
		env.Set("PATH", bin)
		return
	}
	for _, p := range strings.Split(path, sep) {
		if strings.EqualFold(strings.TrimSpace(p), bin) {
			return
		}
	}
	env.Set("PATH", bin+sep+path)
}
