package core

import "strings"

// Tree is a worktree: a folder with one branch of a repository in it.
type Tree struct {
	Folder  string
	Branch  string // or the commit, if it is on none
	Main    bool   // the folder of the repository itself
	Changed int    // files, where a new folder counts as one
	Gone    bool   // its folder is missing
	Err     error  // why its changes could not be counted
}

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
