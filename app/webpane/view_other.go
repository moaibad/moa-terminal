//go:build !windows && !darwin

package webpane

// Linux is not a target: no Browser pane there, but the build holds.
func newView(*host, string, string) (view, error) { return nil, ErrUnsupported }

const cutsHoles = false
