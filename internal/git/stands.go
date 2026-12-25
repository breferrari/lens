package git

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Stander tells how the worktrees of a repository stand to what is on its server, as far as it was fetched. What it
// found out about a commit stays true, so it asks for that only once.
type Stander struct {
	Repos
	mu    sync.Mutex
	known map[string]map[string]any // by the repository, and by what was asked
}

// refs is what a repository says about its branches.
type refs struct {
	main, at string            // the main branch on origin and its commit, or ""
	remotes  string            // all branches of the servers, to see whether one changed, or "" without any
	up       map[string]string // the branch on origin that each branch follows
}

// look is one look at a repository.
type look struct {
	*Stander
	repo core.Repo
	refs refs
	mu   sync.Mutex
	old  map[string]any
	now  map[string]any // what this look needed, so that the rest can be forgotten
}

var errUnread = errors.New("git's answer could not be read")

// Stands looks at the worktrees that are in repo.Trees. One that cannot be looked at says so itself.
func (r *Stander) Stands(ctx context.Context, repo core.Repo) (out core.Stands, err error) {
	if len(repo.Folders) == 0 {
		return out, errors.New("its folder is not known")
	}
	ctx, stop := context.WithTimeout(ctx, cmp.Or(r.Limit, patience))
	defer stop()
	s := &look{Stander: r, repo: repo, now: map[string]any{}}
	if s.refs, err = r.refs(ctx, repo.Folders[0]); err != nil {
		if ctx.Err() != nil {
			err = errSlow
		}
		return out, err
	}
	r.mu.Lock()
	s.old = r.known[repo.Dir]
	r.mu.Unlock()
	list := make([]core.Standing, len(repo.Trees.Value))
	var all sync.WaitGroup
	turn := make(chan struct{}, atOnce)
	for i, t := range repo.Trees.Value {
		if t.Gone || t.Err != nil {
			continue
		}
		all.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			list[i] = s.standing(ctx, t)
		})
	}
	all.Wait()
	slow := ctx.Err() != nil
	if slow { // so the next look has less to do
		for k, v := range s.old {
			if _, ok := s.now[k]; !ok {
				s.now[k] = v
			}
		}
	}
	r.mu.Lock()
	if r.known == nil {
		r.known = map[string]map[string]any{}
	}
	r.known[repo.Dir] = s.now
	r.mu.Unlock()
	if slow {
		return out, errSlow
	}
	out.Main, out.Trees = core.Readable(s.refs.main), map[string]core.Standing{}
	for i, t := range repo.Trees.Value {
		out.Trees[t.Folder] = list[i]
		if t.Main {
			out.Fetched = fetched(repo.Dir, s.refs.up[t.Branch])
		}
	}
	core.Share(repo.Trees.Value, out.Trees)
	return out, nil
}

const onOrigin = "refs/remotes/origin/"

func (r Repos) refs(ctx context.Context, dir string) (out refs, err error) {
	said, err := r.upTo(ctx, wholeList, nil, dir, "for-each-ref", "--format=%(refname)%00%(objectname)%00%(symref)%00%(upstream)", "refs/heads", "refs/remotes")
	if err != nil {
		return out, err
	}
	out.up = map[string]string{}
	at := map[string]string{}
	var remotes strings.Builder
	for l := range strings.Lines(said) {
		p := strings.Split(strings.TrimSuffix(l, "\n"), "\x00")
		if len(p) != 4 {
			return out, errUnread
		}
		at[p[0]] = p[1]
		if name, ok := strings.CutPrefix(p[0], "refs/heads/"); ok {
			if up, ok := strings.CutPrefix(p[3], onOrigin); ok {
				out.up[core.Readable(name)] = up
			}
			continue
		}
		remotes.WriteString(p[0] + " " + p[1] + "\n")
		if p[0] == onOrigin+"HEAD" {
			out.main = strings.TrimPrefix(p[2], onOrigin)
		}
	}
	for name, up := range out.up {
		if at[onOrigin+up] == "" { // that branch is not there any more
			delete(out.up, name)
		}
	}
	if out.main != "" {
		out.at = at[onOrigin+out.main]
	}
	if out.at == "" {
		out.main = ""
	}
	out.remotes = remotes.String()
	return out, nil
}

// once gives what was found out before, or finds it out. A failure is not kept.
func once[T any](s *look, key string, find func() (T, error)) (T, error) {
	s.mu.Lock()
	v, ok := s.now[key]
	if !ok {
		v, ok = s.old[key]
	}
	if ok {
		s.now[key] = v
	}
	s.mu.Unlock()
	if ok {
		return v.(T), nil
	}
	found, err := find()
	if err == nil {
		s.mu.Lock()
		s.now[key] = found
		s.mu.Unlock()
	}
	return found, err
}

// count runs a command that answers with a number.
func (r Repos) count(ctx context.Context, dir string, args ...string) (int, error) {
	said, err := r.run(ctx, dir, args...)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(said))
	if err != nil {
		return 0, errUnread
	}
	return n, nil
}

func (s *look) standing(ctx context.Context, t core.Tree) (out core.Standing) {
	failed := func(err error) {
		if err != nil && !tooOld(err) {
			out.Err = cmp.Or(out.Err, err)
		}
	}
	out.Files = map[string]string{}
	said, err := s.run(ctx, t.Folder, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil && !saysNo(err) {
		failed(err)
		return out
	}
	head, ahead := strings.TrimSpace(said), 0 // "" if nothing is committed yet
	if head != "" {
		at, err := once(s, "time "+head, func() (int, error) {
			return s.count(ctx, t.Folder, "log", "-1", "--no-show-signature", "--format=%ct", head, "--")
		})
		if failed(err); err == nil {
			out.Touched = time.Unix(int64(at), 0)
		}
		if s.refs.main != "" {
			a, err := once(s, "apart "+head+" "+s.refs.at, func() (apart, error) { return s.apart(ctx, t.Folder, head) })
			failed(err)
			ahead = a.ahead
			maps.Copy(out.Files, a.files)
			if !t.Main || t.Branch != core.Readable(s.refs.main) {
				out.Behind, out.Conflicts = a.behind, a.conflicts
			}
		}
		if s.refs.remotes != "" {
			out.Unpushed, err = once(s, "unpushed "+head+" "+s.refs.remotes, func() (int, error) {
				return s.count(ctx, t.Folder, "rev-list", "--count", head, "--not", "--remotes")
			})
			failed(err)
		}
		if up := s.refs.up[t.Branch]; t.Main && up != "" {
			out.Late, err = s.count(ctx, t.Folder, "rev-list", "--count", onOrigin+up, "--not", head, "--")
			out.Tracks = err == nil
			failed(err)
		}
	}
	if t.Changed > 0 {
		failed(s.uncommitted(ctx, t, head, &out))
	} else {
		out.Left, err = s.left(ctx, t, head, ahead)
		failed(err)
	}
	return out
}

// tooOld says that this git does not know a question. What it would have said is left out, and that is no failure.
func tooOld(err error) bool {
	const usage = 129
	e, ok := errors.AsType[*failure](err)
	return ok && e.code == usage
}

// apart is what the commits of a worktree have that the main branch does not, and the other way round.
type apart struct {
	ahead, behind int
	files         map[string]string // what its commits changed, each with a name for its new content
	conflicts     []string
}

func (s *look) apart(ctx context.Context, dir, head string) (a apart, err error) {
	said, err := s.run(ctx, dir, "rev-list", "--left-right", "--count", s.refs.at+"..."+head, "--")
	if err != nil {
		return a, err
	}
	if _, err := fmt.Sscan(said, &a.behind, &a.ahead); err != nil {
		return a, errUnread
	}
	if a.ahead == 0 {
		return a, nil
	}
	if _, err := s.run(ctx, dir, "merge-base", s.refs.at, head); saysNo(err) { // they have nothing in common
		return a, nil
	} else if err != nil {
		return a, err
	}
	said, err = s.upTo(ctx, wholeList, nil, dir, quiet("diff", "--raw", "-z", "--no-abbrev", "--no-renames", "--no-ext-diff", "--no-textconv", s.refs.at+"..."+head, "--")...)
	if err != nil {
		return a, err
	}
	a.files = map[string]string{}
	for l := strings.Split(said, "\x00"); len(l) > 1; l = l[2:] {
		p := strings.Fields(l[0]) // both modes, both contents, and what happened
		if len(p) != 5 {
			return a, errUnread
		}
		a.files[l[1]] = p[1] + " " + p[3]
	}
	if a.behind > 0 {
		if a.conflicts, err = s.conflicts(ctx, dir, head); tooOld(err) {
			err = nil
		}
	}
	return a, err
}

// conflicts tries to merge the main branch and a commit, and gives the files that stop it. Git writes down what it merges,
// so that goes into a folder of its own. It must not see the attributes, because they can name a program to run.
func (s *look) conflicts(ctx context.Context, dir, head string) ([]string, error) {
	put, err := os.MkdirTemp("", "lens-merge-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(put) }() // the system clears that place too
	from := filepath.Join(s.repo.Dir, "objects")
	if strings.ContainsAny(from, ":\"") {
		from = strconv.Quote(from)
	}
	r := s.Repos
	if r.Env == nil {
		r.Env = os.Environ()
	}
	r.Env = slices.Concat(r.Env, []string{"GIT_OBJECT_DIRECTORY=" + put, "GIT_ALTERNATE_OBJECT_DIRECTORIES=" + from})
	said, err := r.upTo(ctx, wholeList, nil, dir, quiet("--attr-source="+nothing, "merge-tree", "--write-tree", "--name-only", "--no-messages", "-z", s.refs.at, head)...)
	if !saysNo(err) {
		return nil, err
	}
	_, said, _ = strings.Cut(said, "\x00") // the first is what came out of it
	files := strings.Split(strings.TrimRight(said, "\x00"), "\x00")
	// A file with a way of its own to be merged might merge after all.
	said, err = s.upTo(ctx, wholeList, strings.NewReader(strings.Join(files, "\x00")+"\x00"), dir, quiet("check-attr", "--stdin", "-z", "merge")...)
	if err != nil {
		return nil, err
	}
	for l := strings.Split(said, "\x00"); len(l) > 3; l = l[3:] {
		if !slices.Contains([]string{"unspecified", "set", "unset", "text", "binary"}, l[2]) {
			files = slices.DeleteFunc(files, func(f string) bool { return f == l[0] })
		}
	}
	return files, nil
}

// left finds the pull request that a worktree is left over from. The name of its branch is not enough, because a new
// branch can have an old name: its last commit has to be in that pull request, and not only because the main branch has
// it too.
func (s *look) left(ctx context.Context, t core.Tree, head string, ahead int) (core.Past, error) {
	for _, q := range s.repo.Past.Value {
		if q.Branch != t.Branch || t.Main || head == "" {
			continue
		}
		if q.Head == head {
			return q, nil
		}
		if ahead == 0 || !hash.MatchString(q.Head) {
			continue
		}
		_, err := s.run(ctx, t.Folder, "merge-base", "--is-ancestor", head, q.Head)
		if err == nil {
			return q, nil
		}
		if e, ok := errors.AsType[*failure](err); !ok || e.code != 1 && !strings.Contains(e.said, "Not a valid commit name") { // it was not fetched
			return core.Past{}, err
		}
	}
	return core.Past{}, nil
}

// uncommitted counts the lines that are not committed, and finds when they were written.
func (s *look) uncommitted(ctx context.Context, t core.Tree, head string, out *core.Standing) error {
	said, err := s.upTo(ctx, wholeList, nil, t.Folder, quiet("diff", "--numstat", "-z", "-M", "--no-ext-diff", "--no-textconv", cmp.Or(head, nothing), "--")...)
	if err != nil {
		return err
	}
	counted := map[string]bool{}
	for l := strings.Split(said, "\x00"); len(l) > 1; l = l[1:] {
		p := strings.SplitN(l[0], "\t", 3)
		if len(p) != 3 {
			return errUnread
		}
		if p[2] == "" && len(l) > 2 { // it has another name now, and both follow
			p[2], l = l[2], l[2:]
		}
		counted[p[2]] = true
		if p[0] == "-" { // a file without lines
			continue
		}
		a, e1 := strconv.Atoi(p[0])
		b, e2 := strconv.Atoi(p[1])
		if errors.Join(e1, e2) != nil {
			return errUnread
		}
		out.Added, out.Removed = out.Added+a, out.Removed+b
	}
	files, err := s.changed(ctx, t, out)
	if err != nil {
		return err
	}
	var last time.Time
	see := func(is fs.FileInfo) {
		if is.ModTime().After(last) {
			last = is.ModTime()
		}
	}
	for _, f := range files {
		at := filepath.Join(t.Folder, f)
		is, err := os.Lstat(at)
		n := 0
		if err == nil {
			if see(is); !counted[f] {
				n, err = lines(ctx, at, is)
			}
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) { // one can go at any moment
			if e, ok := errors.AsType[*fs.PathError](err); ok {
				err = e.Err
			}
			return fmt.Errorf("a changed file could not be read: %w", err)
		}
		out.Added += n
	}
	if last.IsZero() { // all were deleted, and only their folders know when
		for _, c := range t.Files {
			if is, err := os.Stat(filepath.Dir(filepath.Join(t.Folder, c.Path))); err == nil {
				see(is)
			}
		}
	}
	if last.After(out.Touched) {
		out.Touched = last
	}
	return nil
}

// changed notes every file that is not committed, also those in new folders, and gives the ones that are there.
func (s *look) changed(ctx context.Context, t core.Tree, out *core.Standing) (files []string, err error) {
	var inside []string
	for _, c := range t.Files {
		if strings.HasSuffix(c.Path, "/") {
			inside = append(inside, ":(top,literal)"+c.Path)
			continue
		}
		if out.Files[c.Path] = ""; c.How != core.Deleted {
			files = append(files, c.Path)
		}
	}
	if len(inside) == 0 {
		return files, nil
	}
	said, err := s.upTo(ctx, wholeList, nil, t.Folder, append(quiet("ls-files", "--others", "--exclude-standard", "-z", "--"), inside...)...)
	if err != nil {
		return nil, err
	}
	for f := range strings.SplitSeq(strings.TrimSuffix(said, "\x00"), "\x00") {
		if f != "" {
			out.Files[f], files = "", append(files, f)
		}
	}
	return files, nil
}

// lines counts those of a file that is not in git, as git would.
func lines(ctx context.Context, at string, is fs.FileInfo) (n int, err error) {
	if is.Mode()&fs.ModeSymlink != 0 {
		return 1, nil
	}
	if !is.Mode().IsRegular() {
		return 0, nil
	}
	f, err := os.Open(at)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }() // it was only read
	const begins = 8000              // bytes: with a zero in them, git takes a file for one without lines
	b, last := make([]byte, 64<<10), byte('\n')
	for first := true; ; first = false {
		got, err := io.ReadFull(f, b)
		if first && bytes.IndexByte(b[:min(got, begins)], 0) >= 0 {
			return 0, nil
		}
		if n += bytes.Count(b[:got], []byte("\n")); got > 0 {
			last = b[got-1]
		}
		switch {
		case ctx.Err() != nil:
			return 0, ctx.Err()
		case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
			if last != '\n' {
				n++
			}
			return n, nil
		case err != nil:
			return 0, err
		}
	}
}

var branchIn = regexp.MustCompile(`^[0-9a-f]+\t[^\t]*\tbranch '(.*)' of `)

// fetched is when a branch was fetched last, or zero if nothing says it. Each worktree notes what was fetched from there.
func fetched(dir, branch string) (at time.Time) {
	files := []string{filepath.Join(dir, "FETCH_HEAD")}
	list, _ := os.ReadDir(filepath.Join(dir, "worktrees")) // there may be none
	for _, d := range list {
		files = append(files, filepath.Join(dir, "worktrees", d.Name(), "FETCH_HEAD"))
	}
	for _, f := range files {
		is, err := os.Stat(f)
		if err != nil || !is.ModTime().After(at) {
			continue
		}
		b, _ := os.ReadFile(f) // one that cannot be read says nothing
		for l := range strings.Lines(string(b)) {
			if m := branchIn.FindStringSubmatch(l); m != nil && m[1] == branch {
				at = is.ModTime()
				break
			}
		}
	}
	return at
}
