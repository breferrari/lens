package app_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty/ttytest"
	"github.com/breferrari/lens/internal/world"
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

func TestHomeLooksLikeThePrototype(t *testing.T) {
	t.Parallel()
	type piece struct {
		from string
		rows int
		out  []reference.Area
	}
	for _, w := range reference.Widths {
		asked := reference.Area{Row: 3, Col: 1, Rows: 1, Cols: w} // what is asked: LENS-17
		name := piece{"LENS", 2, nil}
		waiting := piece{"WAITING ON YOU", 9, []reference.Area{asked, {Row: 7, Col: 1, Rows: 1, Cols: w}}}
		sessions, pulls := piece{"SESSIONS", 5, nil}, piece{"PULL REQUESTS", 13, nil}
		trees := piece{"WORKTREES", 10, nil}
		large, low := name, []piece{name, waiting}
		late := []piece{{"PULL REQUESTS", 1, []reference.Area{{Row: 1, Col: 39, Rows: 1, Cols: w}}}, {"#42", 4, nil}} // the time has no room
		if w == reference.Widths[1] {
			waiting = piece{"WAITING ON YOU", 5, []reference.Area{asked}}
			pulls.rows, trees.rows = 9, 6
			low = []piece{name, waiting, pulls, sessions}
			large, late[0].out = piece{"Now", 3, nil}, nil
		}
		for screenName, pieces := range map[string][]piece{
			"home":          {large, waiting, pulls, sessions},
			"home-scrolled": {large, sessions, trees},
			"home-low":      low,
			"home-short":    {name, waiting},
			"home-nobody":   {large, {"WAITING ON YOU", 3, nil}, pulls},

			"home-github-failed": append(late, large, waiting, sessions),
		} {
			i := slices.IndexFunc(reference.Screens, func(l reference.Listed) bool { return l.Name == screenName })
			h := reference.Screens[i].Rows(w)
			wd, err := world.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(wd.Close)
			if screenName == "home-nobody" {
				for _, s := range []string{"shop-api", "storefront"} {
					if err := wd.Show(s, world.Finished); err != nil {
						t.Fatal(err)
					}
				}
			}
			gh := filepath.Join(wd.Bin, "gh")
			if screenName == "home-github-failed" {
				gh = filepath.Join(wd.Home, "gh")
				if err := os.WriteFile(gh, []byte("#!/bin/sh\ncase $PWD in */storefront) exit 1; esac; exec '"+filepath.Join(wd.Bin, "gh")+"' \"$@\"\n"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			p := invented(t, wd, gh)
			out := reference.NewTerminal(w, h)
			f := screen.Draw(screen.View{Picture: p}, w, h)
			if screenName == "home-scrolled" {
				f = screen.Draw(screen.View{Picture: p, Scroll: f.Page}, w, h)
			}
			if err := ttytest.Print(out, f); err != nil {
				t.Fatal(err)
			}
			want, err := reference.Load(screenName, w)
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range pieces {
				if d := reference.Diff(part(t, out.Screen(), x.from, x.rows), part(t, want, x.from, x.rows), x.out...); d != "" {
					t.Errorf("%s at %d columns, from %q: %s", screenName, w, x.from, d)
				}
			}
		}
	}
}

// able is Rex as it will be once Lens can answer, so that no tile gives a reason why not.
type able struct{ rex.Terminal }

func (able) Abilities() core.Abilities {
	return core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
}
