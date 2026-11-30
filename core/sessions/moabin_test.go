package sessions

import (
	"os"
	"strings"
	"testing"

	"moa/core/launcher"
)

func TestAddMoaBinGoesFirst(t *testing.T) {
	bin := t.TempDir()
	sep := string(os.PathListSeparator)
	env := launcher.NewEnv([]string{"PATH=" + t.TempDir()})
	addMoaBin(&env, bin)
	if got := env.Get("PATH"); !strings.HasPrefix(got, bin+sep) {
		t.Fatalf("PATH = %q, want it to start with %q", got, bin)
	}
}

func TestAddMoaBinOnlyOnce(t *testing.T) {
	bin := t.TempDir()
	env := launcher.NewEnv([]string{"PATH=" + bin})
	addMoaBin(&env, bin)
	if got := env.Get("PATH"); got != bin {
		t.Fatalf("PATH = %q, want it unchanged", got)
	}
}

func TestAddMoaBinSkipsAFolderThatIsntThere(t *testing.T) {
	before := t.TempDir()
	env := launcher.NewEnv([]string{"PATH=" + before})
	addMoaBin(&env, before+"/not-installed")
	if got := env.Get("PATH"); got != before {
		t.Fatalf("PATH = %q, want no dead entry added", got)
	}
}

func TestAddMoaBinWithoutAnExistingPath(t *testing.T) {
	bin := t.TempDir()
	env := launcher.NewEnv(nil)
	addMoaBin(&env, bin)
	if got := env.Get("PATH"); got != bin {
		t.Fatalf("PATH = %q, want %q", got, bin)
	}
}
