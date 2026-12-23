package core

import (
	"strings"
	"testing"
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
