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

	looked map[screen.Bar]looked
	turned int // when a piece of a bar changed last, or 0
}

var spring = harmonica.NewSpring(harmonica.FPS(screen.Beats), 9, 0.8)

// moves says whether anything on the screen does: on Home the name always does.
func (l *loop) moves() bool {
	v, m := &l.view, &l.motion
	return l.atHome() || !l.home && l.signs() || l.sending || l.editing != nil || l.opening.loud || m.turned > 0 && v.Beat-m.turned < screen.BarBeats || l.chosen != nil || l.writing != nil || l.motion.off != 0 || v.Toast != "" || v.Quitting && v.Beat-v.QuitAt < screen.Beats/2
}

// atHome says whether Home itself is what is seen, and not what a release brings.
func (l *loop) atHome() bool { return l.home && l.brought.page == nil }

// signs says whether a sign on the open page turns or breathes.
func (l *loop) signs() bool {
	p := l.pages[l.at]
	return screen.SignsMove(l.view.Picture, p.session, p.doc)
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
	})
}

// comeIn starts the motion of a page that was not there before: a page comes in from the right, and on Home the cards do.
func (l *loop) comeIn() {
	m, v := &l.motion, &l.view
	var at *page
	if at = l.brought.page; !l.home {
		at = l.pages[l.at].page
	}
	if m.drawn && m.at == at {
		return
	}
	m.off, m.vel = 0, 0
	v.Turned, m.turned = nil, 0 // what ended on another page is over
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

// looked is what Lens saw last of the pieces of a bar, and when.
type looked struct {
	list []core.Run
	at   time.Time
}

// notice takes what was read about a bar just now, and tells the screen which pieces changed since Lens looked before. What
// changed while nobody saw it, or longer ago than usual, is only there: it does not play as if it happened now.
func (l *loop) notice(bar screen.Bar, list []core.Run, seen bool, usual time.Duration) {
	m, v, now := &l.motion, &l.view, time.Now()
	if m.looked == nil {
		m.looked = map[screen.Bar]looked{}
	}
	was, known := m.looked[bar]
	m.looked[bar] = looked{list, now}
	if l.Still || !known || !seen || now.Sub(was.at) > usual || slices.Equal(was.list, list) {
		return
	}
	before := map[string]core.Going{}
	for i, k := range screen.Keys(was.list) {
		before[k] = was.list[i].How
	}
	turned := map[string]screen.Turn{}
	for k, t := range v.Turned[bar] { // what still moves
		if v.Beat-t.At < screen.BarBeats {
			turned[k] = t
		}
	}
	for i, k := range screen.Keys(list) {
		if from, there := before[k]; there && from != list[i].How {
			turned[k], m.turned = screen.Turn{From: from, At: v.Beat}, v.Beat
		}
	}
	if v.Turned == nil {
		v.Turned = map[screen.Bar]map[string]screen.Turn{}
	}
	v.Turned[bar] = turned
}

func (l *loop) noticePulls(r core.Repo) {
	if r.Pulls.Err != nil {
		return
	}
	for _, q := range r.Pulls.Value {
		l.notice(screen.Bar{Ref: q.Ref}, q.Runs, l.home, repull*3/2)
	}
}

func (l *loop) noticeTasks(list []core.Board) {
	for _, b := range list {
		for _, t := range b.Tasks {
			ref := b.TaskRef(t)
			l.notice(screen.Bar{Ref: ref}, screen.Criteria(t.Criteria), l.home || l.pages[l.at].ref == ref, retask*3)
		}
	}
}

// noticePage does it for the page of a pull request, which is read for itself.
func (l *loop) noticePage(p *page) {
	if p.doc != nil && p.doc.Paper != nil {
		l.notice(screen.Bar{Ref: p.ref, Page: true}, p.doc.Paper.Checks, !l.home && l.pages[l.at].page == p, repull*3/2)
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
