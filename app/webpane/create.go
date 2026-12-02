package webpane

// makeView is the platform's newView; tests replace it.
var makeView = newView

// wanted is what calls asked of a session's view. A view is made by one
// creator at a time: making a WebView2 runs a message loop, in which the
// UI's next calls already arrive; each of them made a view of its own
// (three for one tab, the stale one on top, seen on screen). Now a call
// only records what it wants, the creator makes the view and applies the
// latest wishes, and calls for a view that exists apply at once.
type wanted struct {
	bounds  *Bounds
	visible *bool // nil: the call didn't say
	url     string
	closed  bool
	made    bool // the view exists: url is a navigation, not a first page
}

// want runs on the UI thread.
func (m *Manager) want(sessionID string, change func(*wanted)) error {
	m.mu.Lock()
	v := m.views[sessionID]
	m.mu.Unlock()
	if v != nil {
		w := &wanted{made: true}
		change(w)
		apply(v, w)
		return nil
	}
	w := m.wants[sessionID]
	if w == nil {
		w = &wanted{}
		m.wants[sessionID] = w
	}
	change(w)
	if m.making {
		return nil // the creator running further down the stack makes it
	}
	return m.make(sessionID)
}

// make creates the views asked for, one at a time; it returns the error of
// the one the caller wanted.
func (m *Manager) make(caller string) error {
	m.making = true
	defer func() { m.making = false }()
	var callerErr error
	for len(m.wants) > 0 {
		var id string
		for k := range m.wants {
			id = k
			break
		}
		if m.wants[id].closed {
			delete(m.wants, id)
			continue
		}
		v, err := makeView(&m.h, id, pageScript)
		w := m.wants[id] // updated by calls made while it was being created
		delete(m.wants, id)
		if err != nil {
			if id == caller {
				callerErr = err
			}
			continue
		}
		if w.closed {
			v.Close()
			continue
		}
		m.mu.Lock()
		m.views[id] = v
		m.mu.Unlock()
		if z := m.zoomOf(id); z != 1 {
			v.SetZoom(z)
		}
		apply(v, w)
	}
	return callerErr
}

func apply(v view, w *wanted) {
	if w.url != "" {
		v.Navigate(w.url)
	}
	if w.bounds != nil {
		v.SetBounds(*w.bounds)
	}
	switch {
	case w.closed:
	case !w.made:
		// A new view shows only once it has a place; until then (an
		// agent's page) it stays hidden.
		v.SetVisible(w.visible != nil && *w.visible && w.bounds != nil)
	case w.visible != nil:
		v.SetVisible(*w.visible)
	}
}
