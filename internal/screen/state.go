package screen

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// state is what a sign says. Turning says that something runs, breathing says look here. A sign that does neither stands
// still.
type state struct {
	still string // the sign when it does not turn
	Style
	turn  []string // what follows each other while something runs, or nil
	steps int      // frames of motion that each of them stays
	look  bool     // it is worth a look, or the user has to do something
}

var (
	halves = []string{"◐", "◓", "◑", "◒"}
	dots   = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"} // only for what Lens does itself

	waits = state{still: "●", FG: warm, look: true}
)

// running is what a session does, and what checks do. It turns about once in a second.
func running(look bool) state {
	return state{still: "◐", FG: calm, turn: halves, steps: Beats / 4, look: look}
}

// busy is what Lens says while it does something itself: small, before words, and never the sign of a thing. Without motion
// the words say it alone.
func (v View) busy(words string) string {
	if !v.Moves {
		return words
	}
	return dots[v.Beat/(Beats/10)%len(dots)] + " " + words
}

// again is the same for words that stand there in any case. Most readings are over too fast to be seen, and then there is
// no sign. since is the frame in which it began, or 0.
func (v View) again(since int, words string) string {
	if since == 0 || v.Beat-since < Beats/4 {
		return words
	}
	return v.busy(words)
}

func (x state) moves() bool { return x.turn != nil || x.look }

// sign is a state as it is drawn now, with the space behind it.
func (v View) sign(x state) bit {
	b := bit{x.still + " ", x.Style}
	if !v.Moves {
		return b
	}
	if x.turn != nil {
		b.text = x.turn[v.Beat/x.steps%len(x.turn)] + " "
	}
	switch {
	case x.look && x.turn != nil: // calmer than what waits for the user
		b.FG = breath(v, x.FG, 2.4, 0.45) // and not so dark that nobody sees what turns
	case x.look:
		b.FG = breath(v, x.FG, 1.2, 0.6)
	}
	return b
}

// signed is the sign without that space.
func (v View) signed(x state) bit {
	b := v.sign(x)
	b.text = strings.TrimSpace(b.text)
	return b
}

// led is a row whose pieces begin with a sign, each with the look of its sign on that and not on its words, which stand
// still. The signs are those of the pieces, in their order, and one without a text is none.
func led(row, pieces, signs []bit) (out []bit) {
	for _, b := range row {
		i := slices.Index(pieces, b)
		if i < 0 || signs[i].text == "" {
			out = append(out, b)
			continue
		}
		before, words, _ := strings.Cut(b.text, signs[i].text)
		own := b.Style
		own.FG = signs[i].FG
		out = append(out, bit{before + signs[i].text, own}, bit{words, b.Style})
	}
	return out
}

// fullContext is from how many percent on a session is going to make its context smaller soon.
const fullContext = 90

// ofSession is the state of a session.
func ofSession(x core.Session, now time.Time) state {
	switch {
	case x.Waiting():
		return waits
	case x.State == core.Working:
		return running(x.Full >= fullContext || x.WaitsLong(now))
	}
	return state{still: "○", Style: soft}
}

// ofTask is the state of a task. It waits on the user only if it has a question itself: that of its session stands beside
// it.
func ofTask(p core.Picture, b core.Board, t core.Task) state {
	phase := b.Phase(t.Status)
	switch {
	case phase == core.Done:
		return state{still: "✓", FG: good}
	case hasQuestion(t):
		return waits
	case worked(p, b, t):
		return running(false)
	case phase == core.Doing:
		return state{still: "◐", FG: calm}
	case phase == core.ToVerify: // nobody builds it, and it is not done
		return state{still: "○", FG: blue}
	}
	return state{still: "○", Style: soft}
}

func isWorking(x core.Session) bool { return x.State == core.Working }

// worked says whether a session works on a task that is not done.
func worked(p core.Picture, b core.Board, t core.Task) bool {
	return b.Phase(t.Status) != core.Done && slices.ContainsFunc(p.At(b, t), isWorking)
}

// ofPull is the state of an open pull request.
func ofPull(q core.Pull) state {
	x := state{still: mark(q.Stage), Style: tone(q.Stage)}
	switch q.Stage {
	case core.Running:
		x.turn, x.steps = halves, Beats/4
	case core.Failing:
		x.look = q.Done < q.Checks // it has failed already, and others still run
	}
	return x
}

// onChip is the same where there is no bar: while checks run, the sign says how far they are.
func onChip(q core.Pull) state {
	if q.Stage != core.Running || q.Checks == 0 {
		return ofPull(q)
	}
	x := howFull(q.Done, q.Checks, true)
	x.Bold = true
	return x
}

// pullChip names a pull request on the card of something else.
func (v View) pullChip(q core.Pull) (chip, sign bit) {
	sign = v.signed(onChip(q))
	return pill(fmt.Sprintf("%s #%d", sign.text, q.Number), tone(q.Stage).FG, chipBG), sign
}

// taskChip names a task there. Its sign says how many of its criteria are met.
func (v View) taskChip(b core.Board, t core.Task) (chip, sign bit) {
	switch n := len(t.Criteria); {
	case b.Phase(t.Status) == core.Done:
		sign = v.signed(state{still: "✓", FG: good})
	case n > 0 && t.Met() == n: // a tick would say that it is done
		sign = v.signed(state{still: "●", FG: calm})
	case n > 0:
		sign = v.signed(howFull(t.Met(), n, worked(v.Picture, b, t)))
	default:
		return pill(t.ID, softer, chipBG), bit{}
	}
	return pill(sign.text+" "+t.ID, softer, chipBG), sign
}

// ofCheck is the state of one check.
func ofCheck(how core.Going) state {
	switch how {
	case core.Broken:
		return state{still: "✗", FG: bad}
	case core.GivenUp:
		return state{still: "○", Style: soft}
	case core.Waits: // nothing runs yet
		return state{still: "◌", Style: soft}
	case core.Skipped:
		return state{still: "○", Style: soft}
	case core.Runs:
		return running(false)
	}
	return state{still: "✓", FG: good}
}

// howFull says how much of something there is, where no bar says it. It breathes while that still moves.
func howFull(done, of int, moves bool) state {
	if done >= of {
		return state{still: "✓", FG: good}
	}
	x := state{still: "○", FG: calm, look: moves}
	if done > 0 {
		x.still = "◕"
	}
	switch part := 8 * done; { // the nearest quarter, but neither none nor all of it
	case done == 0:
	case part < 3*of:
		x.still = "◔"
	case part < 5*of:
		x.still = "◑"
	}
	return x
}

// SignsMove says whether a sign on a page turns or breathes, so that it has to be drawn again and again. The page is that
// of a session, or what a document has.
func SignsMove(p core.Picture, session string, d *core.Document) bool {
	at := func(list []core.Session) bool {
		return slices.ContainsFunc(list, func(x core.Session) bool { return ofSession(x, p.Now).moves() })
	}
	pull := func(q core.Pull, there bool) bool { return there && ofPull(q).moves() }
	switch {
	case session != "":
		x, there := p.Session(session)
		return there && (at([]core.Session{x}) || pull(p.PullOf(x)))
	case d == nil:
	case d.Board != nil && d.Task != nil:
		b, t := *d.Board, *d.Task
		return ofTask(p, b, t).moves() || at(p.At(b, t)) || pull(p.PullFor(b, t)) ||
			slices.ContainsFunc(b.Needed(t), func(w core.Wait) bool { return !w.Missing && !w.Away && ofTask(p, b, w.Task).moves() })
	case d.Board != nil:
		all := d.Board.Columns()
		return d.Column < len(all) && slices.ContainsFunc(all[d.Column].Tasks, func(t core.Task) bool { return ofTask(p, *d.Board, t).moves() })
	case d.Paper != nil:
		repo, _ := p.Repo(d.Ref.In)
		return at(p.In(repo)) || d.Pull != nil && ofPull(*d.Pull).moves() ||
			slices.ContainsFunc(d.Paper.Checks, func(c core.Run) bool { return c.How.Open() }) || // also one that waits: a light passes over the others
			slices.ContainsFunc(tasksOf(p, d.Ref), func(x boardTask) bool { return worked(p, x.board, x.task) })
	}
	return false
}
