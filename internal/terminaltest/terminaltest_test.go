package terminaltest

import (
	"errors"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func TestPlainTerminalPasses(t *testing.T) {
	t.Parallel()
	Run(t, Case{Terminal: Plain{List: []core.Pane{{ID: "p", PIDs: []int{7}}}, Screen: []string{"a question"}}, PID: 7, Broken: Plain{Err: errors.New("gone")}, Hangs: Plain{Hang: true}})
}

func TestPlainTerminalTellsNothing(t *testing.T) {
	t.Parallel()
	Events(t, Told{Terminal: Plain{}})
}

func TestAWaitingSessionIsShownWithoutStatus(t *testing.T) {
	t.Parallel()
	p := Plain{List: []core.Pane{{ID: "p", PIDs: []int{7}}}}
	s := core.Place([]core.Session{{PID: 7, State: core.Asking}}, p.List, p.Abilities())[0]
	if !s.Waiting() || s.MayType() || s.NoTyping != NoStatus {
		t.Errorf("waiting %v, may type %v, because %q", s.Waiting(), s.MayType(), s.NoTyping)
	}
}
