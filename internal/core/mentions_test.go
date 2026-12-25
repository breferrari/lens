package core

import (
	"strings"
	"testing"
	"time"
)

func TestWhichPanesAreRead(t *testing.T) {
	t.Parallel()
	panes := []Pane{
		{ID: "far", Group: "s1", Label: "work", Window: "w0"}, {ID: "other", Group: "s2", Label: "play", Window: "w9"},
		{ID: "lens", Group: "s1", Label: "work", Window: "w1"}, {ID: "near", Group: "s1", Label: "work", Window: "w1"},
	}
	for _, c := range []struct{ own, watch, want string }{
		{"lens", "", "near far"}, // those one sees come first
		{"lens", "s2", "other"},
		{"lens", "play", "other"}, // as the command of the terminal takes a name too
		{"lens", "work", "near far"},
		{"", "s1", "far lens near"}, // Lens may run elsewhere
		{"", "", "the pane of Lens is not certain"},
		{"gone", "", "the pane of Lens is not certain"},
		{"lens", "s3\x1b[2J", "LENS_WATCH: no session s3"},
	} {
		got, err := Beside(panes, PaneID(c.own), c.watch)
		var ids []string
		for _, p := range got {
			ids = append(ids, string(p.ID))
		}
		said := strings.Join(ids, " ")
		if err != nil {
			said = err.Error()
		}
		if said != c.want {
			t.Errorf("from %q, watching %q: got %q, want %q", c.own, c.watch, said, c.want)
		}
	}
	// A terminal without sessions and windows has all its panes in one.
	if got, err := Beside([]Pane{{ID: "a"}, {ID: "lens"}, {ID: "b"}}, "lens", ""); err != nil || len(got) != 2 {
		t.Errorf("got %v, %v", got, err)
	}
}

func named(p Picture) (out []string) {
	for _, n := range p.Named() {
		s := n.Text
		if n.Pull != nil {
			s += " is " + n.Pull.Title
		}
		if n.Tree != nil {
			s += " is the worktree " + n.Tree.Branch
		}
		for i, t := range n.Trees {
			s += [...]string{" " + string(n.How) + " in ", " and "}[min(i, 1)] + t.Branch
		}
		if n.Ref.Kind != RefIssue {
			s += " > " + n.Ref.Name
		}
		out = append(out, s)
	}
	return out
}

func shops() (p Picture) {
	shop, docs := Repo{Dir: "/shop/.git", Name: "shop", Folders: []string{"/shop", "/shop.b"}}, Repo{Dir: "/docs/.git", Name: "docs", Folders: []string{"/docs"}}
	shop.Trees.Value = []Tree{
		{Folder: "/shop", Branch: "main", Main: true, Files: []Change{{"both.go", Edited}, {"gone.go", Deleted}, {"torn.go", Deleted}}},
		{Folder: "/shop.b", Branch: "b", Changed: 4, Files: []Change{{"both.go", Edited}, {"cart/one.go", Edited}, {"new/", Added}, {"torn.go", Edited}}},
	}
	shop.Pulls.Value = []Pull{{Ref: Ref{Kind: RefIssue, Name: "acme/shop#42", In: "acme/shop"}, Number: 42, Title: "Keep the cart"}}
	docs.Trees.Value = []Tree{{Folder: "/docs", Branch: "main", Main: true, Files: []Change{{"README.md", Edited}}}}
	docs.Pulls.Value = []Pull{{Ref: Ref{Kind: RefIssue, Name: "acme/docs#7", In: "acme/docs"}, Number: 7, Title: "Say more"}}
	p.Repos = []Repo{shop, docs}
	return p
}

func TestWhatIsKnownAboutAMention(t *testing.T) {
	t.Parallel()
	number := func(name, folder string) Mention {
		r := Ref{Kind: RefIssue, Name: name}
		if name[0] == '#' {
			r.In = folder
		}
		return Mention{Text: name, Ref: r, Folder: folder}
	}
	file := func(text, at string) Mention { return Mention{Text: text, Ref: Ref{Kind: RefFile, Name: at}} }
	lost := func(text, at string) Mention {
		return Mention{Text: text, Ref: Ref{Kind: RefFile, Name: text}, Lost: at}
	}
	for name, c := range map[string]struct {
		list []Mention
		want string
	}{
		"a number of its pane":           {[]Mention{number("#42", "/shop.b")}, "#42 is Keep the cart"},
		"a number of a folder in it":     {[]Mention{number("#42", "/shop/src")}, "#42 is Keep the cart"},
		"the same number elsewhere":      {[]Mention{number("#42", "/docs"), number("#42", "/shop")}, "docs #42; shop #42 is Keep the cart"},
		"a number of nobody knows what":  {[]Mention{number("#42", "/x"), number("acme/shop#42", "/docs")}, "acme/shop#42 is Keep the cart"},
		"a number with its project":      {[]Mention{number("shop #42", "/docs"), number("#42", "/shop"), number("Acme/Shop#42", "")}, "shop #42 is Keep the cart"},
		"a number with a worktree":       {[]Mention{number("shop.b #42", "")}, "shop.b #42 is Keep the cart"},
		"a number of another owner":      {[]Mention{number("other/shop#42", "/shop"), number("acme/shop#42", "/shop")}, "other/shop#42; acme/shop#42 is Keep the cart"},
		"a number without a pull":        {[]Mention{number("#43", "/shop")}, "#43"},
		"changed here":                   {[]Mention{file("README.md", "/docs/README.md")}, "README.md changed in main > /docs/README.md"},
		"changed in another worktree":    {[]Mention{file("cart/one.go", "/shop/cart/one.go")}, "cart/one.go changed in b > /shop.b/cart/one.go"},
		"changed in two":                 {[]Mention{file("both.go", "/shop.b/both.go")}, "both.go changed in b and main > /shop.b/both.go"},
		"in a new folder":                {[]Mention{file("a.go", "/shop.b/new/deep/a.go"), file("new.d", "/shop.b/new")}, "a.go new in b > /shop.b/new/deep/a.go; new.d new in b > /shop.b/new"},
		"deleted":                        {[]Mention{lost("gone.go", "/shop/gone.go")}, "gone.go deleted in main > /shop"},
		"deleted, and there elsewhere":   {[]Mention{file("gone.go", "/shop.b/gone.go")}, "gone.go deleted in main > /shop"},
		"deleted here, changed there":    {[]Mention{lost("torn.go", "/shop/torn.go")}, "torn.go changed in main and b > /shop.b/torn.go"},
		"not changed":                    {[]Mention{file("a.go", "/shop/a.go")}, "a.go > /shop/a.go"},
		"a worktree":                     {[]Mention{file("shop.b", "/shop.b")}, "shop.b is the worktree b > /shop.b"},
		"in no project":                  {[]Mention{file("a.go", "/x/a.go")}, "a.go > /x/a.go"},
		"one name in two projects":       {[]Mention{file("README.md", "/shop/README.md"), file("README.md", "/docs/README.md")}, "README.md > /shop/README.md; README.md changed in main > /docs/README.md"},
		"one name, and nothing about it": {[]Mention{file("a.go", "/shop/a.go"), file("a.go", "/docs/a.go")}, "a.go > /shop/a.go"},
		"one file from two worktrees":    {[]Mention{file("both.go", "/shop/both.go"), file("both.go", "/shop.b/both.go")}, "both.go changed in main and b > /shop/both.go"},
	} {
		p := shops()
		p.Mentions.Value = c.list
		if got := strings.Join(named(p), "; "); got != c.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, c.want)
		}
	}
}

// What was named last is first. What was there before Lens looked has no time, and keeps the order of the panes.
func TestTheOrderOfMentions(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	p := Picture{Sessions: Source[[]Session]{Value: []Session{{Name: "lost"}, {Name: "shop", Pane: "1"}}}}
	note := func(name string, pane PaneID, seen time.Time) Mention {
		return Mention{Text: name, Ref: Ref{Kind: RefNote, Name: name}, Pane: pane, Seen: seen}
	}
	p.Mentions.Value = []Mention{note("a", "", time.Time{}), note("b", "1", time.Time{}), note("c", "2", at), note("d", "1", at.Add(time.Minute)), note("c", "1", at.Add(time.Hour))}
	var got []string
	for _, n := range p.Named() {
		got = append(got, n.Text+n.From)
	}
	if want := "cshop dshop a bshop"; strings.Join(got, " ") != want {
		t.Errorf("got %v, want %s", got, want)
	}
}
