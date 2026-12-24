package rex_test

import (
	"flag"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/claude"
	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/rex"
	"github.com/breferrari/lens/internal/rex/rextest"
	"github.com/breferrari/lens/internal/world"
)

var raceFor = flag.Duration("racefor", 0, "how long the tests that count wrong answers go on")

// TestRaceInTheStandIn counts how many keys land on another question than the one that was seen, when it changes about
// every 80 ms: a new question with a record of its own, or another page of one dialog. Its calls take longer than those of
// the real Rex, so only the two numbers can be compared. It measures and has no limit to pass, so it runs only when asked:
//
//	go test -run TestRaceInTheStandIn -v ./internal/rex -racefor 60s
func TestRaceInTheStandIn(t *testing.T) {
	if *raceFor == 0 {
		t.Skip("give -racefor")
	}
	for _, turned := range []bool{false, true} {
		w, err := world.New(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.Close)
		store, pane := rextest.Store(filepath.Join(filepath.Dir(w.Bin), "rex.json")), w.Block("storefront")
		again := func() {
			if err := w.Show("storefront", world.RealSeveral); err != nil {
				t.Error(err)
			}
			if err := store.Press(pane, "\x1b[C"); err != nil { // the page in the middle can be turned both ways
				t.Error(err)
			}
		}
		again()
		term := rex.Terminal{Command: filepath.Join(w.Bin, "rex"), Env: w.Env()}
		panes, err := term.Panes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		sessions, err := claude.Agent{Dir: filepath.Join(w.Home, ".claude")}.Sessions(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		session := sessions[slices.IndexFunc(sessions, func(s core.Session) bool { return s.Name == "storefront" })]
		var id core.PaneID
		for _, p := range panes {
			if strings.HasSuffix(string(p.ID), pane) {
				id = p.ID
			}
		}

		stop, stopped := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(stopped)
			for {
				select {
				case <-stop:
					return
				case <-time.After(time.Duration(rand.IntN(160)) * time.Millisecond):
				}
				if turned {
					_ = store.Press(pane, []string{"\x1b[D", "\x1b[C"}[rand.IntN(2)]) // no dialog: a key on the last page has ended it
				} else {
					again()
				}
			}
		}()

		var meant []string
		count := map[core.Outcome]int{}
		for end := time.Now().Add(*raceFor); time.Now().Before(end); {
			if turned {
				again()
			}
			seen, err := term.Look(t.Context(), id, 0)
			if err != nil {
				t.Fatal(err)
			}
			p := claude.Agent{}.Prompt(session, seen)
			if p.Refusal != "" || p.Last() {
				continue // it changed while looking, or there is nothing to choose
			}
			in := core.Input{Text: "1"}
			if turned { // the other one stands for a single question
				in.At = p.At
			}
			o, err := term.SendIf(t.Context(), id, p.Seen, p.Part, in)
			if err != nil {
				t.Fatal(err)
			}
			if count[o]++; o == core.Sent {
				meant = append(meant, p.Page())
			}
		}
		close(stop)
		<-stopped
		landed, err := store.Landed()
		if err != nil {
			t.Fatal(err)
		}
		if len(landed) != len(meant) {
			t.Fatalf("%d were sent and %d arrived", len(meant), len(landed))
		}
		wrong := 0
		for i := range meant {
			if meant[i] != landed[i] {
				wrong++
			}
		}
		t.Logf("another page of one dialog: %v. sent %d, on the wrong question %d, refused %d", turned, len(meant), wrong, count[core.Changed])
	}
}
