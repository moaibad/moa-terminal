package proto

import "time"

// Files: one directory of a session's project folder at a time, for the
// Folder panel's Files tab and the file it opens. Paths are relative to
// the project folder with forward slashes ("" is the folder itself) and
// never reach out of it.
//
// "files.list" (FilesList → []FileEntry, in commands.go) stays what it was
// for the chat bar's "@" menu: one flat, ranked list of the whole project.
// The tree needs a directory at a time, with git's word on each entry, so
// it has shapes of its own rather than more fields on that one.
const (
	MethodFilesDir    = "files.dir"    // FilesDir → DirListing
	MethodFilesRead   = "files.read"   // FilesRead → FileContent
	MethodFilesWrite  = "files.write"  // FilesWrite → FileWritten
	MethodFilesChange = "files.change" // FilesChange → FileChanged
	MethodFilesStat   = "files.stat"   // FilesStat → FileStat
)

// MaxRead is the most files.read hands back; a bigger file comes back
// Truncated and cannot be saved from the panel.
const MaxRead = 2 << 20

// FilesDir asks what one directory holds.
type FilesDir struct {
	SessionID string `json:"sessionId"`
	Path      string `json:"path,omitempty"` // "" is the project folder itself
}

type DirListing struct {
	Path      string     `json:"path"`
	Root      string     `json:"root"` // the project folder, absolute
	Entries   []DirEntry `json:"entries"`
	Truncated bool       `json:"truncated,omitempty"` // more than the panel is given
}

// DirEntry is one name in a directory. Status is what git says: "M", "A",
// "D", "R", "?", or "" where git says nothing — on a folder it is the
// roll-up of everything below, so a change never hides in a shut one.
type DirEntry struct {
	Name     string    `json:"name"`
	Dir      bool      `json:"dir,omitempty"`
	Size     int64     `json:"size,omitempty"`
	Modified time.Time `json:"modified,omitzero"`
	Status   string    `json:"status,omitempty"`
	Ignored  bool      `json:"ignored,omitempty"`
}

// FilesRead asks for a file's text. Unless, when set, is the Modified the
// caller already has: an unchanged file comes back Same, without its text.
type FilesRead struct {
	SessionID string    `json:"sessionId"`
	Path      string    `json:"path"`
	Unless    time.Time `json:"unless,omitzero"`
}

type FileContent struct {
	Path      string    `json:"path"`
	Text      string    `json:"text,omitempty"`
	Size      int64     `json:"size"`
	Modified  time.Time `json:"modified,omitzero"`
	Binary    bool      `json:"binary,omitempty"`
	Truncated bool      `json:"truncated,omitempty"`
	Same      bool      `json:"same,omitempty"`
}

// FilesWrite saves a file. Unless is the Modified the editor last read, so
// a save is refused when the file changed underneath — which it does, since
// the agent in the tab is editing the same folder. Force saves regardless.
type FilesWrite struct {
	SessionID string    `json:"sessionId"`
	Path      string    `json:"path"`
	Text      string    `json:"text"`
	Unless    time.Time `json:"unless,omitzero"`
	Force     bool      `json:"force,omitempty"`
}

type FileWritten struct {
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified,omitzero"`
}

// What FilesChange.Change may be. For newFile and newFolder, Path is the
// folder to make it in and Name is the new name; for rename, Path is the
// entry and Name is what to call it; duplicate and delete use Path alone.
const (
	FileNewFile   = "newFile"
	FileNewFolder = "newFolder"
	FileRename    = "rename"
	FileDuplicate = "duplicate"
	FileDelete    = "delete"
)

type FilesChange struct {
	SessionID string `json:"sessionId"`
	Change    string `json:"change"`
	Path      string `json:"path"`
	Name      string `json:"name,omitempty"`
}

// FileChanged is where the entry ended up ("" for a delete).
type FileChanged struct {
	Path string `json:"path"`
}

// FilesStat is what one entry is, so a delete can say what it will remove
// before it removes it.
type FilesStat struct {
	SessionID string `json:"sessionId"`
	Path      string `json:"path"`
}

type FileStat struct {
	Path    string `json:"path"`
	Dir     bool   `json:"dir,omitempty"`
	Size    int64  `json:"size"`
	Files   int    `json:"files,omitempty"`
	Folders int    `json:"folders,omitempty"`
	Partial bool   `json:"partial,omitempty"` // a folder too big to count whole
}
