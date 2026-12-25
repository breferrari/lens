package app

import (
	"math"
	"slices"
	"time"

	"github.com/charmbracelet/harmonica"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// motion is what moves on the screen, one step at a time. A screen only gets numbers from it.
type motion struct {
	beating  bool // the next step is on its way
	off, vel float64
	at       *page // the page that was drawn last, or nil for Home
	drawn    bool  // once
	back     bool  // the page is one from before, which is just there
}

var spring = harmonica.NewSpring(harmonica.FPS(screen.Beats), 9, 0.8)

// moves says whether anything on the screen does: on Home the name always does.
func (l *loop) moves() bool {
	v := &l.view
	return l.home || l.turns() || l.chosen != nil || l.writing != nil || l.motion.off != 0 || l.runs() || v.Toast != "" || v.Quitting && v.Beat-v.QuitAt < screen.Beats/2
}

// runs says whether the open page is a pull request with a check or a session at work, or a task with a session at work
// or with something that waits on the user.
func (l *loop) runs() bool {
	if l.home {
		return false
	}
	d := l.pages[l.at].doc
	if d != nil && d.Task != nil && d.Board != nil {
		at := l.view.Picture.At(*d.Board, *d.Task)
		return len(d.Task.Asks) > 0 && d.Board.Phase(d.Task.Status) != core.Done || slices.ContainsFunc(at, moving)
	}
	if d == nil || d.Paper == nil {
		return false
	}
	repo, _ := l.view.Picture.Repo(d.Ref.In)
	return slices.ContainsFunc(d.Paper.Checks, func(c core.Run) bool { return c.How == core.Runs }) ||
		slices.ContainsFunc(l.view.Picture.In(repo), moving)
}

// moving says whether the sign of a session breathes.
func moving(s core.Session) bool { return s.State == core.Working || s.Waiting() }

// turns says whether the open board has a task that a session works on.
func (l *loop) turns() bool {
	p := l.pages[l.at]
	if p.ref.Kind != core.RefBoard || p.doc == nil || p.doc.Board == nil {
		return false
	}
	all := p.doc.Board.Columns()
	return p.doc.Column < len(all) && all[p.doc.Column].Phase != core.Done && slices.ContainsFunc(all[p.doc.Column].Tasks, func(t core.Task) bool {
		return slices.ContainsFunc(l.view.Picture.At(*p.doc.Board, t), func(s core.Session) bool { return s.State == core.Working })
	})
}

// keepMoving lets the next step come, if there is one to take.
func (l *loop) keepMoving() {
	if l.Still || l.motion.beating || l.quit || !l.moves() {
		return
	}
	l.motion.beating = true
	l.after(time.Second/screen.Beats, func() {
		m, v := &l.motion, &l.view
		m.beating = false
		v.Beat++
		if m.off, m.vel = spring.Update(m.off, m.vel, 0); math.Abs(m.off) < 0.5 && math.Abs(m.vel) < 1 {
			m.off, m.vel = 0, 0
		}
		v.Slide = int(math.Round(m.off))
		if v.Beat-v.Toasted >= screen.ToastBeats {
			v.Toast = ""
		}
		l.fill()
	})
}

// comeIn starts the motion of a page that was not there before: a page comes in from the right, and on Home the cards do.
func (l *loop) comeIn() {
	m, v := &l.motion, &l.view
	var at *page
	if !l.home {
		at = l.pages[l.at].page
	}
	if m.drawn && m.at == at {
		return
	}
	m.off, m.vel = 0, 0
	switch {
	case l.Still:
	case at == nil:
		v.Entered = v.Beat
	case !m.back:
		m.off = float64(l.w)
	}
	v.Slide = int(m.off)
	m.at, m.drawn, m.back = at, true, false
}

// fill lets the bars of running checks go to where they belong.
func (l *loop) fill() {
	was := l.view.Filled
	l.view.Filled = map[core.Ref]float64{}
	for _, q := range l.view.Picture.Pulls() {
		if q.Stage != core.Running || q.Checks == 0 {
			continue
		}
		to := float64(q.Done) / float64(q.Checks)
		if at, known := was[q.Ref]; known && math.Abs(to-at) > 0.005 {
			to = at + (to-at)*0.15
		}
		l.view.Filled[q.Ref] = to
	}
}

// toast says what went well. It goes away by itself.
func (l *loop) toast(text string) { l.view.Toast, l.view.Toasted = text, l.view.Beat }

func (l *loop) sent(to core.Session, words string) { l.toast("sent to " + to.Name + ": " + words) }

// asksToQuit takes every key while the user is asked whether Lens ends.
func (l *loop) asksToQuit(key string) {
	switch key {
	case "q", "y", "enter", "ctrl-c":
		l.quit = true
	default:
		l.view.Quitting = false
	}
}
