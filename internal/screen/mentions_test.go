package screen

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

func mentioning(texts ...string) core.Picture {
	p := picture(works)
	var list []core.Mention
	for _, x := range texts {
		list = append(list, core.Mention{Text: x, Ref: core.Ref{Kind: core.RefFile, Name: "/at/" + x}})
	}
	p.Mentions.Set(list, nil, now)
	return p
}

// At every size each name can be reached, by going down and with the button for the rest, and no button is over an edge.
func TestEverythingMentionedCanBeReached(t *testing.T) {
	t.Parallel()
	var names []string
	for i := range 23 {
		names = append(names, fmt.Sprintf("name%02d%s", i, strings.Repeat("x", i*i%60)))
	}
	names = append(names, "日本語のファイル.md")
	p := mentioning(names...)
	for w := 20; w <= 140; w += 7 {
		for h := 12; h <= 60; h += 6 {
			reached, all := map[string]bool{}, false
			for pass := range 2 {
				v := View{Picture: p, AllMentions: pass == 1}
				for {
					f := Draw(v, w, h)
					for _, b := range f.Taps {
						if b.X < 0 || b.X+b.W > w || b.W < 1 {
							t.Fatalf("%dx%d: a button from %d, %d wide", w, h, b.X, b.W)
						}
						if b.Do.Kind == OpenRef {
							reached[b.Do.Ref.Name] = true
						}
						all = all || b.Do.Kind == AllMentions
					}
					if !f.Down {
						break
					}
					v.Scroll = f.Scroll + 1
				}
				if pass == 0 && !all && len(reached) < len(names) {
					t.Errorf("%dx%d: %d of %d are there, and nothing says that there are more", w, h, len(reached), len(names))
				}
			}
			if len(reached) != len(names) {
				t.Errorf("%dx%d: %d of %d can be reached", w, h, len(reached), len(names))
			}
		}
	}
}

func TestTheRestIsCounted(t *testing.T) {
	t.Parallel()
	p := mentioning("aaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbb", "cccccccccccccccccc", "dddddddddddddddddd", "eeeeeeeeeeeeeeeeee")
	f := Draw(View{Picture: p}, 50, 60)
	has(t, f, "aaa", "bbb", "cccccccc", "2 more")
	if strings.Contains(f.String(), "ddd") {
		t.Errorf("it is counted and shown:\n%s", f)
	}
	has(t, Draw(View{Picture: p, AllMentions: true}, 50, 60), "ddd", "eee")
}

// Invariant 8: nothing mentioned, not read yet, and could not be read are three things.
func TestInvariant8NothingMentionedIsNotNotRead(t *testing.T) {
	t.Parallel()
	const nothing = "Nothing recognisable in the other panes yet."
	for name, c := range map[string]struct {
		m          core.Source[[]core.Mention]
		want, hide string
	}{
		"nothing":        {core.Source[[]core.Mention]{At: now}, nothing, "Not all"},
		"not yet":        {core.Source[[]core.Mention]{}, "Not looked yet.", nothing},
		"failed":         {core.Source[[]core.Mention]{Err: errors.New("made up")}, "Not all read: made up", nothing},
		"failed since":   {core.Source[[]core.Mention]{At: now.Add(-time.Hour), Err: errors.New("made up")}, "Not all read since 09:00: made up", nothing},
		"some are there": {core.Source[[]core.Mention]{At: now, Err: errors.New("made up"), Value: mentioning("a.md").Mentions.Value}, "a.md", nothing},
	} {
		p := picture(works)
		p.Mentions = c.m
		f := Draw(View{Picture: p}, 50, 60)
		if has(t, f, c.want); strings.Contains(f.String(), c.hide) {
			t.Errorf("%s: %q is on the screen:\n%s", name, c.hide, f)
		}
		if c.m.Err != nil {
			says := "Not all read" + since(c.m.At) + ": made up"
			has(t, f, says)
			for _, h := range []int{7, 12} { // also where there is little room
				all := ""
				for scroll := range 30 {
					all += Draw(View{Picture: p, Scroll: scroll}, 50, h).String()
				}
				if !strings.Contains(all, says) {
					t.Errorf("%s: %d rows do not say so", name, h)
				}
			}
		}
	}
}
