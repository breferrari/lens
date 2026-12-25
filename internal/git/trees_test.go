package git

import (
	"context"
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

func changes(folder string) core.Ref { return core.Ref{Kind: core.RefChanges, Name: folder} }

func TestTheWorktreesOfAProject(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	in := func(n string) string { return filepath.Join(dev, n) }
	head := git(t, r, in("storefront"), "rev-parse", "HEAD")
	git(t, r, in("storefront.icons"), "switch", "-q", "--detach")
	git(t, r, in("storefront.empty-cart"), "mv", "src/search.ts", "src/find.ts") // one change, though it has two names
	git(t, r, in("storefront.empty-cart"), "config", "status.showUntrackedFiles", "no")
	if err := os.RemoveAll(in("storefront.delivery-dates")); err != nil {
		t.Fatal(err)
	}
	list := []core.Change{{Path: "src/find.ts", How: core.Edited}, {Path: "src/search.ts", How: core.Deleted}}
	for _, name := range []string{"src/cart1.ts", "src/cart2.ts", "src/cart3.ts"} {
		list = append(list, core.Change{Path: name, How: core.Added})
	}
	// Whichever of its folders is asked, it is the same list.
	for _, from := range []string{"storefront", "storefront.icons"} {
		got, err := r.Trees(t.Context(), core.Repo{Folders: []string{in(from)}})
		want := []core.Tree{
			{Folder: in("storefront"), Branch: "main", Main: true},
			{Folder: in("storefront.delivery-dates"), Branch: "delivery-dates", Gone: true},
			{Folder: in("storefront.empty-cart"), Branch: "empty-cart", Changed: 4, Files: list},
			{Folder: in("storefront.icons"), Branch: "at " + head[:8]},
		}
		slices.SortFunc(got, func(a, b core.Tree) int { return strings.Compare(a.Folder, b.Folder) })
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, %v, want %+v", got, err, want)
		}
	}

	// Names are read as they are, and a deleted file is one of them.
	for _, name := range []string{"src/a cart.ts", "src/größe.ts", "new/one.ts", "new/two.ts"} {
		if err := errors.Join(os.MkdirAll(in("storefront/new"), 0o700), os.WriteFile(in("storefront/"+name), nil, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(in("storefront/src/search.ts")); err != nil {
		t.Fatal(err)
	}
	files, err := r.Trees(t.Context(), core.Repo{Folders: []string{in("storefront")}})
	want := []core.Change{{Path: "src/search.ts", How: core.Deleted}, {Path: "new/", How: core.Added}, {Path: "src/a cart.ts", How: core.Added}, {Path: "src/größe.ts", How: core.Added}}
	if err != nil || files[0].Changed != 4 || !slices.Equal(files[0].Files, want) {
		t.Errorf("got %+v, %v, want %v", files, err, want)
	}

	// A repository without files of its own is not a worktree.
	git(t, r, dev, "clone", "-q", "--bare", in("shop-api"), "tools.git")
	git(t, r, in("tools.git"), "worktree", "add", "-q", in("tools"), "main")
	got, err := r.Trees(t.Context(), core.Repo{Folders: []string{in("tools")}})
	if err != nil || len(got) != 1 || got[0].Folder != in("tools") || got[0].Main {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestTheChangesOfAWorktree(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	r.Home = filepath.Dir(dev)
	at := filepath.Join(dev, "storefront.empty-cart")
	open := func(dir string) string {
		t.Helper()
		d, err := r.Open(t.Context(), changes(dir), nil)
		if err != nil {
			t.Fatal(err)
		}
		if d.Ref != changes(dir) || d.Sub != core.Short(dir, r.Home) {
			t.Errorf("got %+v, %q", d.Ref, d.Sub)
		}
		return d.Title + "\n" + text(d)
	}
	if got := open(at); got != "empty-cart\n## empty-cart\n?? src/cart1.ts\n?? src/cart2.ts\n?? src/cart3.ts\n\nNothing uncommitted in tracked files.\n" {
		t.Errorf("got %s", got)
	}
	if err := os.WriteFile(filepath.Join(at, "src/search.ts"), []byte("changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, r, at, "add", "src/search.ts", "src/cart1.ts") // what is staged is not committed either
	if got := open(at); !strings.Contains(got, "\nM  src/search.ts\n") || !strings.Contains(got, "\n+changed\n") || !strings.Contains(got, "+++ b/src/cart1.ts") {
		t.Errorf("got %s", got)
	}

	fresh := t.TempDir()
	git(t, r, fresh, "init", "-q", "-b", "first")
	if err := os.WriteFile(filepath.Join(fresh, "é.txt"), []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, r, fresh, "add", "-A")
	if got := open(fresh); !strings.HasPrefix(got, "first\n## No commits yet on first\nA  é.txt\n\ndiff") || !strings.Contains(got, "\n+one\n") {
		t.Errorf("got %s", got)
	}
	docs := filepath.Join(dev, "docs-site")
	git(t, r, docs, "switch", "-q", "--detach")
	if got := open(docs); !strings.HasPrefix(got, "at "+git(t, r, docs, "rev-parse", "--short=8", "HEAD")+"\n## HEAD (no branch)\n") {
		t.Errorf("got %s", got)
	}
}

// Invariant 8: what git could not say never looks clean.
func TestInvariant8AWorktreeGitCannotRead(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	shop := core.Repo{Folders: []string{filepath.Join(dev, "shop-api")}}
	orders := filepath.Join(dev, "shop-api.orders-table")
	if err := os.WriteFile(filepath.Join(orders, ".git"), []byte("gitdir: /nowhere\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := r.Trees(t.Context(), shop)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, x := range got {
		if (x.Err != nil) != (x.Folder == orders) || x.Gone {
			t.Errorf("got %+v", x)
		}
	}
	if _, err := r.Open(t.Context(), changes(orders), nil); err == nil {
		t.Error("its changes open")
	}
	if _, err := r.Open(t.Context(), changes(filepath.Join(dev, "gone")), nil); err == nil || err.Error() != "its folder is missing" {
		t.Errorf("got %v", err)
	}

	r.Command = script(t, "exit 3")
	if got, err := r.Trees(t.Context(), shop); err == nil || got != nil {
		t.Errorf("got %+v, %v", got, err)
	}
	r.Command, r.Limit = script(t, "exec sleep 60"), 300*time.Millisecond
	if _, err := r.Trees(t.Context(), shop); !errors.Is(err, errSlow) {
		t.Errorf("got %v", err)
	}
	if _, err := r.Open(t.Context(), changes(orders), nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}

// Invariant 5: names and changes are only text, and looking at them starts nothing.
func TestInvariant5ChangesAreOnlyText(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs, ran := filepath.Join(dev, "docs-site"), filepath.Join(t.TempDir(), "ran")
	const bad = "one\x1b[2J\x1b]52;c;aGk=\x07two \u202ethree"
	for name, text := range map[string]string{".gitattributes": "* diff=x\n", "src/search.ts": bad + "\n", "odd\x1b[2J\u202e.txt": "x\n"} {
		if err := os.WriteFile(filepath.Join(docs, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git(t, r, docs, "switch", "-q", "-c", "a\u202eb")
	for _, k := range []string{"diff.external", "diff.x.textconv", "diff.x.command", "core.pager", "core.fsmonitor"} {
		git(t, r, docs, "config", k, "touch "+ran)
	}
	git(t, r, docs, "config", "color.ui", "always")
	_ = os.Remove(ran) // from preparing it
	list, err := r.Trees(t.Context(), core.Repo{Folders: []string{docs}})
	if err != nil || len(list) != 1 || list[0].Branch != "ab" || list[0].Changed != 3 {
		t.Errorf("got %+v, %v", list, err)
	}
	d, err := r.Open(t.Context(), changes(docs), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Title + d.Sub + text(d); core.Readable(got) != got || !strings.Contains(got, "\n+onetwo three\n") {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("a command from the settings of the repository was run")
	}
}

func TestLongChangesAreCut(t *testing.T) {
	t.Parallel()
	dev, r := made(t)
	docs := filepath.Join(dev, "docs-site")
	if err := os.WriteFile(filepath.Join(docs, "src/search.ts"), []byte(strings.Repeat("a line with é in it\n", 200_000)), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := r.Open(t.Context(), changes(docs), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := text(d); len(got) > most+200 || !strings.HasSuffix(got, "é in it\n") || !strings.HasPrefix(d.Sub, "only the beginning · ") {
		t.Errorf("%d bytes, %q", len(got), d.Sub)
	}
}
