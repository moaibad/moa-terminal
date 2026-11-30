package footprint

import (
	"os"
	"testing"

	"moa/core/home"
)

func TestRecordListForget(t *testing.T) {
	m := Open(home.Paths{Root: t.TempDir()})
	if list, err := m.List(); err != nil || len(list) != 0 {
		t.Fatalf("fresh manifest: %v %v", list, err)
	}
	if err := m.Record(Entry{Kind: KindAgyPlugin, Name: "moa", Path: "/a"}); err != nil {
		t.Fatal(err)
	}
	first, _ := m.List()
	// Recording it again refreshes it, keeping when it was first added.
	if err := m.Record(Entry{Kind: KindAgyPlugin, Name: "moa", Path: "/b"}); err != nil {
		t.Fatal(err)
	}
	list, _ := m.List()
	if len(list) != 1 || list[0].Path != "/b" || list[0].Added != first[0].Added {
		t.Fatalf("after re-record: %+v", list)
	}
	if !m.Has(KindAgyPlugin, "moa") || m.Has(KindAgyPlugin, "other") {
		t.Fatal("Has is wrong")
	}
	if err := m.Forget(KindAgyPlugin, "moa"); err != nil {
		t.Fatal(err)
	}
	if list, _ := m.List(); len(list) != 0 {
		t.Fatalf("after forget: %+v", list)
	}
}

// A corrupt manifest is an error, never an empty list: that would make
// uninstall leave what it records behind.
func TestCorruptManifestIsAnError(t *testing.T) {
	m := Open(home.Paths{Root: t.TempDir()})
	if err := m.Record(Entry{Kind: KindAgyPlugin, Name: "moa"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.Path(), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := m.List(); err == nil {
		t.Fatal("a corrupt manifest read as empty")
	}
}
