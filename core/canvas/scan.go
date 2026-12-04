// Package canvas is moa's design canvas: folders of standalone HTML files
// that an agent writes and the window shows as a board.
//
// Nothing about a canvas is stored anywhere but the folder itself. The order
// of pages and frames comes from their names, a frame's title from its
// <title> and its size from a <meta name="moa-frame">, so the folder stays
// readable, movable and diffable without moa, and a canvas copied from
// somewhere else needs no import step.
package canvas

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Limits. A canvas is something a person looks at; a folder past these is
// generated or wrong, and reading all of it would only stall the window.
const (
	maxCanvases     = 200
	maxPagesPerCan  = 100
	maxFramesPerPag = 200
	headBytes       = 64 << 10 // how much of a frame is read for its title
	defaultFrameW   = 420
	defaultFrameH   = 330
	minFrameSide    = 80
	maxFrameSide    = 4000
)

// Frame is one design option: a standalone HTML file.
type Frame struct {
	Name  string `json:"name"`  // file name, e.g. "a-rail-panel.html"
	Title string `json:"title"` // <title>, else the name made readable
	W     int    `json:"w"`
	H     int    `json:"h"`
	Path  string `json:"path"` // path on the canvas server: canvas/page/file
	Mod   int64  `json:"mod"`  // mtime in ms, so the board can reload one frame
}

// Page is a folder of frames: the options being compared side by side.
type Page struct {
	Name   string  `json:"name"`  // folder name, e.g. "04-files-and-git"
	Title  string  `json:"title"` // the name made readable
	Frames []Frame `json:"frames"`
}

// Canvas is one folder under the canvas root.
type Canvas struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Pages  []Page `json:"pages"`
	Frames int    `json:"frames"` // total, for listings
	Mod    int64  `json:"mod"`    // newest mtime under it, in ms
}

// List names every canvas under root, newest change first, without keeping
// the pages. The gallery and `canvas list` both want this and neither wants
// to hold every frame of every canvas in memory.
func List(root string) ([]Canvas, error) {
	r, err := os.OpenRoot(root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer r.Close()
	entries, err := readDir(r, "")
	if err != nil {
		return nil, err
	}
	var out []Canvas
	for _, e := range entries {
		if !e.IsDir() || hidden(e.Name()) {
			continue
		}
		c, err := read(r, e.Name())
		if err != nil {
			continue // a folder that cannot be read is not a canvas
		}
		out = append(out, Canvas{Name: c.Name, Title: c.Title, Frames: c.Frames, Mod: c.Mod})
		if len(out) >= maxCanvases {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Mod != out[j].Mod {
			return out[i].Mod > out[j].Mod
		}
		return less(out[i].Name, out[j].Name)
	})
	return out, nil
}

// Read walks one canvas: its pages in name order, each page's frames in
// name order. Anything it does not recognise is skipped, never an error:
// a canvas is a folder people and agents write into by hand.
func Read(root, name string) (Canvas, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return Canvas{}, err
	}
	defer r.Close()
	return read(r, name)
}

// read is the walk itself. Every file it opens goes through the same root
// the server serves from, so what the board lists and what the board can
// load are always the same set: a link out of the folder is neither.
func read(r *os.Root, name string) (Canvas, error) {
	c := Canvas{Name: name, Title: readable(name)}
	entries, err := readDir(r, name)
	if err != nil {
		return Canvas{}, err
	}
	for _, e := range entries {
		if !e.IsDir() || hidden(e.Name()) || len(c.Pages) >= maxPagesPerCan {
			continue
		}
		// Every folder that is not hidden is a page, empty or not: a page
		// made a moment ago and not written to yet must not vanish from the
		// board, and nothing but the folder itself says what a page is.
		p := readPage(r, name, e.Name())
		for _, f := range p.Frames {
			if f.Mod > c.Mod {
				c.Mod = f.Mod
			}
		}
		c.Frames += len(p.Frames)
		c.Pages = append(c.Pages, p)
	}
	if c.Mod == 0 {
		if st, err := r.Stat(fsPath(name)); err == nil {
			c.Mod = st.ModTime().UnixMilli()
		}
	}
	return c, nil
}

func readPage(r *os.Root, canvas, page string) Page {
	p := Page{Name: page, Title: readable(page)}
	entries, err := readDir(r, canvas+"/"+page)
	if err != nil {
		return p
	}
	for _, e := range entries {
		if e.IsDir() || hidden(e.Name()) || !isHTML(e.Name()) || len(p.Frames) >= maxFramesPerPag {
			continue
		}
		f := Frame{
			Name: e.Name(),
			W:    defaultFrameW,
			H:    defaultFrameH,
			Path: path.Join(canvas, page, e.Name()),
		}
		title, w, h, mod, ok := readHead(r, f.Path)
		if !ok {
			// Unreadable, or a link out of the folder: the server would not
			// serve it either, so the board must not show a hole.
			continue
		}
		f.Mod = mod
		f.Title = title
		if f.Title == "" {
			f.Title = readable(strings.TrimSuffix(e.Name(), path.Ext(e.Name())))
		}
		if w > 0 && h > 0 {
			f.W, f.H = w, h
		}
		p.Frames = append(p.Frames, f)
	}
	return p
}

var (
	reTitle   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reMeta    = regexp.MustCompile(`(?is)<meta\s+[^>]*name\s*=\s*["']?moa-frame["']?[^>]*>`)
	reContent = regexp.MustCompile(`(?is)content\s*=\s*["']?\s*(\d{1,5})\s*[x×]\s*(\d{1,5})`)
)

// readHead takes the title and frame size out of a frame's first bytes.
// It is deliberately not an HTML parser: a frame is written by an agent or
// by hand and may be half-finished, and a parser that refuses such a file
// would leave a blank board where a readable name would do.
func readHead(r *os.Root, rel string) (title string, w, h int, mod int64, ok bool) {
	f, err := r.Open(fsPath(rel))
	if err != nil {
		return "", 0, 0, 0, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		return "", 0, 0, 0, false
	}
	mod = st.ModTime().UnixMilli()
	buf, err := io.ReadAll(io.LimitReader(f, headBytes))
	if err != nil && len(buf) == 0 {
		return "", 0, 0, mod, true
	}
	head := string(buf)
	if m := reTitle.FindStringSubmatch(head); m != nil {
		title = collapse(unescape(m[1]))
	}
	if m := reMeta.FindString(head); m != "" {
		if c := reContent.FindStringSubmatch(m); c != nil {
			w, _ = strconv.Atoi(c[1])
			h, _ = strconv.Atoi(c[2])
			if w < minFrameSide || h < minFrameSide || w > maxFrameSide || h > maxFrameSide {
				w, h = 0, 0
			}
		}
	}
	return title, w, h, mod, true
}

// readDir lists a folder inside the root, in one order whatever the
// filesystem hands back: case ignored, but still breaking a tie, so a board
// never shuffles between two reads.
func readDir(r *os.Root, rel string) ([]os.DirEntry, error) {
	name := fsPath(rel)
	if name == "" {
		name = "."
	}
	d, err := r.Open(name)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	entries, err := d.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(entries, func(i, j int) bool { return less(entries[i].Name(), entries[j].Name()) })
	return entries, nil
}

// fsPath is the separator os.Root wants on this platform.
func fsPath(rel string) string { return filepath.FromSlash(strings.Trim(rel, "/")) }

// readable turns "04-files-and-git" into "Files and git": the fallback when
// a frame has no <title>, and the only title a page ever has.
func readable(name string) string {
	s := strings.TrimSpace(name)
	s = strings.TrimSuffix(s, path.Ext(s))
	s = trimOrderPrefix(s)
	s = strings.NewReplacer("-", " ", "_", " ").Replace(s)
	s = collapse(s)
	if s == "" {
		return name
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// trimOrderPrefix drops the part of a name that only orders it: "04-", "a-",
// "01b-". The prefix is how a page or frame is placed, not what it is called.
func trimOrderPrefix(s string) string {
	i := strings.IndexAny(s, "-_")
	if i <= 0 || i > 4 {
		return s
	}
	head := s[:i]
	letters, digits := 0, 0
	for _, r := range head {
		switch {
		case unicode.IsDigit(r):
			digits++
		case unicode.IsLetter(r):
			letters++
		default:
			return s
		}
	}
	// "a-", "04-", "01b-" order; "ui-", "app-" are words and stay.
	if digits == 0 && letters > 1 {
		return s
	}
	rest := strings.TrimLeft(s[i+1:], "-_")
	if rest == "" {
		return s
	}
	return rest
}

func less(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la != lb {
		return la < lb
	}
	return a < b
}

func isHTML(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == ".html" || ext == ".htm"
}

// hidden skips what is not part of the design: dotfiles, and names starting
// with "_" so a folder can hold notes or a draft without becoming a page.
func hidden(name string) bool {
	return name == "" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// unescape handles the few entities a hand-written <title> is likely to use.
func unescape(s string) string {
	return strings.NewReplacer(
		"&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&apos;", "'", "&nbsp;", " ",
	).Replace(s)
}
