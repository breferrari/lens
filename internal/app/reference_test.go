package app_test

import (
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/world/reference"
)

// part is some rows of a screen, from the one that has a text. What the other panes mention and the worktrees are not
// there yet, so what is below them sits higher than on the saved screen.
func part(t *testing.T, s reference.Screen, from string, rows int) reference.Screen {
	t.Helper()
	for y, r := range s.Cells {
		var b strings.Builder
		for _, c := range r {
			b.WriteString(c.Text)
		}
		if strings.Contains(strings.ReplaceAll(b.String(), " ", ""), strings.ReplaceAll(from, " ", "")) {
			if y+rows > len(s.Cells) {
				t.Fatalf("there are no %d rows from %q", rows, from)
			}
			return reference.Screen{Cells: s.Cells[y : y+rows]}
		}
	}
	t.Fatalf("no row has %q", from)
	return reference.Screen{}
}

// able is Rex as it will be once Lens can answer, so that no tile gives a reason why not.
type able struct{ rex.Terminal }

func (able) Abilities() core.Abilities {
	return core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
}
