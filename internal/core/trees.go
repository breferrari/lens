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

// Short is a path as people write it, with ~ for the home folder.
func Short(path, home string) string {
	if rest, ok := strings.CutPrefix(path, home); ok && home != "" && (rest == "" || rest[0] == '/') {
		return "~" + rest
	}
	return path
}
