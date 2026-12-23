package app_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/tty"
	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

// part is some rows of a screen, from the one that has a text. Pull requests and the rest are not there yet,
// so what is below them sits higher than on the saved screen.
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
		asked := reference.Area{Row: 3, Col: 1, Rows: 1, Cols: w}                       // what is asked: LENS-17
		name := piece{"LENS", 2, []reference.Area{{Row: 1, Col: 24, Rows: 1, Cols: w}}} // how many are ready to merge: LENS-23
		waiting := piece{"WAITING ON YOU", 9, []reference.Area{asked, {Row: 7, Col: 1, Rows: 1, Cols: w}}}
		sessions := piece{"SESSIONS", 5, nil}
		large, low := name, []piece{name, waiting} // the sessions are out of sight there, below the pull requests
		if w == reference.Widths[1] {
			waiting = piece{"WAITING ON YOU", 5, []reference.Area{asked}}
			low = []piece{name, waiting, sessions}
			large = piece{"Now", 3, []reference.Area{{Row: 2, Col: 39, Rows: 1, Cols: w}}}
		}
		for screenName, pieces := range map[string][]piece{
			"home":          {large, waiting, sessions},
			"home-scrolled": {large, sessions}, // everything Lens has so far fits, so it cannot scroll here
			"home-low":      low,
			"home-short":    {name, waiting},
			"home-nobody":   {{"WAITING ON YOU", 3, nil}},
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
			term := able{rex.Terminal{Command: filepath.Join(wd.Bin, rextest.Name), Env: wd.Env()}}
			p := picture(t, term, claude.Agent{Dir: filepath.Join(wd.Home, ".claude")})
			out := reference.NewTerminal(w, h)
			if err := tty.Print(out, screen.Draw(screen.View{Picture: p}, w, h)); err != nil {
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
