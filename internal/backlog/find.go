package backlog

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Reader finds projects and reads them. It keeps what it read, so a file that did not change is not read again.
type Reader struct {
	mu    sync.Mutex
	files map[string]kept
	busy  map[string]bool // the grounds that it is looking at
}

// kept is what a file said when it had this size and this time.
type kept struct {
	size int64
	at   time.Time
	got  any
	err  error
}

// Boards gives the projects that the folders of a ground are in. One that cannot be read is among them, with the reason.
// The error says that the disk did not answer in time.
func (r *Reader) Boards(ctx context.Context, g core.Ground) ([]core.Board, error) {
	r.mu.Lock()
	busy := r.busy[g.Dir]
	if !busy {
		if r.busy == nil {
			r.busy = map[string]bool{}
		}
		r.busy[g.Dir] = true
	}
	r.mu.Unlock()
	if busy { // nothing can end a read of a disk that is gone, so there must not be more of them each time
		return nil, errors.New("its folder does not answer")
	}
	return core.Within(ctx, func() ([]core.Board, error) {
		defer func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			delete(r.busy, g.Dir)
		}()
		return r.boards(g), nil
	})
}

// project is one that was found: a folder in every worktree, or one alone.
type project struct {
	dir   string // in the main worktree
	in    string // from the worktree
	trees []core.Tree
	works map[string][]string // by the folder of the worktree
}

func (r *Reader) boards(g core.Ground) (out []core.Board) {
	trees := slices.Clone(g.Trees)
	for i := range trees {
		trees[i].Folder = real(trees[i].Folder)
	}
	var found []*project
	at := func(dir string) *project {
		p := &project{dir: dir, in: ".", trees: []core.Tree{{Folder: dir}}, works: map[string][]string{}}
		if t := holds(trees, dir); t != "" {
			p.in, _ = filepath.Rel(t, dir) // both are whole paths
			p.dir, p.trees = filepath.Join(trees[0].Folder, p.in), trees
		}
		if i := slices.IndexFunc(found, func(f *project) bool { return f.dir == p.dir }); i >= 0 {
			return found[i]
		}
		found = append(found, p)
		return p
	}
	if len(trees) > 0 { // the others may be older than its tasks
		if dir := above(trees[0].Folder); holds(trees, dir) != "" {
			at(dir)
		}
	}
	for _, f := range g.Folders {
		here := real(f)
		dir, tree := above(here), holds(trees, here)
		if tree != "" && len(found) > 0 && holds(trees, dir) == "" { // none of its own, but its repository has some
			for _, p := range found {
				p.works[tree] = append(p.works[tree], f)
			}
			continue
		}
		if dir == "" {
			continue
		}
		p := at(dir)
		if tree == "" {
			tree = p.trees[0].Folder
		}
		p.works[tree] = append(p.works[tree], f)
	}
	for _, p := range found {
		if b, there := r.board(p, g.Err); there {
			out = append(out, b)
		}
	}
	return out
}

// real is a folder without links, or as it is if nothing is there.
func real(folder string) string {
	if r, err := filepath.EvalSymlinks(folder); err == nil {
		return r
	}
	return folder
}

// holds is the worktree that a folder is in. One can be inside another.
func holds(trees []core.Tree, folder string) (in string) {
	for _, t := range trees {
		if (folder == t.Folder || strings.HasPrefix(folder, t.Folder+string(filepath.Separator))) && len(t.Folder) > len(in) {
			in = t.Folder
		}
	}
	return in
}

// above is the nearest folder that has settings of Backlog.md, from this one upwards, or "".
func above(folder string) string {
	if !filepath.IsAbs(folder) {
		return ""
	}
	for {
		for _, at := range places {
			if _, err := os.Stat(filepath.Join(folder, at.file)); err == nil {
				return folder
			}
		}
		up := filepath.Dir(folder)
		if up == folder {
			return ""
		}
		folder = up
	}
}

func (r *Reader) board(p *project, missing error) (core.Board, bool) {
	var copies []core.Copy
	var gone []core.Unread
	var says Config
	for _, t := range p.trees {
		if _, err := os.Stat(t.Folder); err != nil {
			err = bare(err)
			if errors.Is(err, fs.ErrNotExist) {
				err = errors.New("its folder is missing")
			}
			gone = append(gone, core.Unread{Name: "the worktree " + core.Readable(filepath.Base(t.Folder)), Err: err})
			continue
		}
		c, config := r.copy(filepath.Join(t.Folder, p.in))
		c.Tree, c.Works = t, p.works[t.Folder]
		if len(says.Statuses) == 0 {
			says = config
		}
		copies = append(copies, c)
	}
	b := core.Join(p.dir, core.Readable(filepath.Base(p.dir)), copies)
	if b.Err == nil && len(b.Statuses) == 0 { // it went away just now
		return b, false
	}
	b.Unread = append(b.Unread, gone...)
	if missing != nil {
		b.Unread = append(b.Unread, core.Unread{Name: "other worktrees", Err: missing})
	}
	for _, name := range says.Projects {
		dir, err := inner(p.dir, name)
		if err != nil {
			b.Unread = append(b.Unread, core.Unread{Name: "the project " + name, Err: err})
			continue
		}
		b.Projects = append(b.Projects, dir)
	}
	return b, true
}

// inner is the folder of a project that a workspace names. It has to be in the workspace, also if it is a link.
func inner(workspace, name string) (string, error) {
	outside := errors.New("it is outside the workspace")
	if !filepath.IsLocal(name) {
		return "", outside
	}
	dir, err := filepath.EvalSymlinks(filepath.Join(workspace, name))
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("its folder is missing")
	}
	if err != nil {
		return "", bare(err)
	}
	if in, err := filepath.Rel(workspace, dir); err != nil || !filepath.IsLocal(in) {
		return "", outside
	}
	return dir, nil
}

var idOf = regexp.MustCompile(`(?i)^([a-z]+-\d+(?:\.\d+)*)\b`) // at the start of the name of a file

// copy reads a project in one folder. Without settings of Backlog.md there it is empty: a folder that is only called
// backlog may be anything.
func (r *Reader) copy(dir string) (core.Copy, Config) {
	c, err := r.settings(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return core.Copy{}, c
	}
	if err != nil {
		return core.Copy{Err: err}, c
	}
	p := core.Copy{Name: c.Name, Statuses: c.Statuses}
	folder := filepath.Join(dir, c.Folder)
	for _, away := range []string{"completed", "archive/tasks"} {
		files, err := list(filepath.Join(folder, away))
		if err != nil {
			p.Unread = append(p.Unread, core.Unread{Name: "the folder " + away, Err: err})
		}
		for _, f := range files {
			if id := idOf.FindString(f); id != "" {
				p.Away = append(p.Away, strings.ToUpper(id))
			}
		}
	}
	tasks := filepath.Join(folder, "tasks")
	files, err := list(tasks)
	if err != nil {
		p.Err = fmt.Errorf("the folder could not be read: %w", err)
		return p, c
	}
	for _, f := range files {
		if !taskFile.MatchString(f) {
			continue
		}
		t, err := once(r, filepath.Join(tasks, f), ParseTask)
		if errors.Is(err, fs.ErrNotExist) { // it moved just now
			continue
		}
		t.File = core.Readable(f)
		if err != nil {
			p.Unread = append(p.Unread, core.Unread{Name: t.File, Err: err})
			continue
		}
		p.Tasks = append(p.Tasks, t)
	}
	r.forget(tasks, files)
	return p, c
}

// list is the names in a folder. A new project has none yet, and that is no failure.
func list(folder string) (names []string, err error) {
	files, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	for _, f := range files {
		names = append(names, f.Name())
	}
	return names, bare(err)
}

// once gives what a file says, and reads it only if it is not as it was the last time.
func once[T any](r *Reader, path string, parse func([]byte) (T, error)) (got T, err error) {
	s, err := os.Stat(path)
	if err != nil {
		return got, bare(err)
	}
	r.mu.Lock()
	k, known := r.files[path]
	r.mu.Unlock()
	if known && k.size == s.Size() && k.at.Equal(s.ModTime()) {
		return k.got.(T), k.err
	}
	text, err := read(path)
	if err != nil { // this can pass without a change of the file
		return got, bare(err)
	}
	got, err = parse(text)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.files == nil {
		r.files = map[string]kept{}
	}
	r.files[path] = kept{s.Size(), s.ModTime(), got, err}
	return got, err
}

// forget drops what is kept of the files of a folder that are not there any more.
func (r *Reader) forget(folder string, there []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for path := range r.files {
		if filepath.Dir(path) == folder && !slices.Contains(there, filepath.Base(path)) {
			delete(r.files, path)
		}
	}
}

// bare is an error without the path in it, because the name of the file stands beside it. Something below a file is not
// there.
func bare(err error) error {
	if e, ok := errors.AsType[*fs.PathError](err); ok {
		err = e.Err
	}
	if errors.Is(err, syscall.ENOTDIR) {
		return fs.ErrNotExist
	}
	return err
}
