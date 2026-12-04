package canvas

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"moa/proto"
)

// Already is what `canvas new` answers when the project already has a canvas.
//
// It is an error rather than a second folder on purpose. moa cannot make an
// agent ask the user first, but it can make the shortcut fail: a message the
// agent must come back from is the only reliable way to stop a project
// collecting half a dozen near-identical canvases nobody meant to make.
type Already struct {
	Project string
	Canvas  string
	Frames  int
}

func (e *Already) Error() string {
	return fmt.Sprintf("%q already has a canvas: %s (%s). Ask the user whether to add a page there or start a separate canvas, then run `canvas new TITLE --separate` if they want a new one.",
		e.Project, e.Canvas, plural(e.Frames, "frame"))
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}

// maxSlug keeps a folder name short enough to read in a listing and to stay
// well inside the path limits of either platform.
const maxSlug = 48

// Make creates a canvas (with its first page) or another page in one, and
// hands back the folder to write frames into. It writes no HTML: what a
// design looks like is the user's and the agent's business, and a starter
// file of moa's would only be deleted or, worse, copied.
func Make(root string, st *State, project string, req proto.CanvasNew) (proto.CanvasMade, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return proto.CanvasMade{}, errors.New("canvas: a title is needed")
	}
	if req.Page {
		return addPage(root, st, project, req, title)
	}
	if !req.Separate && project != "" {
		if existing := liveCanvas(root, st, project); existing != "" {
			c, _ := Read(root, existing)
			return proto.CanvasMade{}, &Already{Project: project, Canvas: existing, Frames: c.Frames}
		}
	}
	name, err := freeName(root, slug(title))
	if err != nil {
		return proto.CanvasMade{}, err
	}
	page := "01-" + slug(title)
	if err := os.MkdirAll(filepath.Join(root, name, page), 0o755); err != nil {
		return proto.CanvasMade{}, err
	}
	st.Remember(project, name)
	return proto.CanvasMade{Canvas: name, Page: page, Dir: filepath.Join(root, name, page)}, nil
}

func addPage(root string, st *State, project string, req proto.CanvasNew, title string) (proto.CanvasMade, error) {
	name := strings.TrimSpace(req.Canvas)
	if name == "" {
		name = liveCanvas(root, st, project)
	}
	if name == "" {
		return proto.CanvasMade{}, errors.New("canvas: which canvas? name it with --canvas NAME (`canvas list` has the names), or make one with `canvas new TITLE`")
	}
	if _, err := Name(name); err != nil {
		return proto.CanvasMade{}, err
	}
	dir := filepath.Join(root, name)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return proto.CanvasMade{}, fmt.Errorf("canvas: no canvas called %q", name)
	}
	page := fmt.Sprintf("%02d-%s", nextPageNumber(root, name), slug(title))
	page, err := freePage(dir, page)
	if err != nil {
		return proto.CanvasMade{}, err
	}
	if err := os.MkdirAll(filepath.Join(dir, page), 0o755); err != nil {
		return proto.CanvasMade{}, err
	}
	st.Remember(project, name)
	return proto.CanvasMade{Canvas: name, Page: page, Dir: filepath.Join(dir, page)}, nil
}

// liveCanvas is the project's canvas if its folder is still there. One
// deleted by hand must not refuse the project a new one forever.
func liveCanvas(root string, st *State, project string) string {
	name := st.CanvasFor(project)
	if name == "" {
		return ""
	}
	if info, err := os.Stat(filepath.Join(root, name)); err == nil && info.IsDir() {
		return name
	}
	st.Forget(name)
	return ""
}

// nextPageNumber is one past the highest a page in this canvas carries, so a
// new page lands after the others however they were numbered.
func nextPageNumber(root, canvas string) int {
	entries, err := os.ReadDir(filepath.Join(root, canvas))
	if err != nil {
		return 1
	}
	high := 0
	for _, e := range entries {
		if !e.IsDir() || hidden(e.Name()) {
			continue
		}
		digits := ""
		for _, r := range e.Name() {
			if !unicode.IsDigit(r) {
				break
			}
			digits += string(r)
		}
		if n, err := strconv.Atoi(digits); err == nil && n > high {
			high = n
		}
	}
	return high + 1
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// slug turns a title into a folder name. The title itself survives in the
// frames' <title>, so nothing is lost by flattening it here.
func slug(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	s = strings.NewReplacer("&", " and ", "+", " plus ").Replace(s)
	s = notSlug.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > maxSlug {
		s = strings.Trim(s[:maxSlug], "-")
	}
	if s == "" {
		return "canvas"
	}
	return s
}

// freeName finds a name no canvas has yet, so two canvases called the same
// thing do not land in one folder.
func freeName(root, want string) (string, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	for i := 1; i <= 99; i++ {
		name := want
		if i > 1 {
			name = fmt.Sprintf("%s-%d", want, i)
		}
		if _, err := os.Stat(filepath.Join(root, name)); os.IsNotExist(err) {
			return name, nil
		}
	}
	return "", fmt.Errorf("canvas: too many canvases called %q", want)
}

func freePage(dir, want string) (string, error) {
	for i := 1; i <= 99; i++ {
		name := want
		if i > 1 {
			name = fmt.Sprintf("%s-%d", want, i)
		}
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			return name, nil
		}
	}
	return "", fmt.Errorf("canvas: too many pages called %q", want)
}
