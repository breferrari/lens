package screen

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// Invariant 8: a project says what git said, and what it did not.
func TestInvariant8HomeSaysWhatGitDidNotSay(t *testing.T) {
	t.Parallel()
	odd := errors.New("odd")
	with := func(at time.Time, err error, list ...core.Tree) core.Repo {
		r := core.Repo{Dir: "/shop/.git", Name: "shop"}
		r.Trees = core.Source[[]core.Tree]{Value: list, At: at, Err: err}
		return r
	}
	for name, c := range map[string]struct {
		repo core.Repo
		want []string
	}{
		"one":           {with(now, nil, core.Tree{}), []string{"1 worktree · 0 with uncommitted changes\n"}},
		"several":       {with(now, nil, core.Tree{Changed: 3}, core.Tree{}, core.Tree{Gone: true}), []string{"3 worktrees · 1 with uncommitted changes\n"}},
		"one is odd":    {with(now, nil, core.Tree{Changed: 3}, core.Tree{Err: odd}), []string{"2 worktrees · 1 with uncommitted changes, 1 not read"}},
		"on its way":    {with(time.Time{}, nil), []string{"looking…"}},
		"never":         {with(time.Time{}, odd), []string{"its worktrees are not known", "not read: odd"}},
		"not this time": {with(now, odd, core.Tree{}), []string{"1 worktree · 0", "not read since 10:00: odd"}},
	} {
		p := picture()
		p.Repos = []core.Repo{c.repo}
		f := Draw(View{Picture: p}, 60, 60)
		has(t, f, append(c.want, "WORKTREES", "  shop\n")...)
		if !slices.ContainsFunc(f.Taps, func(a Tap) bool { return a.Do == openTrees(c.repo) }) {
			t.Errorf("%s: it cannot be opened", name)
		}
	}
	p := picture(asks, asks, asks)
	p.Repos = []core.Repo{with(now, nil, core.Tree{Changed: 1})}
	has(t, Draw(View{Picture: p}, 60, 12), "shop: 1 worktree · 1 with uncommitted changes")
}
