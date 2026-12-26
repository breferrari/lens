package core

import (
	"fmt"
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
		"one name in two projects":       {[]Mention{file("README.md", "/shop/README.md"), file("README.md", "/docs/README.md")}, "shop README.md > /shop/README.md; docs README.md changed in main > /docs/README.md"},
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

// One commit is one mention, however much of its id was written, and the one of a pull request is that pull request.
func TestACommitAmongTheMentions(t *testing.T) {
	t.Parallel()
	at := time.Unix(1000, 0)
	const one, two = "1dc71e63aa00000000000000000000000000beef", "2dc71e63aa00000000000000000000000000beef"
	commit := func(hash, in string, long int, pane PaneID, ago time.Duration) Mention {
		return Mention{Text: hash[:long], Ref: Ref{Kind: RefCommit, Name: hash[:long], In: in}, Pane: pane, Folder: in, Seen: at.Add(-ago), Commit: Commit{Hash: hash, Subject: "Do it"}}
	}
	number := func(name, in string, pane PaneID, ago time.Duration) Mention {
		return Mention{Text: name, Ref: Ref{Kind: RefIssue, Name: name, In: in}, Pane: pane, Folder: in, Seen: at.Add(-ago)}
	}
	merged := Number{Ref: Ref{Kind: RefIssue, Name: "acme/shop#40", In: "acme/shop"}, Number: 40, Title: "Old", State: "merged", Pull: true}
	open := Number{Ref: Ref{Kind: RefIssue, Name: "acme/shop#42", In: "acme/shop"}, Number: 42, Title: "Keep the cart", State: "open", Pull: true}
	for name, c := range map[string]struct {
		of   map[string]Number
		list []Mention
		want string
	}{
		"at two lengths":     {nil, []Mention{commit(one, "/shop", 9, "1", 5*time.Minute), commit(one, "/shop.b", 7, "2", time.Minute)}, "1dc71e6 from two at 940 Do it"},
		"two commits":        {nil, []Mention{commit(one, "/shop", 7, "1", 0), commit(two, "/shop", 7, "1", time.Second)}, "1dc71e6 from one at 1000 Do it; 2dc71e6 from one at 999 Do it"},
		"of no pull request": {map[string]Number{one: {}}, []Mention{commit(one, "/shop", 7, "1", 0)}, "1dc71e6 from one at 1000 Do it"},
		"of one with a card": {map[string]Number{one: open}, []Mention{commit(one, "/shop.b", 7, "2", 0)}, "#42 from two at 1000 is Keep the cart"},
		"named after its number": {map[string]Number{one: open, two: open}, []Mention{number("#42", "/shop", "1", 5*time.Minute), commit(one, "/shop", 7, "2", time.Minute), commit(two, "/shop", 7, "1", 2*time.Minute)},
			"#42 from two at 940 is Keep the cart"},
		"of one that is merged":           {map[string]Number{one: merged}, []Mention{commit(one, "/shop", 7, "1", 0)}, "#40 from one at 1000 merged Old"},
		"of one that is merged and named": {map[string]Number{one: merged}, []Mention{commit(one, "/shop", 7, "1", time.Minute), number("shop #40", "/docs", "2", 0)}, "shop #40 from two at 1000 merged Old"},
	} {
		p := shops()
		p.Sessions.Value = []Session{{Name: "one", Pane: "1"}, {Name: "two", Pane: "2"}}
		p.Repos[0].Of, p.Mentions.Value = c.of, c.list
		if name == "of one that is merged and named" {
			p.Repos[0].Numbers.Value = []Number{merged}
		}
		var got []string
		for _, n := range p.Named() {
			s := fmt.Sprintf("%s from %s at %d", n.Text, n.From, n.Seen.Unix())
			switch {
			case n.Pull != nil:
				s += " is " + n.Pull.Title
			case n.Says != nil:
				s += " " + n.Says.State + " " + n.Says.Title
			default:
				s += " " + n.Commit.Subject
			}
			got = append(got, s)
		}
		if got := strings.Join(got, "; "); got != c.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, c.want)
		}
	}
}

// A whole path is not a name. What is in a repository has its place there, and the rest its own name.
func TestAMentionHasNoWholePath(t *testing.T) {
	t.Parallel()
	file := func(text, at string, line int) Mention {
		return Mention{Text: text, Ref: Ref{Kind: RefFile, Name: at, Line: line}}
	}
	lost := func(text, at string) Mention {
		return Mention{Text: text, Ref: Ref{Kind: RefFile, Name: text}, Lost: at}
	}
	for want, list := range map[string][]Mention{
		"shop.b":               {file("/shop.b", "/shop.b", 0)},
		"cart/one.go:7":        {file("/shop.b/cart/one.go:7", "/shop.b/cart/one.go", 7)},
		"plan.md":              {file("/x/y/plan.md", "/x/y/plan.md", 0)},
		"a.md":                 {file("~/x/a.md", "/h/x/a.md", 0)},
		"y/plan.md, z/plan.md": {file("/x/y/plan.md", "/x/y/plan.md", 0), file("/x/z/plan.md", "/x/z/plan.md", 0)},
		"cart/one.go":          {file("cart/one.go", "/shop.b/cart/one.go", 0), file("/shop.b/cart/one.go", "/shop.b/cart/one.go", 0)},

		// Two repositories have a file with one name.
		"shop src/main.go, docs src/main.go":     {file("/shop/src/main.go", "/shop/src/main.go", 0), file("/docs/src/main.go", "/docs/src/main.go", 0)},
		"shop src/main.go:7, docs src/main.go:7": {file("src/main.go:7", "/shop/src/main.go", 7), file("/docs/src/main.go:7", "/docs/src/main.go", 7)},
		"docs src/main.go, shop src/main.go":     {file("/docs/src/main.go", "/docs/src/main.go", 0), file("src/main.go", "/shop/src/main.go", 0)},
		"shop plan.md, x/plan.md":                {file("/shop/plan.md", "/shop/plan.md", 0), file("/x/plan.md", "/x/plan.md", 0)},

		// One file is one mention, from whatever worktree and however it was written.
		"src/a.go":       {file("/shop/src/a.go", "/shop/src/a.go", 0), file("src/a.go", "/shop.b/src/a.go", 0)},
		"src/b.go":       {file("src/b.go", "/shop.b/src/b.go", 0), file("/shop/src/b.go", "/shop/src/b.go", 0)},
		"src/c.go":       {file("/shop/src/c.go", "/shop/src/c.go", 0), file("/shop.b/src/c.go", "/shop.b/src/c.go", 0)},
		"both.go":        {file("/shop/both.go", "/shop/both.go", 0), file("/shop.b/both.go", "/shop.b/both.go", 0)},
		"d.go:1, d.go:2": {file("/shop/d.go:1", "/shop/d.go", 1), file("/shop.b/d.go:2", "/shop.b/d.go", 2)},

		// In one repository the place says which is which, and outside of all of them as many folders as it takes.
		"cart/one.go, new/one.go":  {file("one.go", "/shop.b/cart/one.go", 0), file("one.go", "/shop.b/new/one.go", 0)},
		"v/y/plan.md, w/y/plan.md": {file("/x/v/y/plan.md", "/x/v/y/plan.md", 0), file("/x/w/y/plan.md", "/x/w/y/plan.md", 0)},
		"y/shop.b, shop.b":         {file("/x/y/shop.b", "/x/y/shop.b", 0), file("/shop.b", "/shop.b", 0)},

		// What was deleted has its place too.
		"old/gone.go":                        {lost("/shop/old/gone.go", "/shop/old/gone.go"), file("old/gone.go", "/shop.b/old/gone.go", 0)},
		"shop old/gone.go, docs old/gone.go": {lost("/shop/old/gone.go", "/shop/old/gone.go"), file("/docs/old/gone.go", "/docs/old/gone.go", 0)},
		"old/gone.go, old/here.go":           {lost("/shop/old/gone.go", "/shop/old/gone.go"), lost("/shop/old/here.go", "/shop/old/here.go")},
	} {
		p := shops()
		p.Repos[0].Trees.Value[0].Files = append(p.Repos[0].Trees.Value[0].Files, Change{"old/gone.go", Deleted}, Change{"old/here.go", Deleted})
		p.Mentions.Value = list
		var got []string
		for _, n := range p.Named() {
			got = append(got, n.Text)
		}
		if got := strings.Join(got, ", "); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

// Two repositories can have one name too.
func TestTwoRepositoriesWithOneName(t *testing.T) {
	t.Parallel()
	var p Picture
	for _, in := range []string{"/a/shop", "/b/shop"} {
		r := Repo{Dir: in + "/.git", Name: "shop"}
		r.Trees.Value = []Tree{{Folder: in, Main: true}}
		p.Repos = append(p.Repos, r)
		p.Mentions.Value = append(p.Mentions.Value, Mention{Text: in + "/main.go", Ref: Ref{Kind: RefFile, Name: in + "/main.go"}})
	}
	if got := p.Named(); len(got) != 2 || got[0].Text != "a/shop main.go" || got[1].Text != "b/shop main.go" {
		t.Errorf("got %+v", got)
	}
}
