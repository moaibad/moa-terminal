//go:build darwin

package webpane

import (
	"regexp"
	"testing"
)

// WebKit rejects a store identifier that isn't a UUID string, and the pane
// would then fall back to the shared default store without a word.
func TestStoreIDIsStableUUIDPerFolder(t *testing.T) {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	a := storeID("/Users/me/.moa/browser")
	if !uuid.MatchString(a) {
		t.Fatalf("storeID = %q, not a version 5 UUID", a)
	}
	if storeID("/Users/me/.moa/browser") != a {
		t.Fatal("storeID changed for the same folder")
	}
	if storeID("/Users/me/.moa/dev/browser") == a {
		t.Fatal("stable and dev share a data store")
	}
}
