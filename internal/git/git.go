// Package git reads repositories through the git command. It changes nothing in them.
package git

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

const (
	patience = 10 * time.Second
	most     = 200_000 // bytes of a commit that are drawn
)

// Repos opens commits and the changes of a worktree, and tells which repository a folder belongs to.
type Repos struct {
	Command string        // "" means git, wherever the PATH has it
	Env     []string      // nil means the environment of Lens
	Limit   time.Duration // for opening one thing; 0 means 10 seconds
	Home    string        // the home folder, to shorten names

	// Lines gives a text its colours. The name says what kind of text it is. nil means without colours.
	Lines func(ctx context.Context, name, text string) (lines []core.Paragraph, note string)
}

var hash = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// Open implements core.Opener for commits and for the changes of a worktree. The first folder whose repository has the
// commit wins.
func (r Repos) Open(ctx context.Context, c core.Ref, folders []string) (core.Document, error) {
	if c.Kind == core.RefChanges {
		ctx, stop := context.WithTimeout(ctx, cmp.Or(r.Limit, patience))
		defer stop()
		return r.changes(ctx, c.Name)
	}
	if !hash.MatchString(c.Name) {
		return core.Document{}, fs.ErrNotExist
	}
	ctx, stop := context.WithTimeout(ctx, cmp.Or(r.Limit, patience))
	defer stop()
	var failed error
	for _, dir := range append([]string{c.In}, folders...) {
		if !filepath.IsAbs(dir) {
			continue
		}
		full, err := r.run(ctx, dir, "rev-parse", "--verify", "--quiet", c.Name+"^{commit}")
		if err == nil {
			return r.commit(ctx, c.Name, strings.TrimSpace(full), dir)
		}
		if ctx.Err() != nil {
			return core.Document{}, ctx.Err()
		}
		if e, ok := errors.AsType[*failure](err); !ok || e.code != 1 && !e.noRepository() { // 1 is how it says no
			failed = cmp.Or(failed, err)
		}
	}
	return core.Document{}, cmp.Or(failed, fs.ErrNotExist)
}

func (r Repos) commit(ctx context.Context, name, full, dir string) (core.Document, error) {
	d := core.Document{
		Ref:   core.Ref{Kind: core.RefCommit, Name: name, In: dir},
		Title: name[:min(9, len(name))], Sub: "commit in " + core.Readable(filepath.Base(dir)),
	}
	// Without the two in the middle, git would run what the settings of the repository name.
	said, err := r.run(ctx, dir, "show", "--no-color", "--no-ext-diff", "--no-textconv", "--no-show-signature", "--stat", "--patch",
		"--format=%s%n%n%an, %ar%n%n%b", full, "--")
	if err != nil {
		return core.Document{}, cmp.Or(ctx.Err(), err)
	}
	said, cut := beginning(said)
	if cut {
		d.Sub += " · only the beginning"
	}
	d.Text, d.Note = r.lines(ctx, "commit.diff", core.Readable(said))
	return d, ctx.Err()
}

// Distinct gives the first folder of each repository, in their order. Worktrees belong to one repository. Folders
// without one are left out, and a folder that git cannot tell about stays.
func (r Repos) Distinct(ctx context.Context, folders []string) (out []string) {
	seen := map[string]bool{}
	for _, dir := range folders {
		if !filepath.IsAbs(dir) {
			continue
		}
		at, err := r.shared(ctx, dir)
		if e, ok := errors.AsType[*failure](err); ok && e.noRepository() {
			continue
		}
		if err == nil && seen[at] {
			continue
		}
		if err == nil {
			seen[at] = true
		}
		out = append(out, dir)
	}
	return out
}

// shared is the folder that all worktrees of a repository have in common.
func (r Repos) shared(ctx context.Context, dir string) (string, error) {
	at, err := r.run(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	return strings.TrimSuffix(at, "\n"), err
}

// Repositories finds the repository of each folder, in their order. Folders without one are left out. If git could not
// tell about a folder, err says why, and the others are there.
func (r Repos) Repositories(ctx context.Context, folders []string) (out []core.Repo, err error) {
	ctx, stop := context.WithTimeout(ctx, cmp.Or(r.Limit, patience))
	defer stop()
	for _, dir := range folders {
		if !filepath.IsAbs(dir) {
			continue
		}
		at, failed := r.shared(ctx, dir)
		if ctx.Err() != nil {
			return out, errSlow
		}
		if failed != nil {
			if e, ok := errors.AsType[*failure](failed); !ok || !e.noRepository() {
				err = cmp.Or(err, failed)
			}
			continue
		}
		i := slices.IndexFunc(out, func(o core.Repo) bool { return o.Dir == at })
		if i < 0 {
			name := strings.TrimSuffix(filepath.Base(at), ".git") // one without files of its own is often called so
			if name == "" {
				name = filepath.Base(filepath.Dir(at))
			}
			i, out = len(out), append(out, core.Repo{Dir: at, Name: core.Readable(name)})
		}
		out[i].Folders = append(out[i].Folders, dir)
	}
	return out, err
}

// failure is a git that ended with an error.
type failure struct {
	code int
	said string
}

func (f *failure) Error() string {
	last := f.said[strings.LastIndexByte(f.said, '\n')+1:]
	if last = strings.TrimPrefix(last, "fatal: "); last == "" {
		return "git failed"
	}
	return "git failed: " + last
}

func (f *failure) noRepository() bool {
	return strings.Contains(f.said, "not a git repository") || strings.Contains(f.said, "cannot change to")
}

// run gives what git says about a folder, or little more than most of it. If git ends with an error it is what came before.
func (r Repos) run(ctx context.Context, dir string, args ...string) (string, error) {
	return r.upTo(ctx, most, nil, dir, args...)
}

// feed is run for a command that reads what it is asked.
func (r Repos) feed(ctx context.Context, in io.Reader, dir string, args ...string) (string, error) {
	return r.upTo(ctx, most, in, dir, args...)
}

func (r Repos) upTo(ctx context.Context, limit int, in io.Reader, dir string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, cmp.Or(r.Command, "git"), append([]string{"--no-pager", "--no-optional-locks", "-C", dir}, args...)...)
	env := r.Env
	if env == nil {
		env = os.Environ()
	}
	// Its words are compared, so they have to be English. It must not ask a server for what is missing, nor the user.
	c.Env = slices.Concat(env, []string{"LC_ALL=C", "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0"}) // never append: others may use it
	c.WaitDelay = time.Second
	out := start{most: limit}
	var errs bytes.Buffer
	c.Stdin, c.Stdout, c.Stderr = in, &out, &errs
	err := c.Run()
	switch e, ended := errors.AsType[*exec.ExitError](err); {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err == nil, out.full:
		return out.b.String(), nil
	case errors.Is(err, exec.ErrNotFound):
		return "", errors.New("git is not installed")
	case ended:
		return out.b.String(), &failure{e.ExitCode(), core.Readable(strings.TrimSpace(errs.String()))}
	}
	return "", fmt.Errorf("run git: %v", err) // not wrapped: a missing program is not a missing commit
}

// start keeps the start of what is written to it, and then makes the writer stop.
type start struct {
	b    bytes.Buffer
	most int
	full bool
}

func (s *start) Write(p []byte) (int, error) {
	if s.full = s.b.Len() > s.most; s.full {
		return 0, errors.New("that is enough")
	}
	return s.b.Write(p)
}
