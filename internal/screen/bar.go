package screen

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// Bar says which bar is meant: that of a task, or of a pull request. The page of a pull request is read for itself, so its
// bar can know more than the one on Home.
type Bar struct {
	Ref  core.Ref
	Page bool
}

// Turn is a change of one piece of a bar that Lens saw while the bar was on the screen: what the piece was before, and the
// frame of the change.
type Turn struct {
	From core.Going
	At   int
}

// What follows a change, in seconds: the piece fills, and if it was the last one, the gaps close and a light crosses.
const (
	fills   = 0.9
	closes  = 0.7
	crosses = 1.2
)

// BarBeats is how many frames all of that takes.
const BarBeats = 3 * Beats

var (
	white = rgb(255, 255, 255)
	pale  = rgb(255, 215, 225)     // of a piece that fails, for a moment
	idle  = mix(track, calm, 0.28) // a piece that runs, away from its light
	gone  = mix(ink, track, 0.55)  // one that was skipped, fainter than one that waits
)

// Keys names the pieces of a bar, so that each is found again in the next answer. Two of the same name count.
func Keys(list []core.Run) (out []string) {
	seen := map[string]int{}
	for _, c := range list {
		k := c.Flow + "/" + c.Name
		seen[k]++
		out = append(out, k+"#"+strconv.Itoa(seen[k]))
	}
	return out
}

// Criteria are the pieces of the bar of a task: one that is not met waits.
func Criteria(list []core.Check) (out []core.Run) {
	for _, c := range list {
		r := core.Run{Name: c.Text, How: core.Waits}
		if c.Checked {
			r.How = core.Passed
		}
		out = append(out, r)
	}
	return out
}

// gauge is a bar at one frame. All bars are drawn by it, so all of them move and end in the same way.
type gauge struct {
	w     int // columns
	list  []core.Run
	flows bool // what is done has the moving colours, and a light passes over it
	beat  int  // or 0 if it stands still
	turns []Turn

	rest    Color   // what is done, once nothing runs
	rested  float64 // from 0 to 1, how far it is on the way to that
	closed  float64 // the gaps
	crossed float64 // the last light. After it all is green
}

func (v View) gauge(id Bar, list []core.Run, flows bool) gauge {
	g := gauge{list: list, flows: flows, turns: make([]Turn, len(list)), rest: darker(good, barDim)}
	if !flows {
		g.rest = calm
	}
	last := 0
	if v.Moves && !v.Few {
		g.beat = v.Beat
		if turned := v.Turned[id]; len(turned) > 0 {
			for i, k := range Keys(list) {
				if t, is := turned[k]; is && v.Beat-t.At < BarBeats {
					g.turns[i], last = t, max(last, t.At)
				}
			}
		}
	}
	// How all of it stands, and how it stood before the last change.
	stands := func(how func(i int) core.Going) (ended, well bool) {
		ended, well = true, true
		for i := range list {
			ended = ended && !how(i).Open()
			well = well && (how(i) == core.Passed || how(i) == core.Skipped)
		}
		return ended, well
	}
	ended, well := stands(func(i int) core.Going { return list[i].How })
	before, wellBefore := stands(func(i int) core.Going {
		if t := g.turns[i]; last > 0 && t.At == last {
			return t.From
		}
		return list[i].How
	})
	since := g.since(last)
	goes := func(is, was bool) float64 {
		switch {
		case last == 0 || is == was:
			return float64(btoi(is))
		case is:
			return ease((since - fills) / closes)
		}
		return 1 - ease(since/fills)
	}
	g.rested, g.closed = goes(ended, before), goes(well, wellBefore)
	switch {
	case well && !wellBefore && last > 0:
		g.rested, g.crossed = 0, max(0, min(1, (since-fills-closes)/crosses))
	case well:
		g.crossed = 1
	case wellBefore && last > 0: // it begins again
		g.rest = good
	}
	return g
}

func (g gauge) since(beat int) float64 { return float64(g.beat-beat) / Beats }

// done says whether all of it is one green line.
func (g gauge) done() bool { return g.crossed >= 1 }

// said gives the words behind a bar their place in its end: its last words come while the light crosses, and turn green.
func (g gauge) said(counts, last bit) bit {
	if g.crossed < 0.5 {
		return counts
	}
	last.FG = shift(quiet, good, ease(2*g.crossed-1))
	return last
}

// laid gives each of n pieces its place in w columns, counted in halves of a column. All pieces are equally long, and so are
// all gaps: one or two columns, whichever fills more of the place, or halves of them if there is no room for more. What is
// left over stays empty at the end.
func laid(n, w int) [][2]int {
	unit := 2 // halves
	if 2*n-1 > w {
		unit = 1
	}
	room := 2 * w / unit
	long, gap := (room+1)/n-1, 1
	if wide := (room+2)/n - 2; wide >= 1 && n*(wide+2)-2 > n*(long+1)-1 {
		long, gap = wide, 2
	}
	out := make([][2]int, n)
	for i := range out {
		from := i * (long + gap)
		out[i] = [2]int{unit * from, unit * (from + long)}
	}
	return out
}

// bar draws a piece for each part of the list, or one smooth bar if there are more of them than columns.
func (g gauge) bar(w int) []bit {
	switch {
	case w < 1 || len(g.list) == 0:
		return nil
	case len(g.list) > w:
		return g.smooth(w)
	}
	return g.pieces(laid(len(g.list), w), w)
}

func (g gauge) pieces(at [][2]int, w int) (out []bit) {
	g.w = w
	if g.done() {
		return allDone(w)
	}
	own := slices.Repeat([]int{none}, 2*w)
	for i, p := range at {
		for x := p[0]; x < min(p[1], len(own)); x++ {
			own[x] = i
		}
	}
	before := 0
	for x := range w {
		l, r := own[2*x], own[2*x+1]
		i := max(l, r)
		if i == none { // a gap
			b := bit{" ", soft}
			if g.closed > 0 {
				c := g.look(core.Passed, before, x, 0, 1)
				b = bit{"▄", Style{FG: g.crossing(shift(ink, c, g.closed), x)}}
			}
			out = append(out, b)
			continue
		}
		before = i
		first := at[i][0] / 2
		c := g.cell(i, x, x-first, (at[i][1]+1)/2-first)
		if g.crossed > 0 {
			c = g.crossing(c, x)
		}
		text := "▄"
		switch {
		case l == r || g.closed*float64(w) > float64(x): // half a column cannot fade, so these close one after the other
		case l == none:
			text = "▗"
		default:
			text = "▖"
		}
		out = append(out, bit{text, Style{FG: c}})
	}
	return out
}

// cell is one column of a piece: its colour. k is its place in the piece, which is so long.
func (g gauge) cell(i, x, k, long int) Color {
	how, t := g.list[i].How, g.turns[i]
	c := g.look(how, i, x, k, long)
	if t.From == 0 {
		return c
	}
	since := g.since(t.At)
	far := ease(since / fills)
	if t.From.Open() && !how.Open() { // it fills from the left and lights up once
		far = ease((far*(float64(long)+1.5) - float64(k)) / 1.5)
		up := math.Sin(math.Pi * max(0, min(1, (since-fills+0.35)/1.3)))
		switch how {
		case core.Passed:
			c = shift(c, white, 0.55*up*up)
		case core.Broken:
			c = shift(c, pale, 0.6*up*up)
		}
	}
	return shift(g.look(t.From, i, x, k, long), c, far)
}

// look is that column if nothing had changed lately.
func (g gauge) look(how core.Going, i, x, k, long int) Color {
	switch how {
	case core.Broken:
		return bad
	case core.GivenUp, core.Skipped:
		if g.closed == 0 {
			return gone
		}
		return shift(gone, g.look(core.Passed, i, x, k, long), g.closed) // it comes with the gaps
	case core.Waits:
		return track
	case core.Runs: // nobody knows how far it is, so only a small light walks in it
		if g.beat == 0 {
			return idle
		}
		walk := 0.5 - 0.5*math.Cos(float64(g.beat)/Beats*1.6+float64(i)*1.1)
		if long < 3 { // no room to walk
			return shift(idle, calm, 0.85*walk)
		}
		return shift(idle, calm, 0.85*glow(walk*float64(long-1)-float64(k), 1.3))
	}
	c := calm
	if g.flows {
		c = g.lit(darker(shade(x, 16, g.beat), barDim), x)
	}
	return shift(c, g.rest, g.rested)
}

// lit lets the soft light pass over what is done, in about 4 seconds and then after a rest. It goes at the pace of the
// whole bar, so that it does not jump when a piece ends.
func (g gauge) lit(c Color, x int) Color {
	const pass, all, beside = 4.0, 6.5, 5.0
	at := math.Mod(float64(g.beat)/Beats, all) / pass
	if g.beat == 0 || at >= 1 {
		return c
	}
	front := (float64(g.w)+2*beside)*(0.5-0.5*math.Cos(math.Pi*at)) - beside
	return shift(c, white, 0.28*glow(front-float64(x), 3.2)*(1-max(g.rested, g.closed)))
}

const wake = 12 // columns that the last light begins before the bar and ends behind it

func (g gauge) front() float64 { return float64(g.w+2*wake)*ease(g.crossed) - wake }

// passed says how far the last light is past a column.
func (g gauge) passed(x int) float64 { return max(0, min(1, (g.front()-float64(x)+3)/6)) }

func (g gauge) crossing(c Color, x int) Color {
	if g.crossed == 0 {
		return c
	}
	return shift(shift(c, good, g.passed(x)), white, 0.5*glow(g.front()-float64(x), 5))
}

// smooth is a bar without pieces. It says how many have ended, and first how many of them failed.
func (g gauge) smooth(w int) (out []bit) {
	g.w = w
	if g.done() {
		return allDone(w)
	}
	// how much there is of what is like that, while some of it still changes
	sum := func(is func(core.Going) bool) (n float64) {
		for i, c := range g.list {
			to := float64(btoi(is(c.How)))
			if t := g.turns[i]; t.From != 0 {
				from := float64(btoi(is(t.From)))
				to = from + (to-from)*ease(g.since(t.At)/fills)
			}
			n += to
		}
		return n
	}
	each := float64(w) / float64(len(g.list))
	full := each * sum(func(h core.Going) bool { return !h.Open() })
	broken := sum(func(h core.Going) bool { return h == core.Broken })
	broken = max(broken*each, min(1, broken)) // one can be seen at least
	for x := range w {
		c := g.look(core.Passed, 0, x, 0, 1)
		c = shift(track, shift(c, bad, broken-float64(x)), full-float64(x))
		out = append(out, bit{"▄", Style{FG: g.crossing(c, x)}})
	}
	return out
}

// allDone is a bar of which all is done.
func allDone(w int) []bit { return []bit{{strings.Repeat("▄", w), Style{FG: good}}} }

// comet is a bar for what cannot be counted: a light with a tail goes to and fro.
func (v View) comet(w int) (out []bit) {
	const tail = 14
	at := func(beat int) float64 { return (0.5 - 0.5*math.Cos(float64(beat)/Beats*1.7)) * float64(w-1) }
	for x := range w {
		light := 0.0
		if v.Moves && !v.Few {
			for k := range tail { // where it was just now
				light = max(light, (1-float64(k)/tail)*glow(at(v.Beat-k)-float64(x), 1.4))
			}
		}
		out = append(out, bit{"▄", Style{FG: shift(track, darker(shade(x, 16, 0), barDim), light)}})
	}
	return out
}

// ease goes from 0 to 1, slowly at both ends.
func ease(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * x * (x*(x*6-15) + 10)
}

func glow(far, wide float64) float64 { return math.Exp(-(far / wide) * (far / wide)) }

// shift is mix without its steps, for what moves slowly, and quick enough for every column of every bar.
func shift(a, b Color, t float64) Color {
	t = max(0, min(1, t))
	one := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t)) }
	return rgb(one(a.R, b.R), one(a.G, b.G), one(a.B, b.B))
}
