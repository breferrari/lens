package core

import "strings"

// Tree is a worktree: a folder with one branch of a repository in it.
type Tree struct {
	Folder  string
	Branch  string // or the commit, if it is on none
	Main    bool   // the folder of the repository itself
	Changed int    // files, where a new folder counts as one
	Files   []Change
	Gone    bool  // its folder is missing
	Err     error // why its changes could not be counted
}

// Change is a file of a worktree that is not as it was committed. Its path begins at the worktree, and that of a new
// folder ends in a slash. One that got another name is there twice, as changed and as deleted.
type Change struct {
	Path string
	How  How
}

// How is what happened to a file, in a word to show.
type How string

const (
	Edited  How = "changed"
	Added   How = "new"
	Deleted How = "deleted"
)

// Pull finds the open pull request of a branch.
func (r Repo) Pull(branch string) (Pull, bool) {
	for _, q := range r.Pulls.Value {
		if branch != "" && q.Branch == branch {
			return q, true
		}
	}
	return Pull{}, false
}

// TreeOf is the worktree that a session is in.
func (p Picture) TreeOf(s Session) (Tree, bool) {
	_, t, ok := p.treeOf(s)
	return t, ok
}

// PullOf is the open pull request of the branch that a session is on.
func (p Picture) PullOf(s Session) (Pull, bool) {
	r, t, ok := p.treeOf(s)
	if !ok {
		return Pull{}, false
	}
	return r.Pull(t.Branch)
}

func (p Picture) treeOf(s Session) (in Repo, at Tree, ok bool) {
	for _, r := range p.Repos {
		for _, t := range r.Trees.Value { // one can be inside another, and then the inner one counts
			if inside := s.Folder == t.Folder || strings.HasPrefix(s.Folder, t.Folder+"/"); inside && !t.Gone && len(t.Folder) > len(at.Folder) {
				in, at, ok = r, t, true
			}
		}
	}
	return in, at, ok
}

// Short is a path as people write it, with ~ for the home folder.
func Short(path, home string) string {
	if rest, ok := strings.CutPrefix(path, home); ok && home != "" && (rest == "" || rest[0] == '/') {
		return "~" + rest
	}
	return path
}
