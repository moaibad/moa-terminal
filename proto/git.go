package proto

import "time"

// Git: the session's project folder as git sees it, for the Folder
// panel's Git tab and the branch strip over the chat bar. moa runs the
// git binary the user has; it never speaks the protocol itself.
const (
	MethodGitState    = "git.state"    // GitRef → GitState
	MethodGitBranches = "git.branches" // GitRef → GitBranches
	MethodGitLog      = "git.log"      // GitLogParams → []GitCommit
	MethodGitStage    = "git.stage"    // GitStage → GitDone
	MethodGitDiscard  = "git.discard"  // GitPaths → GitDone
	MethodGitCommit   = "git.commit"   // GitCommit → GitDone
	MethodGitFetch    = "git.fetch"    // GitRef → GitDone
	MethodGitPull     = "git.pull"     // GitRef → GitDone
	MethodGitPush     = "git.push"     // GitRef → GitDone
	MethodGitSwitch   = "git.switch"   // GitSwitch → GitDone
)

// MaxChanges bounds a listing: a folder with more changed files than this
// is one nobody commits from a side panel.
const MaxChanges = 1000

type GitRef struct {
	SessionID string `json:"sessionId"`
}

// GitChange is one path git has something to say about. Status is M, A, D,
// R, C, T, ? (untracked) or U (conflicted). Staged and Unstaged can both
// be true: part of a file's change is in the index and part is not.
type GitChange struct {
	Path     string `json:"path"`
	Orig     string `json:"orig,omitempty"` // where a rename came from
	Status   string `json:"status"`
	Staged   bool   `json:"staged,omitempty"`
	Unstaged bool   `json:"unstaged,omitempty"`
}

// GitState is everything the Git tab shows at rest. Repo false means the
// folder is not a repository, or git is not installed — the tab says so
// and offers nothing.
type GitState struct {
	Repo      bool        `json:"repo"`
	Branch    string      `json:"branch,omitempty"`
	Detached  bool        `json:"detached,omitempty"`
	Upstream  string      `json:"upstream,omitempty"`
	Ahead     int         `json:"ahead,omitempty"`
	Behind    int         `json:"behind,omitempty"`
	Conflicts int         `json:"conflicts,omitempty"`
	Changes   []GitChange `json:"changes"`
	Truncated bool        `json:"truncated,omitempty"`
}

// GitDone is what every call that changes something answers with: the
// state afterwards, so the panel never has to ask again, and whatever git
// printed, so a refusal is shown in git's own words rather than moa's.
type GitDone struct {
	State  GitState `json:"state"`
	Output string   `json:"output,omitempty"`
}

type GitBranch struct {
	Name    string `json:"name"`
	Current bool   `json:"current,omitempty"`
	Remote  bool   `json:"remote,omitempty"`
	Head    string `json:"head,omitempty"` // the subject of its last commit
}

type GitBranches struct {
	Current  string      `json:"current,omitempty"`
	Detached bool        `json:"detached,omitempty"`
	Branches []GitBranch `json:"branches"`
}

type GitLogParams struct {
	SessionID string `json:"sessionId"`
	Limit     int    `json:"limit,omitempty"`
}

type GitCommit struct {
	Sha     string    `json:"sha"` // short
	Subject string    `json:"subject"`
	Author  string    `json:"author,omitempty"`
	When    time.Time `json:"when,omitzero"`
}

// GitStage adds the paths to the index, or takes them out of it.
type GitStage struct {
	SessionID string   `json:"sessionId"`
	Paths     []string `json:"paths"`
	Stage     bool     `json:"stage"`
}

// GitPaths is for git.discard, which throws work away: the panel asks the
// user first, naming the files and saying it cannot be undone.
type GitPaths struct {
	SessionID string   `json:"sessionId"`
	Paths     []string `json:"paths"`
}

// GitCommitParams commits what is staged. Push pushes straight after, as
// one button rather than two.
type GitCommitParams struct {
	SessionID string `json:"sessionId"`
	Message   string `json:"message"`
	Push      bool   `json:"push,omitempty"`
}

// GitSwitch changes branch; Create makes it first, from From (or HEAD).
type GitSwitch struct {
	SessionID string `json:"sessionId"`
	Branch    string `json:"branch"`
	Create    bool   `json:"create,omitempty"`
	From      string `json:"from,omitempty"`
}
