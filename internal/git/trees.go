package git

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/breferrari/lens/internal/core"
)

const (
	atOnce    = 4                                          // how many worktrees of a repository are looked at beside each other
	nothing   = "4b825dc642cb6eb9a060e54bf8d69288fbee4904" // git's name for a tree without files
	wholeList = 32_000_000                                 // bytes: a list that is counted must not be cut
)

var errSlow = errors.New("git did not answer in time")

// quiet comes before a command that looks at files. Without the first setting, git may start a program that stays.
func quiet(args ...string) []string {
	return append([]string{"-c", "core.fsmonitor=false", "-c", "core.quotePath=false", "-c", "color.status=false"}, args...)
}

// Trees lists the worktrees of a repository, its own folder first. One that cannot be looked at says so itself.
func (r Repos) Trees(ctx context.Context, repo core.Repo) ([]core.Tree, error) {
	if len(repo.Folders) == 0 {
		return nil, errors.New("its folder is not known")
	}
	ctx, stop := context.WithTimeout(ctx, cmp.Or(r.Limit, patience))
	defer stop()
	said, err := r.upTo(ctx, wholeList, nil, repo.Folders[0], "worktree", "list", "--porcelain", "-z")
	if ctx.Err() != nil {
		return nil, errSlow
	}
	if err != nil {
		return nil, err
	}
	out := trees(said)
	var all sync.WaitGroup
	turn := make(chan struct{}, atOnce)
	for i := range out {
		all.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			r.changed(ctx, &out[i])
		})
	}
	all.Wait()
	return out, nil
}

// trees reads what git lists. A repository without files of its own is on the list, but it is no worktree.
func trees(said string) (out []core.Tree) {
	for i, block := range strings.Split(strings.TrimRight(said, "\x00"), "\x00\x00") {
		t, bare := core.Tree{Main: i == 0}, false
		for l := range strings.SplitSeq(block, "\x00") {
			switch what, value, _ := strings.Cut(l, " "); what {
			case "worktree":
				t.Folder = value
			case "HEAD":
				t.Branch = "at " + value[:min(8, len(value))]
			case "branch":
				t.Branch = core.Readable(strings.TrimPrefix(value, "refs/heads/"))
			case "bare":
				bare = true
			}
		}
		if t.Folder != "" && !bare {
			out = append(out, t)
		}
	}
	return out
}

func (r Repos) changed(ctx context.Context, t *core.Tree) {
	said, err := r.upTo(ctx, wholeList, nil, t.Folder, quiet("status", "--porcelain", "-z", "--untracked-files=normal")...)
	switch {
	case err == nil:
		t.Changed, t.Files = files(said)
	case ctx.Err() != nil:
		t.Err = errSlow
	case missing(err):
		t.Gone = true
	default:
		t.Err = err
	}
}

// files reads what git says is not committed, and counts it. A new name is one change, though the old one is a file less.
func files(said string) (n int, out []core.Change) {
	for rest := said; len(rest) > 3; n++ {
		var file, old string
		how := rest[:2]
		file, rest, _ = strings.Cut(rest[3:], "\x00")
		if strings.ContainsAny(how, "RC") { // then the old name follows
			old, rest, _ = strings.Cut(rest, "\x00")
		}
		c := core.Change{Path: file, How: core.Edited}
		switch {
		case how == "??" || how[0] == 'A':
			c.How = core.Added
		case strings.Contains(how, "D") && !strings.Contains(how, "U"):
			c.How = core.Deleted
		}
		out = append(out, c)
		if strings.Contains(how, "R") {
			out = append(out, core.Change{Path: old, How: core.Deleted})
		}
	}
	return n, out
}

func missing(err error) bool {
	e, ok := errors.AsType[*failure](err)
	return ok && strings.Contains(e.said, "cannot change to") && strings.Contains(e.said, "No such file or directory")
}

// saysNo is how git ends when what was asked for is not there.
func saysNo(err error) bool {
	e, ok := errors.AsType[*failure](err)
	return ok && e.code == 1
}

// changes shows what is not committed in a worktree.
func (r Repos) changes(ctx context.Context, dir string) (core.Document, error) {
	d := core.Document{Ref: core.Ref{Kind: core.RefChanges, Name: dir}, Sub: core.Readable(core.Short(dir, r.Home))}
	if !filepath.IsAbs(dir) {
		return d, errors.New("its folder is not known")
	}
	said, err := r.run(ctx, dir, quiet("status", "--short", "--branch", "--untracked-files=normal")...)
	if missing(err) {
		return d, errors.New("its folder is missing")
	}
	if err != nil {
		return d, err
	}
	base := "HEAD"
	hash, err := r.run(ctx, dir, "rev-parse", "--verify", "--quiet", "--short=8", "HEAD")
	if saysNo(err) { // it has no history yet
		base = nothing
	} else if err != nil {
		return d, err
	}
	branch, err := r.run(ctx, dir, "symbolic-ref", "--quiet", "--short", "HEAD")
	if saysNo(err) { // it is on no branch
		branch = "at " + hash
	} else if err != nil {
		return d, err
	}
	diff, err := r.run(ctx, dir, quiet("diff", "--no-color", "--no-ext-diff", "--no-textconv", base, "--")...)
	if err != nil {
		return d, err
	}
	d.Title = core.Readable(strings.TrimSpace(branch))
	said, cut := beginning(said)
	diff, more := beginning(diff)
	if cut || more {
		d.Sub = "only the beginning · " + d.Sub // before the path, whose end is cut in a narrow pane
	}
	head := plain(core.Readable(said) + "\n")
	if diff == "" {
		d.Text = append(head, plain("Nothing uncommitted in tracked files.")...)
		return d, nil
	}
	lines, note := r.lines(ctx, "changes.diff", core.Readable(diff))
	d.Text, d.Note = slices.Concat(head, lines), note
	return d, ctx.Err()
}

// beginning cuts a text that is too long to draw, at the end of a line.
func beginning(said string) (string, bool) {
	if len(said) <= most {
		return said, false
	}
	return said[:strings.LastIndexByte(said[:most], '\n')+1], true
}

// lines gives a change its colours.
func (r Repos) lines(ctx context.Context, name, said string) ([]core.Paragraph, string) {
	if r.Lines != nil {
		return r.Lines(ctx, name, said)
	}
	return plain(said), ""
}

func plain(said string) (out []core.Paragraph) {
	for l := range strings.SplitSeq(strings.TrimSuffix(said, "\n"), "\n") {
		out = append(out, core.Paragraph{Spans: []core.Span{{Text: l}}, Cut: true})
	}
	return out
}
