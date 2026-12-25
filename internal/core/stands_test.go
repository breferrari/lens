package core

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// The order: what does not merge, what shares a file, what nobody has, and then what was touched last.
func TestTheOrderOfTheWorktrees(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	r := Repo{Dir: "/shop/.git", Name: "shop"}
	stands := map[string]Standing{
		"/shop":        {Files: map[string]string{"x.go": ""}},
		"/shop.held":   {Touched: now},
		"/shop.held2":  {Touched: now.Add(time.Hour)},
		"/shop.alone":  {Touched: now.Add(-time.Hour)},
		"/shop.sent":   {Touched: now.Add(-time.Minute), Unpushed: 1},
		"/shop.shares": {Touched: now.Add(-2 * time.Hour), Files: map[string]string{"x.go": "1"}},
		"/shop.stuck":  {Touched: now.Add(-3 * time.Hour), Conflicts: []string{"a.go"}},
		"/shop.over":   {Left: Past{Number: 1}, Unpushed: 4, Conflicts: []string{"a.go"}, Files: map[string]string{"x.go": ""}},
		"/shop.reused": {Left: Past{Number: 1}},
		"/shop.behind": {Behind: 5},
	}
	r.Trees.Set([]Tree{
		{Folder: "/shop", Branch: "main", Main: true, Changed: 1}, {Folder: "/shop.held", Changed: 1}, {Folder: "/shop.held2", Changed: 1},
		{Folder: "/shop.odd", Err: errors.New("odd")}, {Folder: "/shop.alone", Changed: 1}, {Folder: "/shop.sent"}, {Folder: "/shop.shares", Changed: 1},
		{Folder: "/shop.stuck"}, {Folder: "/shop.over"}, {Folder: "/shop.reused", Changed: 1}, {Folder: "/shop.behind"},
	}, nil, now)
	Share(r.Trees.Value, stands)
	r.Stands.Set(Stands{Main: "main", Trees: stands}, nil, now)
	p := Picture{Repos: []Repo{r}}
	p.Sessions.Set([]Session{{Folder: "/shop.held", State: AtRest}, {Folder: "/shop.held2/src", State: Working}}, nil, now)
	w := p.Work(r)
	var names []string
	for _, x := range w.Rows {
		names = append(names, x.Folder[len("/shop."):])
	}
	if want := []string{"stuck", "shares", "sent", "alone", "reused", "held2", "held", "odd"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
	if w.Main == nil || w.Main.Folder != "/shop" || len(w.Left) != 1 || w.Left[0].Folder != "/shop.over" || w.Quiet != 1 {
		t.Errorf("got %+v", w)
	}
	if got := r.Standing(*w.Main).Shared; len(got) != 1 || len(got[0].With) != 1 || got[0].With[0].Folder != "/shop.shares" {
		t.Errorf("the main checkout shares %+v", got)
	}
}

func TestWhatAWorktreeIsCalled(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		tree        Tree
		label, also string
	}{
		{Tree{Folder: "/dev/shop", Branch: "main", Main: true}, "main", ""},
		{Tree{Folder: "/dev/shop.cart", Branch: "cart"}, "shop.cart", ""},
		{Tree{Folder: "/dev/shop.fix-cart", Branch: "fix/cart"}, "shop.fix-cart", ""},
		{Tree{Folder: "/dev/shop.cart", Branch: "web-5-cart"}, "shop.cart", "web-5-cart"},
		{Tree{Folder: "/dev/shop.cart", Branch: "at 12345678"}, "shop.cart", "at 12345678"},
	} {
		if a, b := c.tree.Label(), c.tree.Also(); a != c.label || b != c.also {
			t.Errorf("%+v is %q, %q", c.tree, a, b)
		}
	}
}
