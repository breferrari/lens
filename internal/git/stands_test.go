package git

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// grove is a project with a server of its own, whose main branch has moved on.
type grove struct {
	*testing.T
	dir string
	*Stander
}

func planted(t *testing.T) grove {
	t.Helper()
	dev, r := made(t)
	g := grove{t, dev, &Stander{Repos: r}}
	server := filepath.Join(dev, "server.git")
	git(t, r, dev, "init", "-q", "--bare", "-b", "main", server)
	git(t, r, dev, "init", "-q", "-b", "main", "farm")
	g.commit("farm", "a.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
	git(t, r, g.at("farm"), "remote", "add", "origin", server)
	git(t, r, g.at("farm"), "push", "-q", "-u", "origin", "main")
	git(t, r, g.at("farm"), "remote", "set-head", "origin", "main")
	return g
}

func (g grove) at(name string) string { return filepath.Join(g.dir, name) }

func (g grove) git(name string, args ...string) string {
	g.Helper()
	return git(g.T, g.Stander.Repos, g.at(name), args...)
}

func (g grove) write(name, file, text string) {
	g.Helper()
	at := filepath.Join(g.at(name), file)
	if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o700), os.WriteFile(at, []byte(text), 0o600)); err != nil {
		g.Fatal(err)
	}
}

func (g grove) commit(name, file, text string) string {
	g.Helper()
	g.write(name, file, text)
	g.git(name, "add", "-A")
	g.git(name, "commit", "-q", "-m", file+" in "+name)
	return g.git(name, "rev-parse", "HEAD")
}

// tree adds a worktree on a branch of its own.
func (g grove) tree(branch, from string) {
	g.Helper()
	g.git("farm", "worktree", "add", "-q", "-b", branch, g.at("farm."+branch), from)
}

func (g grove) repo(past ...core.Past) core.Repo {
	g.Helper()
	repo := core.Repo{Dir: g.at("farm/.git"), Folders: []string{g.at("farm")}}
	list, err := g.Stander.Trees(g.Context(), repo)
	if err != nil {
		g.Fatal(err)
	}
	repo.Trees.Set(list, nil, time.Now())
	repo.Past.Set(past, nil, time.Now())
	return repo
}

func (g grove) look(past ...core.Past) core.Repo {
	g.Helper()
	repo := g.repo(past...)
	got, err := g.Stands(g.Context(), repo)
	repo.Stands.Set(got, err, time.Now())
	if err != nil {
		g.Fatal(err)
	}
	return repo
}

func (g grove) of(r core.Repo, name string) core.Standing {
	g.Helper()
	st, ok := r.Stands.Value.Trees[g.at(name)]
	if !ok || st.Err != nil {
		g.Errorf("%s: %+v", name, st)
	}
	return st
}

func (g grove) in(r core.Repo, name string) core.Tree {
	g.Helper()
	i := slices.IndexFunc(r.Trees.Value, func(t core.Tree) bool { return t.Folder == g.at(name) })
	if i < 0 {
		g.Fatalf("there is no %s", name)
	}
	return r.Trees.Value[i]
}

func TestHowAWorktreeStands(t *testing.T) {
	t.Parallel()
	g := planted(t)
	g.tree("clean", "main")
	g.tree("stuck", "main")
	g.tree("pushed", "main")
	g.commit("farm.stuck", "a.txt", "mine\n")
	g.commit("farm.stuck", "b.txt", "mine\n")
	g.commit("farm.pushed", "c.txt", "mine\n")
	g.git("farm.pushed", "push", "-q", "origin", "pushed") // it follows nothing, and is pushed all the same
	g.commit("farm", "a.txt", "theirs\n")
	g.git("farm", "push", "-q")
	g.git("farm", "reset", "-q", "--hard", "HEAD~1")

	g.write("farm.stuck", "b.txt", "mine\nmore\n")
	g.write("farm.stuck", "new/one.txt", "1\n2\n3") // the last line has no end
	g.write("farm.stuck", "new/pixels", "\x00\n\n")
	g.write("farm.stuck", ".gitignore", "*.log\n")
	g.write("farm.stuck", "new/much.log", strings.Repeat("no\n", 50))
	at := time.Now().Add(90 * time.Minute).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(g.at("farm.stuck"), "new/one.txt"), at, at); err != nil {
		t.Fatal(err)
	}

	r := g.look()
	if r.Stands.Value.Main != "main" || !r.Stands.Value.Fetched.IsZero() {
		t.Errorf("got %+v", r.Stands.Value)
	}
	if st := g.of(r, "farm"); !st.Tracks || st.Late != 1 || st.Behind != 0 || st.Unpushed != 0 {
		t.Errorf("the main checkout: %+v", st)
	}
	if st := g.of(r, "farm.clean"); st.Behind != 1 || st.Unpushed != 0 || st.Conflicts != nil || st.Tracks || st.Added != 0 || st.Touched.IsZero() {
		t.Errorf("clean: %+v", st)
	}
	if st := g.of(r, "farm.pushed"); st.Behind != 1 || st.Unpushed != 0 || st.Conflicts != nil {
		t.Errorf("pushed: %+v", st)
	}
	st := g.of(r, "farm.stuck")
	if st.Behind != 1 || st.Unpushed != 2 || !slices.Equal(st.Conflicts, []string{"a.txt"}) || st.Added != 1+3+1 || st.Removed != 0 || !st.Touched.Equal(at) {
		t.Errorf("stuck: %+v", st)
	}
	for _, f := range []string{"a.txt", "b.txt", "new/one.txt", "new/pixels", ".gitignore"} {
		if is, ok := st.Files[f]; !ok || (is == "") != (f != "a.txt") {
			t.Errorf("%s is %q, %v", f, is, ok)
		}
	}
	if len(st.Files) != 5 {
		t.Errorf("got %v", st.Files)
	}

	g.git("farm.clean", "fetch", "-q", "origin") // each worktree notes it for itself
	if at := g.look().Stands.Value.Fetched; time.Since(at).Abs() > time.Minute {
		t.Errorf("fetched at %v", at)
	}
}

// A new name is no new content, and a deleted file has lines too.
func TestTheLinesOfAWorktree(t *testing.T) {
	t.Parallel()
	g := planted(t)
	g.commit("farm", "b.txt", "1\n2\n")
	g.git("farm", "mv", "a.txt", "ä file.txt")
	if err := os.Remove(filepath.Join(g.at("farm"), "b.txt")); err != nil {
		t.Fatal(err)
	}
	if st := g.of(g.look(), "farm"); st.Added != 0 || st.Removed != 2 || st.Touched.IsZero() || len(st.Files) != 3 {
		t.Errorf("got %+v", st)
	}

	// Without a commit everything is new.
	g.git("", "init", "-q", "-b", "main", "fresh")
	g.write("fresh", "x.txt", "1\n2\n")
	g.git("fresh", "add", "-A")
	repo := core.Repo{Dir: g.at("fresh/.git"), Folders: []string{g.at("fresh")}}
	list, err := g.Stander.Trees(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	repo.Trees.Set(list, nil, time.Now())
	got, err := g.Stands(t.Context(), repo)
	if st := got.Trees[g.at("fresh")]; err != nil || st.Err != nil || st.Added != 2 || st.Tracks || st.Unpushed != 0 || got.Main != "" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// Invariant 5: looking whether a branch merges starts nothing that its repository names, and writes nothing into it.
func TestInvariant5TryingAMergeStartsNothing(t *testing.T) {
	t.Parallel()
	g := planted(t)
	ran := filepath.Join(t.TempDir(), "ran")
	g.commit("farm", ".gitattributes", "*.own merge=mine diff=x\n")
	g.commit("farm", "x.own", "1\n")
	g.git("farm", "push", "-q")
	g.tree("work", "main")
	g.write("farm.work", "a.txt", "mine\n")
	g.commit("farm.work", "x.own", "mine\n")
	g.write("farm", "a.txt", "theirs\n")
	g.commit("farm", "x.own", "theirs\n")
	g.git("farm", "push", "-q")
	for _, k := range []string{"merge.mine.driver", "diff.x.textconv", "diff.x.command", "diff.external", "core.pager", "core.fsmonitor"} {
		g.git("farm", "config", k, "echo "+k+" >> "+ran+"; false")
	}
	g.write("farm.work", "x.own", "more\n")
	objects := func() (n int) {
		if err := filepath.WalkDir(g.at("farm/.git/objects"), func(string, os.DirEntry, error) error { n++; return nil }); err != nil {
			t.Fatal(err)
		}
		return n
	}
	_ = os.Remove(ran) // from preparing it
	before := objects()
	st := g.of(g.look(), "farm.work")
	if !slices.Equal(st.Conflicts, []string{"a.txt"}) { // nobody can say it of the other one without its program
		t.Errorf("got %+v", st)
	}
	if b, err := os.ReadFile(ran); err == nil {
		t.Errorf("commands from the settings of the repository were run: %s", b)
	}
	if after := objects(); after != before {
		t.Errorf("the repository has %d objects more", after-before)
	}
}

// What a branch has from the one it was made from is not changed in two places.
func TestABranchBuiltOnAnotherSharesNothing(t *testing.T) {
	t.Parallel()
	g := planted(t)
	g.tree("one", "main")
	g.commit("farm.one", "b.txt", "1\n")
	g.commit("farm.one", "c.txt", "1\n")
	g.tree("two", "one")
	g.commit("farm.two", "d.txt", "1\n")
	shared := func(name string) (out []string) {
		r := g.look()
		for _, x := range r.Standing(g.in(r, name)).Shared {
			for _, f := range x.Files {
				out = append(out, f+" "+x.With[0].Label())
			}
		}
		return out
	}
	if a, b := shared("farm.one"), shared("farm.two"); a != nil || b != nil {
		t.Errorf("they share %v and %v", a, b)
	}
	g.write("farm.two", "c.txt", "2\n")
	if a, b := shared("farm.one"), shared("farm.two"); !slices.Equal(a, []string{"c.txt farm.two"}) || !slices.Equal(b, []string{"c.txt farm.one"}) {
		t.Errorf("they share %v and %v", a, b)
	}
	g.git("farm.two", "commit", "-qam", "Other")
	if a := shared("farm.one"); !slices.Equal(a, []string{"c.txt farm.two"}) {
		t.Errorf("it shares %v", a)
	}
}

// The name of a branch is not enough to call its worktree left over.
func TestWhatAWorktreeIsLeftOverFrom(t *testing.T) {
	t.Parallel()
	g := planted(t)
	for _, b := range []string{"done", "early", "again", "more", "dirty"} {
		g.tree(b, "main")
	}
	done := g.commit("farm.done", "b.txt", "1\n")
	g.commit("farm.early", "c.txt", "1\n")
	last := g.commit("farm.early", "c.txt", "2\n")
	g.git("farm.early", "reset", "-q", "--hard", "HEAD~1") // more was pushed from somewhere else
	was := g.commit("farm.more", "d.txt", "1\n")
	g.commit("farm.more", "d.txt", "2\n")
	dirty := g.git("farm.dirty", "rev-parse", "HEAD")
	g.write("farm.dirty", "e.txt", "1\n")
	past := []core.Past{
		{Number: 1, Branch: "done", Head: done, Merged: true}, {Number: 2, Branch: "early", Head: last},
		{Number: 3, Branch: "again", Head: done}, {Number: 4, Branch: "more", Head: was}, {Number: 5, Branch: "dirty", Head: dirty},
		{Number: 6, Branch: "again", Head: strings.Repeat("1", 40)}, {Number: 7, Branch: "main", Head: g.git("farm", "rev-parse", "HEAD")},
	}
	r := g.look(past...)
	got := map[string]int{}
	for _, x := range r.Trees.Value {
		if g.of(r, filepath.Base(x.Folder)); r.LeftOver(x) {
			got[x.Label()] = r.Standing(x).Left.Number
		}
	}
	if !reflect.DeepEqual(got, map[string]int{"farm.done": 1, "farm.early": 2}) {
		t.Errorf("left over are %v", got)
	}
}

// A look at what did not change asks git for little, and it says the same.
func TestWhatIsKnownOfACommitIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	g := planted(t)
	g.tree("work", "main")
	g.commit("farm.work", "a.txt", "mine\n")
	g.commit("farm", "a.txt", "theirs\n")
	g.git("farm", "push", "-q")
	log := filepath.Join(t.TempDir(), "log")
	g.Stander.Command = script(t, `echo "$*" >> '`+log+`'; exec git "$@"`)
	asked := func() string {
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	first := g.look().Stands.Value
	if said := asked(); !strings.Contains(said, "merge-tree") {
		t.Errorf("it asked %s", said)
	}
	second := g.look().Stands.Value
	if said := asked(); strings.Contains(said, "merge-tree") || strings.Contains(said, "--raw") || strings.Contains(said, "--remotes") {
		t.Errorf("it asked again: %s", said)
	}
	if !reflect.DeepEqual(first, second) || len(first.Trees[g.at("farm.work")].Conflicts) != 1 {
		t.Errorf("got %+v and then %+v", first, second)
	}
	g.commit("farm.work", "a.txt", "theirs\n")
	if st := g.of(g.look(), "farm.work"); st.Conflicts != nil || st.Unpushed != 2 {
		t.Errorf("after another commit: %+v", st)
	}
	g.git("farm.work", "push", "-q", "origin", "work")
	if st := g.of(g.look(), "farm.work"); st.Unpushed != 0 {
		t.Errorf("after a push: %+v", st)
	}
}

// Invariant 8: what is not known is not a number, and what failed says so.
func TestInvariant8HowAWorktreeStandsIsNotKnown(t *testing.T) {
	t.Parallel()
	g := planted(t)
	g.tree("work", "main")
	g.commit("farm.work", "b.txt", "1\n")
	real := g.Stander.Command
	g.Stander.Command = script(t, `case "$*" in *merge-tree*|*attr-source*) exit 129;; esac; exec git "$@"`) // too old for it
	g.commit("farm", "a.txt", "theirs\n")
	g.git("farm", "push", "-q")
	if st := g.of(g.look(), "farm.work"); st.Behind != 1 || st.Conflicts != nil {
		t.Errorf("got %+v", st)
	}
	g.Stander.Command = script(t, `case "$*" in *numstat*|*--count*) echo "fatal: odd" >&2; exit 128;; esac; exec git "$@"`)
	g.commit("farm.work", "c.txt", "1\n")
	r := g.repo()
	if got, err := g.Stands(t.Context(), r); err != nil || got.Trees[g.at("farm.work")].Err == nil {
		t.Errorf("got %+v, %v", got, err)
	}
	g.Stander.Command, g.Stander.Limit = script(t, "exec sleep 60"), 300*time.Millisecond
	if _, err := g.Stands(t.Context(), r); !errors.Is(err, errSlow) {
		t.Errorf("got %v", err)
	}
	g.Stander.Command, g.Stander.Limit = real, 0

	// Nothing says which branch is the main one.
	g.git("farm", "remote", "set-head", "origin", "--delete")
	r = g.look()
	if st := g.of(r, "farm.work"); r.Stands.Value.Main != "" || st.Behind != 0 || st.Conflicts != nil || st.Unpushed != 2 {
		t.Errorf("got %+v", r.Stands.Value)
	}
	// There is no server.
	g.git("farm", "remote", "remove", "origin")
	r = g.look()
	if st := g.of(r, "farm.work"); st.Unpushed != 0 || g.of(r, "farm").Tracks {
		t.Errorf("got %+v", r.Stands.Value)
	}
}
