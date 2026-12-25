package screen

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
)

var of87 = core.Ref{Kind: core.RefIssue, Name: "acme/shop#87", In: "acme/shop"}

// checked is a list of checks from letters: p passed, f failed, c cancelled, s skipped, r runs, and w waits.
func checked(letters string) (out []core.Run) {
	how := map[rune]core.Going{'p': core.Passed, 'f': core.Broken, 'c': core.GivenUp, 's': core.Skipped, 'r': core.Runs, 'w': core.Waits}
	for i, l := range letters {
		out = append(out, core.Run{Name: fmt.Sprintf("check %d", i+1), How: how[l], Began: now.Add(-4*time.Minute - time.Second)})
	}
	return out
}

// checks is a pull request with those checks, as GitHub's answer makes it.
func checks(letters string) core.Pull {
	q := core.Pull{Ref: of87, Number: 87, Title: "Show delivery dates", Stage: core.Ready, Checks: len(letters), Runs: checked(letters)}
	for _, c := range q.Runs {
		if !c.How.Open() {
			q.Done++
		} else {
			q.Stage, q.Since = core.Running, c.Began
		}
		if c.How == core.GivenUp {
			q.Cancelled, q.Failed = q.Cancelled+1, c.Name
		}
	}
	for _, c := range q.Runs {
		if c.How == core.Broken {
			q.Stage, q.Failing, q.Failed = core.Failing, q.Failing+1, c.Name
		}
	}
	return q
}

// turned is the change from one of these lists to another, seen in one frame.
func turned(from, to string, at int) map[string]Turn {
	out, list := map[string]Turn{}, checked(from)
	for i, k := range Keys(checked(to)) {
		if from[i] != to[i] {
			out[k] = Turn{list[i].How, at}
		}
	}
	return out
}

func onCard(q core.Pull) View {
	p := picture()
	p.Repos = []core.Repo{repo("shop", q)}
	return View{Picture: p, Moves: true}
}

// barIn gives the row of a frame that has a bar, without what stands beside it.
func barIn(t *testing.T, f *Frame) (out []Cell) {
	t.Helper()
	for _, r := range f.Rows[4:max(4, f.floor())] { // below the header
		from, to := -1, 0
		for x, c := range r {
			if c.Text != "" && strings.Contains("▄▖▗", c.Text) {
				if from < 0 {
					from = x
				}
				to = x + 1
			}
		}
		if from >= 0 {
			return r[from:to]
		}
	}
	t.Fatalf("there is no bar:\n%s", f)
	return nil
}

func textOf(row []Cell) (s string) {
	for _, c := range row {
		s += c.Text
	}
	return s
}

func looksOf(row []Cell) (out []Color) {
	for _, c := range row {
		out = append(out, c.FG)
	}
	return out
}

func far(a, b Color) int {
	d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
	return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
}

// The bar has a piece for each check in GitHub's order, with the count and the minutes beside it. The button is alone in
// the last row.
func TestTheChecksOnTheCardOfAPullRequest(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 47, 137, 288} {
		v := onCard(checks("pfrpcswwp"))
		v.Moves = false
		f := Draw(v, w, 60)
		has(t, f, "  6 of 9 · 4 min", " 1 failing ", "check 2 · 3 running")
		var got []Color
		row := barIn(t, f)
		for i, c := range row {
			if c.Text != " " && (i == 0 || row[i-1].Text == " ") {
				got = append(got, c.FG)
			}
		}
		if len(got) != 9 || got[1] != bad || got[2] != idle || got[4] != gone || got[5] != gone || got[6] != track || got[7] != track {
			t.Errorf("at %d the pieces are %+v", w, got)
		}
		lines := strings.Split(f.String(), "\n")
		y := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "open ›") })
		if got := strings.Fields(lines[y]); len(got) != 4 { // the edges, and the two words
			t.Errorf("at %d the button is not alone: %q", w, lines[y])
		}
	}
}

// A skipped check has the shape of the others in every width, and is the faintest.
func TestASkippedCheckIsAFaintPiece(t *testing.T) {
	t.Parallel()
	for w := 9; w < 40; w++ {
		textAndFaint := func(how string) (text string, faint int) {
			for _, b := range (View{}).gauge(Bar{}, checked(how), true).bar(w) {
				text += b.text
				faint += btoi(b.FG == gone && b.text != " ")
			}
			return text, faint
		}
		got, faint := textAndFaint("ppspppspr")
		want, none := textAndFaint("ppppppppr")
		if got != want || faint < 2 || none != 0 {
			t.Errorf("at %d: %q with %d faint columns, and without skipped ones %q with %d", w, got, faint, want, none)
		}
	}
}

// Each number of checks has its own way: pieces with gaps, pieces of half columns, and from more checks than columns on
// one smooth bar. The bar always has the same length, also at its end.
func TestManyChecks(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2, 9, 10, 15, 19, 20, 70, 400} {
		q := checks(strings.Repeat("p", n/2) + strings.Repeat("w", n-n/2))
		v := onCard(q)
		row := barIn(t, Draw(v, 46, 60))
		pieces := len(strings.Fields(textOf(row))) + strings.Count(textOf(row), "▖▗") // these two have a gap between them
		if smooth := !strings.ContainsAny(textOf(row), " ▖▗"); smooth != (n == 1 || n > len(row)) {
			t.Errorf("%d checks: it is smooth: %v, %q", n, smooth, textOf(row))
		}
		if 2*n-1 <= len(row) && pieces != n {
			t.Errorf("%d checks: %d pieces in %q", n, pieces, textOf(row))
		}
		all := strings.Repeat("p", n)
		done := onCard(checks(all))
		done.Beat = 10
		done.Turned = map[Bar]map[string]Turn{{Ref: of87}: turned(all[1:]+"r", all, 10)}
		if got := barIn(t, Draw(done, 46, 60)); len(got) != len(row) {
			t.Errorf("%d checks: the bar is %d columns long, and %d at the end", n, len(row), len(got))
		}
	}
}

// A piece that ends fills from the left, lights up once and rests. One that failed does so in red and stays red.
func TestAPieceThatEnds(t *testing.T) {
	t.Parallel()
	for to, want := range map[string]Color{"rrpr": {}, "rrfr": bad} {
		v := onCard(checks(to))
		v.Turned = map[Bar]map[string]Turn{{Ref: of87}: turned("rrrr", to, 100)}
		at := func(beat int) []Color {
			v.Beat = beat
			row := barIn(t, Draw(v, 137, 60))
			long := (len(row) + 1) / 4
			return looksOf(row[2*long : 3*long-1])
		}
		first, half := at(100), at(100+Beats*2/5)
		ran := onCard(checks("rrrr"))
		runs := func(beat int) []Color {
			ran.Beat = beat
			row := barIn(t, Draw(ran, 137, 60))
			long := (len(row) + 1) / 4
			return looksOf(row[2*long : 3*long-1])
		}
		if n := len(half) - 1; !slices.Equal(first, runs(100)) || far(half[0], want) > 40 && want != (Color{}) || far(half[n], runs(100 + Beats*2/5)[n]) > 40 {
			t.Errorf("%s: it does not fill from the left: %+v, then %+v", to, first, half)
		}
		v.Turned = nil
		light := func(beat int) (n int) {
			with := at(beat)
			for _, c := range with {
				n += int(c.R) + int(c.G) + int(c.B)
			}
			return n / len(with)
		}
		rests := light(100 + Beats*6/5)
		v.Turned = map[Bar]map[string]Turn{{Ref: of87}: turned("rrrr", to, 100)}
		if lit := light(100 + Beats*6/5); lit < rests+60 {
			t.Errorf("%s: it does not light up: %d, and at rest %d", to, lit, rests)
		}
		if got := at(100 + BarBeats - 1)[0]; want != (Color{}) && got != want {
			t.Errorf("%s: it stays %+v", to, got)
		}
	}
}

// Whatever completes ends in the same way: the gaps close, a light crosses, and all is green with its last words.
func TestABarThatCompletes(t *testing.T) {
	t.Parallel()
	b := board("shop", "x", job("A-1", "In Progress", "One", 5, 5))
	met := View{Picture: withBoards(picture(), b), Moves: true}
	was := Criteria(b.Tasks[0].Criteria)
	page := paperView(core.Ready, "can be merged", nil)
	page.Moves = true
	for name, c := range map[string]struct {
		v          View
		bar        Bar
		key        string
		from       core.Going
		count, all string
	}{
		"checks on Home":       {onCard(checks("ppppp")), Bar{Ref: of87}, Keys(checked("ppppp"))[4], core.Runs, "5 of 5", " passed"},
		"checks on their page": {page, Bar{page.Doc.Ref, true}, Keys(page.Doc.Paper.Checks)[8], core.Runs, "9 of 9", "all 9 passed"},
		"criteria":             {met, Bar{Ref: b.TaskRef(b.Tasks[0])}, Keys(was)[4], core.Waits, "5 of 5 checked", "all 5 checked"},
	} {
		for _, w := range []int{46, 137, 288} {
			at := func(beat int) (*Frame, []Cell) {
				c.v.Beat, c.v.Turned = beat, map[Bar]map[string]Turn{c.bar: {c.key: {c.from, 100}}}
				f := Draw(c.v, w, 100)
				if name != "checks on Home" {
					f.Rows = slices.Concat(f.Rows[:4], f.Rows[slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool {
						return strings.Contains(l, "CHECKS") || strings.Contains(l, "IN PROGRESS")
					}):])
				}
				return f, barIn(t, f)
			}
			f, row := at(100)
			if !strings.Contains(textOf(row), " ") || !strings.Contains(f.String(), c.count) || strings.Contains(f.String(), c.all) {
				t.Errorf("%s at %d: it has ended at once: %q\n%s", name, w, textOf(row), f)
			}
			short := len(row)
			_, row = at(100 + Beats*17/10)
			long := len(row) // with what was left over behind the last piece
			if strings.Contains(textOf(row), " ") || long < short || slices.Contains(looksOf(row), good) {
				t.Errorf("%s at %d: the gaps are not closed: %q %+v", name, w, textOf(row), looksOf(row))
			}
			if _, row = at(100 + Beats*22/10); row[0].FG.G <= row[long-1].FG.G {
				t.Errorf("%s at %d: the light does not come from the left: %+v", name, w, looksOf(row))
			}
			f, row = at(100 + BarBeats)
			if has(t, f, c.all); len(row) != long || slices.ContainsFunc(row, func(c Cell) bool { return c.Text != "▄" || c.FG != good }) {
				t.Errorf("%s at %d: it is not one green line of %d: %q", name, w, long, textOf(row))
			}
			if _, last := at(100 + BarBeats - 1); far(last[long-1].FG, good) > 25 || far(last[0].FG, good) > 25 {
				t.Errorf("%s at %d: it jumps at the end: %+v", name, w, looksOf(last))
			}
		}
	}
}

// No colour jumps from one frame to the next, whatever changes.
func TestABarMovesInSmallSteps(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{{"pprw", "pppr"}, {"pprr", "ppfr"}, {"ppps", "ppps"}, {"pppr", "pppp"}, {"pfpr", "pfpp"}, {"pppr", "ppps"}, {"pppp", "rrww"}, {"ffff", "wwww"}} {
		for _, n := range []int{1, 12} { // pieces, and one smooth bar
			rest := strings.Repeat(c[1], n-1)
			v := onCard(checks(rest + c[1]))
			v.Turned = map[Bar]map[string]Turn{{Ref: of87}: turned(rest+c[0], rest+c[1], 100)}
			var was []Cell
			for beat := 100; beat < 110+BarBeats; beat++ {
				v.Beat = beat
				row := barIn(t, Draw(v, 137, 60))
				for i := range min(len(was), len(row)) {
					if d := far(was[i].FG, row[i].FG); d > 60 && was[i].Text != " " && row[i].Text != " " {
						t.Fatalf("%v, %d times: %d at column %d in frame %d", c, n, d, i, beat)
					}
				}
				was = row
			}
		}
	}
}

// Without motion, or with few colours, no frame differs from another.
func TestABarStandsStill(t *testing.T) {
	t.Parallel()
	for name, set := range map[string]func(v *View){"no motion": func(v *View) { v.Moves = false }, "few colours": func(v *View) { v.Few = true }} {
		none := onCard(core.Pull{Ref: of87, Number: 87, Title: "One", Stage: core.Unsettled})
		many := strings.Repeat("prw", 40)
		for _, v := range []View{onCard(checks("pfsrw")), onCard(checks("ppppp")), onCard(checks(many)), none} {
			set(&v)
			v.Turned = map[Bar]map[string]Turn{{Ref: of87}: turned("rrrrr", "ppppp", 100)}
			v.Beat = 101
			want := barIn(t, Draw(v, 137, 60))
			for beat := 102; beat < 102+4*Beats; beat += 7 {
				if v.Beat = beat; !slices.Equal(barIn(t, Draw(v, 137, 60)), want) {
					t.Errorf("%s: it moves", name)
					break
				}
			}
		}
	}
}

// The light passes over what is done in about four seconds and then rests. A check that runs never fills by itself.
func TestTheLightPassesAndRests(t *testing.T) {
	t.Parallel()
	const w = 60
	var brightest []float64
	for beat := 1; beat <= 13*Beats/2; beat++ {
		g := View{Moves: true, Beat: beat}.gauge(Bar{}, checked("ppppppppr"), true)
		still := g
		g.w, still.w = w, w
		at, most := -1.0, 0
		for x := range 53 {
			if d := far(g.lit(calm, x), calm); d > most {
				at, most = float64(x), d
			}
		}
		if most > 10 {
			brightest = append(brightest, at)
		}
		for _, x := range []int{54, 59} { // of the piece that runs
			if c := g.cell(8, x, x-54, 6); far(c, track) > far(calm, track) {
				t.Fatalf("the piece that runs is %+v", c)
			}
		}
	}
	if s := float64(len(brightest)) / Beats; s < 2.5 || s > 4 || !slices.IsSorted(brightest) {
		t.Errorf("the light is seen for %.1f seconds: %v", s, brightest)
	}
}

// If nothing can be counted a light goes to and fro. The words above it say that it is not settled.
func TestALightGoesToAndFro(t *testing.T) {
	t.Parallel()
	for _, w := range []int{20, 46, 137, 288} {
		v := onCard(core.Pull{Ref: of87, Number: 87, Title: "One", Stage: core.Unsettled})
		var at []int
		for beat := 1; beat < 4*Beats; beat++ {
			v.Beat = beat
			f := Draw(v, w, 60)
			if beat == 1 {
				has(t, f, "not settled")
				if strings.Contains(f.String(), "GitHub ") {
					t.Errorf("at %d the words are there twice", w)
				}
			}
			row, most := looksOf(barIn(t, f)), 0
			for x, c := range row {
				if far(c, track) > far(row[most], track) {
					most = x
				}
			}
			at = append(at, most)
		}
		end := slices.Index(at, slices.Max(at))
		back := 0 // the colours of the bar differ a little, so the brightest column can be one or two behind
		for i := range end {
			back = max(back, at[i]-at[i+1])
		}
		if back > 2 || slices.Min(at) > 1 || slices.Max(at) < 6 || at[len(at)-1] >= slices.Max(at) {
			t.Errorf("at %d the light goes %v", w, at)
		}
	}
}

// All pieces of a bar are equally long and so are all gaps, whatever their number and the room. What is left over stays
// empty at the end, and it is less than a piece more for each of them would need.
func TestThePiecesAndTheGapsAreEqual(t *testing.T) {
	t.Parallel()
	for w := 1; w < 120; w++ {
		for n := 1; n <= w; n++ {
			at, unit := laid(n, w), 2
			if 2*n-1 > w {
				unit = 1
			}
			long, gap := at[0][1]-at[0][0], unit
			if n > 1 {
				gap = at[1][0] - at[0][1]
			}
			for i, p := range at {
				if p[1]-p[0] != long || long < 1 || i > 0 && p[0]-at[i-1][1] != gap {
					t.Fatalf("%d pieces in %d columns: %v", n, w, at)
				}
			}
			if left := 2*w - at[n-1][1]; at[0][0] != 0 || gap != unit && gap != 2*unit || left < 0 || left >= n*unit {
				t.Fatalf("%d pieces in %d columns leave %d halves: %v", n, w, left, at)
			}
		}
	}
}

// The bars of all cards have the same place, so what stands beside them begins in one column. A bar with nothing to divide
// fills its place.
func TestWhatStandsBesideABarBeginsInOneColumn(t *testing.T) {
	t.Parallel()
	pulls := []core.Pull{checks("pppsppppp"), checks("ppfpr"), checks("rrwwwww"), {Stage: core.Running}, {Stage: core.Running, Checks: 70, Done: 20}}
	for _, w := range []int{46, 47, 120, 137, 288} {
		begins := map[int]int{}
		for _, q := range pulls {
			q.Ref, q.Number, q.Title = of87, 87, "One"
			v := onCard(q)
			v.Moves = false
			for l := range strings.SplitSeq(Draw(v, w, 60).String(), "\n") {
				at := strings.LastIndexAny(l, "▄▖▗")
				if at < 0 || !strings.Contains(l, "┃") || strings.Contains(l, "█") {
					continue
				}
				_, size := utf8.DecodeRuneInString(l[at:])
				if rest := l[at+size:]; strings.Trim(rest, " │") != "" {
					begins[utf8.RuneCountInString(l)-utf8.RuneCountInString(strings.TrimLeft(rest, " "))]++
				}
			}
		}
		if len(begins) != 1 {
			t.Errorf("at %d the words begin in the columns %v", w, begins)
		}
		for _, n := range begins {
			if n != len(pulls) {
				t.Errorf("at %d there are words beside %d of %d bars", w, n, len(pulls))
			}
		}
	}
}
