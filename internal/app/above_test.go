package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/breferrari/lens/internal/app"
	"github.com/breferrari/lens/internal/core"
)

// tall has a question that begins 7 lines above the visible one.
type tall struct {
	*asking
	fits   bool
	failed error
	looks  []int
}

func (a *tall) Look(ctx context.Context, id core.PaneID, above int) (core.Seen, error) {
	a.looks = append(a.looks, above)
	s, err := a.asking.Look(ctx, id, above)
	if above > 0 {
		s.Above, err = above, a.failed
	}
	return s, err
}

type knows struct {
	*colours
	t *tall
}

func (r knows) Prompt(s core.Session, seen core.Seen) core.Prompt {
	switch {
	case seen.Above == 0:
		return core.Prompt{Seen: seen, Refusal: "hidden", Above: 7}
	case !r.t.fits:
		return core.Prompt{Seen: seen, Refusal: "it does not fit"}
	}
	return r.colours.Prompt(s, seen)
}

func TestTheLinesAboveAreReadWhenAQuestionBeginsThere(t *testing.T) {
	t.Parallel()
	for want, x := range map[string]tall{
		"":                {fits: true},
		"it does not fit": {},
		"what is above in its pane could not be read: gone": {failed: errors.New("gone")},
	} {
		x.asking = &asking{id: "1", state: core.Asking}
		agent := knows{&colours{}, &x}
		agent.list = []core.Session{{ID: "a", PID: 1, State: core.Asking}}
		p := app.Look(t.Context(), &x, agent, app.Found{}, true).Prompts["a"]
		if p.Refusal != want || !slices.Equal(x.looks, []int{0, 7}) || (len(p.Answers) > 0) != x.fits {
			t.Errorf("got %q with %d answers after looks with %v lines above, want %q", p.Refusal, len(p.Answers), x.looks, want)
		}
		if !x.fits && p.Seen.Above != 0 {
			t.Error("it shows lines that do not fit")
		}
	}
}
