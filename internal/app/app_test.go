package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/screen"
	"github.com/breferrari/lens/internal/terminaltest"
	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	os.Exit(m.Run())
}

func picture(t *testing.T, term core.Terminal, agent core.Agent) (p core.Picture) {
	t.Helper()
	app.Update(&p, app.Look(t.Context(), term, agent, app.Found{}, true), term.Abilities(), 0, world.Now)
	return p
}

// One real slice: files and commands of the invented world in, a screen out.
func TestHomeOfTheInventedWorld(t *testing.T) {
	t.Parallel()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	term := rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}
	agent := claude.Agent{Dir: filepath.Join(w.Home, ".claude")}

	p := picture(t, term, agent)
	if p.Panes != nil || p.Sessions.Err != nil {
		t.Fatalf("it could not look: %v, %v", p.Panes, p.Sessions.Err)
	}
	for _, s := range p.Sessions.Value {
		if want := w.Block(s.Name); !strings.HasSuffix(string(s.Pane), want) {
			t.Errorf("%s is in %q, want %q", s.Name, s.Pane, want)
		}
	}
	for _, size := range [][2]int{{50, 40}, {104, 44}} {
		text := screen.Draw(screen.View{Picture: p}, size[0], size[1]).String()
		for _, want := range []string{map[int]string{50: "LENS  ● 2  ", 104: "● 2 waiting on you  "}[size[0]], "● shop-api  wants permission", "● storefront  has a question", "waits 2 min", "context 78%", "◐ docs-site  working 4 min", "context 41%", "Checking the search page · 1 agent", "The search page now loads"} {
			if !strings.Contains(text, want) {
				t.Errorf("at %d columns, %q is not there:\n%s", size[0], want, text)
			}
		}
	}

	// Rex can tell which question is open, and can send. Nothing on Home says otherwise any more.
	if text := screen.Draw(screen.View{Picture: p}, 50, 44).String(); strings.Contains(text, "No answers") {
		t.Errorf("a reason not to answer, and there is none:\n%s", text)
	}

	// The same sessions on a terminal that can do less: still shown as waiting, with the reason.
	plain := terminaltest.Plain{}
	for _, s := range p.Sessions.Value {
		plain.List = append(plain.List, core.Pane{ID: core.PaneID(s.Name), PIDs: []int{s.PID}})
	}
	text := screen.Draw(screen.View{Picture: picture(t, plain, agent)}, 50, 44).String()
	if n := strings.Count(text, "No answers: "); n != 2 || !strings.Contains(text, "LENS  ● 2") {
		t.Errorf("without Status, %d sessions give the reason, want 2:\n%s", n, text)
	}
}

// The command invent starts Lens as a process of its own, which then has to know its pane, or it reads no mentions.
func TestLensKnowsItsPaneInTheInventedWorld(t *testing.T) {
	t.Parallel()
	w, err := world.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.LensIs(4242); err != nil {
		t.Fatal(err)
	}
	panes, err := rex.Terminal{Command: filepath.Join(w.Bin, rextest.Name), Env: w.Env()}.Panes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if own := core.PaneOf(4242, panes); own == "" {
		t.Errorf("no pane has it: %+v", panes)
	}
}
