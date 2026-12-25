package screen

import (
	"errors"
	"fmt"
	"slices"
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

// mixed is Home with something of every kind that can be mentioned.
func mixed() View {
	p := picture(
		core.Session{ID: "a", Name: "shop-api", State: core.Working, Last: "Half the time.", Pane: "1", Since: now.Add(-9 * time.Minute)},
		core.Session{ID: "b", Name: "storefront", State: core.AtRest, Last: "Done.", Pane: "2", Since: now.Add(-20 * time.Minute)},
	)
	pull := func(n int, title string, stage core.Stage) core.Pull {
		return core.Pull{Ref: core.Ref{Kind: core.RefIssue, Name: fmt.Sprintf("acme/shop-api#%d", n), In: "acme/shop-api"}, Number: n, Title: title, Stage: stage, State: "made up", Checks: 3, Done: 2, Failing: 1}
	}
	api := core.Repo{Dir: "/api/.git", Name: "shop-api", Folders: []string{"/api"}}
	api.Pulls.Set([]core.Pull{pull(76, "feat: test the decoders", core.Failing), pull(68, "test: repair the scales", core.Running)}, nil, now)
	api.Trees.Set([]core.Tree{{Folder: "/api", Branch: "main", Main: true}, {Folder: "/shop-api.cart", Branch: "cart", Changed: 1, Files: []core.Change{{Path: "decode/frame.rs", How: core.Edited}}}}, nil, now)
	front := core.Repo{Dir: "/front/.git", Name: "storefront", Folders: []string{"/front"}}
	front.Trees.Set([]core.Tree{
		{Folder: "/front", Branch: "main", Main: true, Changed: 1, Files: []core.Change{{Path: "release/keys.txt", How: core.Edited}}},
		{Folder: "/storefront.button", Branch: "button", Changed: 3, Files: []core.Change{{Path: "release/keys.txt", How: core.Edited}, {Path: "src/old.ts", How: core.Deleted}, {Path: "src/large/", How: core.Added}}},
	}, nil, now)
	p.Repos = []core.Repo{api, front}
	at := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	in := func(m core.Mention, pane core.PaneID, seen time.Time) core.Mention {
		m.Pane, m.Seen, m.Folder = pane, seen, map[core.PaneID]string{"1": "/api", "2": "/front"}[pane]
		if m.Ref.Kind == core.RefIssue {
			m.Ref.In = m.Folder
		}
		return m
	}
	say := func(kind core.RefKind, text, name string) core.Mention {
		return core.Mention{Text: text, Ref: core.Ref{Kind: kind, Name: name}}
	}
	commit := say(core.RefCommit, "1dc71e63", "1dc71e63")
	commit.Commit = core.Commit{In: []string{"/front"}, Subject: "Cut a card of tasks between two tasks", On: "main"}
	p.Mentions.Set([]core.Mention{
		in(say(core.RefIssue, "#76", "#76"), "1", at(0)), in(say(core.RefFile, "release/keys.txt", "/front/release/keys.txt"), "2", at(2)),
		in(say(core.RefFile, "AGENTS.md", "/front/AGENTS.md"), "2", at(6)), in(commit, "2", at(9)), in(say(core.RefIssue, "#68", "#68"), "1", at(31)),
		in(say(core.RefFile, "decode/frame.rs", "/api/decode/frame.rs"), "1", at(40)), in(say(core.RefFile, "storefront.button", "/storefront.button"), "3", at(64)),
		in(say(core.RefFile, "src/old.ts", "/front/src/old.ts"), "2", time.Time{}), in(say(core.RefIssue, "#93", "#93"), "2", time.Time{}),
		in(say(core.RefNote, "Guest carts", "Guest carts"), "1", time.Time{}), in(say(core.RefFile, "src/gone.ts", "src/gone.ts"), "1", time.Time{}),
	}, nil, now)
	p.Pictures.Set(9, nil, now)
	return View{Picture: p}
}

func TestMentionsAreLinesAndChips(t *testing.T) {
	t.Parallel()
	wide := []string{ // columns are compared without the spaces between them
		"± release/keys.txt changed in two worktrees changed storefront 2 min ago ›",
		"· 1dc71e63 Cut a card of tasks between two tasks on main storefront 9 min ago ›",
		"± decode/frame.rs changed in shop-api.cart changed shop-api 40 min ago ›",
		"± src/old.ts deleted in storefront.button deleted storefront ›",
		"has a card ✗ #76 ◐ #68 ± storefront.button", "earlier AGENTS.md #93 Guest carts src/gone.ts", "· 9 pictures in the folder of pictures ›",
	}
	for w, want := range map[int][]string{
		46: {
			"± release/keys.txt 2 min ago › changed in two worktrees storefront",
			"· 1dc71e63 9 min ago › Cut a card of task… on main storefront",
			"± decode/frame.rs 40 min ago › changed in shop-api.cart shop-api",
			"± src/old.ts › deleted in storefront.but… storefront",
			"has a card ✗ #76 ◐ #68 ± storefront.button", "earlier AGENTS.md #93 Guest carts src/gone.ts", "· 9 pictures › in the folder of pictures",
		},
		137: wide, 288: wide,
	} {
		f := Draw(mixed(), w, 90)
		said := strings.Join(strings.Fields(f.String()), " ")
		for _, l := range want {
			if !strings.Contains(said, l) {
				t.Errorf("%d columns: %q is not there:\n%s", w, l, f)
			}
		}
		for y, l := range strings.Split(f.String(), "\n") {
			if Width(l) > w-1 {
				t.Errorf("%d columns: row %d touches the edge: %q", w, y, l)
			}
		}
		rows := 0
		for _, b := range f.Taps {
			if b.Do.Kind == OpenRef && b.Do.Ref == (core.Ref{Kind: core.RefChanges, Name: "/storefront.button"}) {
				rows = b.H
			}
		}
		if rows != map[int]int{46: 2, 137: 1, 288: 1}[w] {
			t.Errorf("%d columns: the line of the deleted file takes a tap on %d rows", w, rows)
		}
	}
}

// A pull request whose card is behind "more" has a line, or nothing on the page would say how it stands.
func TestAPullRequestWithoutACardHasALine(t *testing.T) {
	t.Parallel()
	v := mixed()
	r := &v.Picture.Repos[0]
	for n := range firstPulls {
		q := r.Pulls.Value[0]
		q.Number, q.Ref.Name = 100+n, fmt.Sprintf("acme/shop-api#%d", 100+n)
		r.Pulls.Value = append(r.Pulls.Value, q)
	}
	f := Draw(v, 137, 120)
	has(t, f, "◐ #68  ", "test: repair the scales", "1 running")
	if strings.Contains(f.String(), "✗ #76   ◐ #68") {
		t.Errorf("it is a chip, as if it had a card:\n%s", f)
	}
	v.AllPulls = true
	has(t, Draw(v, 137, 120), "✗ #76   ◐ #68")
}

// withNumbers is Home with every answer that GitHub can give about a number.
func withNumbers() View {
	v := mixed()
	p := &v.Picture
	say := func(n int, title, state string) core.Number {
		name := fmt.Sprintf("acme/storefront#%d", n)
		return core.Number{Ref: core.Ref{Kind: core.RefIssue, Name: name, In: "acme/storefront"}, Number: n, Title: title, State: state, Missing: state == ""}
	}
	p.Repos[1].Numbers.Set([]core.Number{
		say(93, "feat: show the delivery date where the parcel is", "merged"), say(94, "The parcel is counted twice", "closed"),
		say(95, "Say when a parcel comes", "open"), say(96, "", ""),
	}, nil, now)
	p.Mentions.Value = nil
	for i, n := range []string{"#93", "#94", "#95", "#96", "#97"} {
		p.Mentions.Value = append(p.Mentions.Value, core.Mention{Text: n, Ref: core.Ref{Kind: core.RefIssue, Name: n, In: "/front"}, Folder: "/front", Pane: "2", Seen: now.Add(-time.Duration(i+1) * time.Minute)})
	}
	return v
}

func TestANumberSaysHowItStands(t *testing.T) {
	t.Parallel()
	wide := []string{
		"✓ #93 feat: show the delivery date where the parcel is merged storefront 1 min ago ›",
		"· #94 The parcel is counted twice closed storefront 2 min ago ›",
		"○ #95 Say when a parcel comes open storefront 3 min ago ›", "earlier #97",
	}
	for w, want := range map[int][]string{
		46:  {"✓ #93 1 min ago › feat: show the deli… merged storefront", "· #94 2 min ago › The parcel is count… closed storefront", "○ #95 3 min ago › Say when a parcel com… open storefront", "earlier #97"},
		137: wide, 288: wide,
	} {
		f := Draw(withNumbers(), w, 90)
		said := strings.Join(strings.Fields(f.String()), " ")
		for _, l := range want {
			if !strings.Contains(said, l) {
				t.Errorf("%d columns: %q is not there:\n%s", w, l, f)
			}
		}
		if strings.Contains(said, "#96") {
			t.Errorf("%d columns: a number that does not exist is there:\n%s", w, f)
		}
		opens := core.Ref{Kind: core.RefIssue, Name: "acme/storefront#94", In: "acme/storefront"}
		if !slices.ContainsFunc(f.Taps, func(b Tap) bool { return b.Do.Kind == OpenRef && b.Do.Ref == opens }) {
			t.Errorf("%d columns: the line does not open what it is about", w)
		}
	}
}

// Invariant 8: numbers that GitHub was not able to answer for are not only chips. What it said before stays.
func TestInvariant8NumbersThatWereNotAnswered(t *testing.T) {
	t.Parallel()
	failed := errors.New("GitHub did not answer: no network")
	v := withNumbers()
	r := &v.Picture.Repos[1]
	r.Numbers.Err, r.Numbers.At = failed, now.Add(-time.Hour)
	const says = "GitHub did not answer about storefront since 09:00: no network"
	for _, w := range []int{46, 137, 288} {
		f := Draw(v, w, 90)
		if said := strings.Join(strings.Fields(f.String()), " "); !strings.Contains(said, says) || !strings.Contains(said, "merged") {
			t.Errorf("%d columns: it does not say so, or lost what was known:\n%s", w, f)
		}
	}
	r.Pulls.Err, r.Pulls.At = failed, now.Add(-time.Hour)
	if f := Draw(v, 137, 90); strings.Contains(f.String(), "about storefront") || !strings.Contains(f.String(), "no network") {
		t.Errorf("one reason is said twice, or not at all:\n%s", f)
	}
}

func TestMoreThanSixLinesAreCounted(t *testing.T) {
	t.Parallel()
	v := mixed()
	tree := &v.Picture.Repos[1].Trees.Value[0]
	for i := range 9 {
		name := fmt.Sprintf("src/%d.ts", i)
		tree.Files = append(tree.Files, core.Change{Path: name, How: core.Edited})
		v.Picture.Mentions.Value = append(v.Picture.Mentions.Value, core.Mention{Text: name, Ref: core.Ref{Kind: core.RefFile, Name: "/front/" + name}})
	}
	f := Draw(v, 137, 120)
	if has(t, f, "7 more", "src/0.ts", "src/1.ts"); strings.Contains(f.String(), "src/2.ts") {
		t.Errorf("more than six:\n%s", f)
	}
	v.AllMentions = true
	has(t, Draw(v, 137, 120), "src/2.ts", "src/8.ts")
}

func TestALongPathKeepsItsEnd(t *testing.T) {
	t.Parallel()
	r := row{name: bit{"internal/release/日本/keys.txt", strong}, path: true}
	for w, want := range map[int]string{40: "internal/release/日本/keys.txt", 15: "…/日本/keys.txt", 13: "…本/keys.txt", 1: "…"} {
		if got := r.short(w); got != want || Width(got) > w {
			t.Errorf("%d columns: got %q, want %q", w, got, want)
		}
	}
}

// What has its place further up is not said twice, whatever it was called by. Then little is left of the section.
func TestWhatHasACardIsOnlyAChip(t *testing.T) {
	t.Parallel()
	v := mixed()
	r := &v.Picture.Repos[0]
	const head = "77dc71e63aa000000000000000000000000beef0"
	in := core.Ref{Kind: core.RefIssue, Name: "acme/shop-api#76", In: "acme/shop-api"}
	r.Of = map[string]core.Number{head: {Ref: in, Number: 76, Title: "feat: test the decoders", State: "open", Pull: true}}
	commit := func(long int) core.Mention {
		return core.Mention{Text: head[:long], Ref: core.Ref{Kind: core.RefCommit, Name: head[:long], In: "/api"}, Folder: "/api", Commit: core.Commit{Hash: head, Subject: "Test it"}}
	}
	tree := core.Mention{Text: "/storefront.button", Ref: core.Ref{Kind: core.RefFile, Name: "/storefront.button"}}
	quiet := core.Mention{Text: "/front.quiet", Ref: core.Ref{Kind: core.RefFile, Name: "/front.quiet"}}
	v.Picture.Repos[1].Trees.Value = append(v.Picture.Repos[1].Trees.Value, core.Tree{Folder: "/front.quiet", Branch: "quiet"})
	v.Picture.Pictures = core.Source[int]{}
	v.Picture.Mentions.Set([]core.Mention{commit(7), commit(9), v.Picture.Mentions.Value[0], tree}, nil, now)
	section := func(w int) string {
		_, rest, _ := strings.Cut(Draw(v, w, 90).String(), "MENTIONED IN YOUR OTHER PANES")
		return strings.Join(strings.Fields(rest), " ")
	}
	for _, w := range []int{46, 137, 288} {
		got := section(w)
		if !strings.Contains(got, "has a card ✗ #76 ± storefront.button") || strings.Contains(got, "›") || strings.Contains(got, "77dc") || strings.Contains(got, "/storefront") {
			t.Errorf("%d columns: %s", w, got)
		}
	}
	v.Picture.Mentions.Value = []core.Mention{quiet} // it is only counted under Worktrees
	if got := section(137); !strings.Contains(got, "front.quiet a worktree, quiet") || strings.Contains(got, "/front.quiet") {
		t.Errorf("one without a place: %s", got)
	}
}

// A pane so low that each thing has one row shows no worktrees, only how many there are. So one that is mentioned has no
// place there, and is said.
func TestAWorktreeHasNoPlaceInALowPane(t *testing.T) {
	t.Parallel()
	v := mixed()
	tree := v.Picture.Mentions.Value[6]
	v.Picture.Mentions.Set([]core.Mention{tree}, nil, now)
	if got := smallMentions(v); len(got) != 1 || !strings.Contains(got[0].text, "a worktree, button") {
		t.Errorf("in a low pane: %+v", got)
	}
	if lines, cards, _ := mentioned(v, true); len(lines) != 0 || len(cards) != 1 {
		t.Errorf("in a high one: %+v, %+v", lines, cards)
	}
}
