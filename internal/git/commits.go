package git

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// Commits gives, for each of these hashes that is a commit, the folders whose repository has it, and what the first of
// them says about it. It asks each folder once for all of them. A folder that cannot be asked takes nothing from the others, and is the error.
func (r Repos) Commits(ctx context.Context, hashes, folders []string) (in map[string]core.Commit, failed error) {
	hashes = slices.DeleteFunc(slices.Clone(hashes), func(h string) bool { return !hash.MatchString(h) })
	in = map[string]core.Commit{}
	if len(hashes) == 0 {
		return in, nil
	}
	first := map[string][]string{} // the commits that each folder is asked about
	for _, dir := range folders {
		if !filepath.IsAbs(dir) {
			continue
		}
		asks := strings.NewReader(strings.Join(hashes, "^{commit}\n") + "^{commit}\n")
		said, err := r.feed(ctx, asks, dir, "cat-file", "--batch-check=%(objecttype)")
		switch e, ok := errors.AsType[*failure](err); {
		case ctx.Err() != nil:
			return in, ctx.Err()
		case ok && e.noRepository(), errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			failed = cmp.Or(failed, err)
			continue
		}
		lines := strings.Split(strings.TrimSuffix(said, "\n"), "\n")
		if len(lines) != len(hashes) {
			failed = cmp.Or(failed, errors.New("git's answer could not be read"))
			continue
		}
		for i, l := range lines { // in the order of the questions
			if l == "commit" {
				c := in[hashes[i]]
				if c.In == nil {
					first[dir] = append(first[dir], hashes[i])
				}
				c.In = append(c.In, dir)
				in[hashes[i]] = c
			}
		}
	}
	for dir, list := range first {
		if err := r.about(ctx, dir, list, in); err != nil {
			failed = cmp.Or(failed, err)
		}
	}
	return in, failed
}

// about adds the subject of each commit, and the main branch if the commit is on it. That is the one that the server
// named when the repository was cloned, or else main or master.
func (r Repos) about(ctx context.Context, dir string, hashes []string, in map[string]core.Commit) error {
	said, err := r.run(ctx, dir, slices.Concat([]string{"log", "--no-walk=unsorted", "--no-color", "--no-show-signature", "--format=%H%x00%s"}, hashes, []string{"--"})...)
	if err != nil {
		return err
	}
	mains := []string{"main", "master"}
	switch named, err := r.run(ctx, dir, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); {
	case err == nil:
		mains = []string{strings.TrimPrefix(strings.TrimSpace(named), "origin/")}
	case !saysNo(err):
		return err
	}
	full := map[string]string{} // by the start that a pane named
	args := []string{"name-rev"}
	for _, m := range mains {
		args = append(args, "--refs=refs/heads/"+m, "--refs=refs/remotes/origin/"+m)
	}
	for l := range strings.Lines(said) {
		commit, subject, _ := strings.Cut(strings.TrimSuffix(l, "\n"), "\x00")
		args = append(args, commit)
		for _, h := range hashes {
			if strings.HasPrefix(commit, h) {
				c := in[h]
				c.Subject, c.Hash, full[h] = core.Readable(subject), commit, commit
				in[h] = c
			}
		}
	}
	if said, err = r.run(ctx, dir, args...); err != nil {
		return err
	}
	for l := range strings.Lines(said) { // "1f2e… main~3", or "undefined"
		commit, at, _ := strings.Cut(strings.TrimSpace(l), " ")
		at, _, _ = strings.Cut(strings.TrimPrefix(strings.TrimPrefix(at, "remotes/"), "origin/"), "~")
		at, _, _ = strings.Cut(at, "^")
		for _, h := range hashes {
			if full[h] == commit && slices.Contains(mains, at) {
				c := in[h]
				c.On = at
				in[h] = c
			}
		}
	}
	return nil
}
