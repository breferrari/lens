package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

// script is a file of steps. Each line is one, and # begins a remark:
//
//	frame window | phone     what is drawn around the pane
//	size COLUMNS ROWS        of the pane, before anything else happens in it
//	show SESSION KIND        what a session does, in the words of internal/world. Before Lens begins, or later
//	wait TEXT                until it is on the screen
//	record                   an animation begins here
//	hold SECONDS
//	until SECONDS            the time since Lens began: it asks GitHub once a minute
//	pass NUMBER              all checks of a pull request are done, for the next time that Lens asks
//	tap TEXT                 where it stands, once it stands still
//	                         ONE … TEXT is the first TEXT after ONE in the same row
//	finger SECONDS           how long a finger is seen before each tap from here on: 0.6 if this is not said
//	find TEXT                turn the wheel until it is on the screen
//	keys "TEXT"              as Go writes it
//	next                     another pane, beside this one, with a world of its own
type script struct {
	frame string
	panes [][]step
}

type step struct {
	line int
	do   string
	with string
}

func read(text string) (s script, err error) {
	s = script{frame: "window", panes: [][]step{nil}}
	for i, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		do, with, _ := strings.Cut(l, " ")
		with = strings.TrimSpace(with)
		switch do {
		case "frame":
			s.frame = with
		case "next":
			s.panes = append(s.panes, nil)
		case "size", "show", "wait", "record", "hold", "until", "pass", "finger", "tap", "find", "keys":
			s.panes[len(s.panes)-1] = append(s.panes[len(s.panes)-1], step{i + 1, do, with})
		default:
			return s, fmt.Errorf("line %d: there is no step %q", i+1, do)
		}
	}
	return s, nil
}

// moves says whether the picture is a recording: one of its steps begins it.
func (s script) moves() bool {
	for _, p := range s.panes {
		if slices.ContainsFunc(p, func(s step) bool { return s.do == "record" }) {
			return true
		}
	}
	return false
}

// piece is something that Lens wrote, and when.
type piece struct {
	at   time.Duration
	text string
}

// spot is a place in the pane, in cells and parts of them.
type spot struct{ x, y float64 }

// touch is a finger on the pane. It is there a moment before Lens hears of it.
type touch struct {
	spot
	comes, down time.Duration
}

// film is what happened in a pane.
type film struct {
	cols, rows int
	pieces     []piece
	touches    []touch
	from, to   time.Duration
}

const (
	patient = 90 * time.Second
	still   = 400 * time.Millisecond // Lens refuses a tap for 350 after the page moved
	aim     = 600 * time.Millisecond // how long a finger is seen before the tap
	lift    = 120 * time.Millisecond // how long it takes to come and to go
)

// player is Lens in a pane of an invented world.
type player struct {
	film
	outside *os.File
	got     chan piece
	screen  *reference.Terminal
	began   time.Time
	aims    time.Duration // how long a finger is seen before the tap
}

// play goes through the steps of one pane.
func play(ctx context.Context, lens string, steps []step) (f film, err error) {
	if len(steps) == 0 || steps[0].do != "size" {
		return f, errors.New("the first step of a pane is its size")
	}
	if _, err := fmt.Sscan(steps[0].with, &f.cols, &f.rows); err != nil {
		return f, fmt.Errorf("line %d: %w", steps[0].line, err)
	}
	dir, err := os.MkdirTemp("/tmp", "lens") // short, because of the socket in it
	if err != nil {
		return f, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	w, err := world.New(dir)
	if err != nil {
		return f, err
	}
	defer w.Close()
	rest := steps[1:]
	for len(rest) > 0 && rest[0].do == "show" {
		if err := show(w, rest[0].with); err != nil {
			return f, fmt.Errorf("line %d: %w", rest[0].line, err)
		}
		rest = rest[1:]
	}
	pictures := filepath.Join(w.Home, "Pictures")
	if err := os.Mkdir(pictures, 0o700); err != nil {
		return f, err
	}
	outside, inside, err := open(f.cols, f.rows)
	if err != nil {
		return f, err
	}
	defer func() { _ = outside.Close() }() // nothing is written to it any more
	c := exec.CommandContext(ctx, lens)
	c.Dir, c.Stdin, c.Stdout, c.Stderr = w.Home, inside, inside, os.Stderr
	c.Env = append(w.Env(), "COLORTERM=truecolor", "TERM_PROGRAM=rex", "LENS_PICTURES="+pictures)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := errors.Join(c.Start(), inside.Close()); err != nil {
		return f, err
	}
	defer func() {
		_ = c.Process.Signal(syscall.SIGTERM)
		_ = c.Wait() // it was told to end
	}()
	if err := w.LensIs(c.Process.Pid); err != nil {
		return f, err
	}
	p := &player{film: f, outside: outside, got: make(chan piece, 1000), screen: reference.NewTerminal(f.cols, f.rows), began: time.Now()}
	go p.listen()
	for _, s := range rest {
		if err := p.step(s, w); err != nil {
			return f, fmt.Errorf("line %d, %s %s: %w. There is:\n%s", s.line, s.do, s.with, err, strings.Join(p.screen.Screen().Lines(), "\n"))
		}
	}
	p.to = time.Since(p.began)
	if keys := w.Typed(); len(keys) > 0 {
		fmt.Println("  typed", keys)
	}
	return p.film, nil
}

func show(w *world.World, what string) error {
	name, kind, _ := strings.Cut(what, " ")
	return w.Show(name, world.Kind(strings.TrimSpace(kind)))
}

func (p *player) listen() {
	b := make([]byte, 1<<16)
	for {
		n, err := p.outside.Read(b)
		if n > 0 {
			p.got <- piece{time.Since(p.began), string(b[:n])}
			if s := answer(b[:n]); s != "" {
				_, _ = io.WriteString(p.outside, s)
			}
		}
		if err != nil {
			close(p.got)
			return
		}
	}
}

// until takes what Lens writes, until something is so.
func (p *player) until(ok func() bool) error {
	for limit := time.After(patient); !ok(); {
		select {
		case s, more := <-p.got:
			if !more {
				return errors.New("lens has ended")
			}
			p.pieces = append(p.pieces, s)
			if _, err := io.WriteString(p.screen, s.text); err != nil {
				return err
			}
		case <-time.After(10 * time.Millisecond):
		case <-limit:
			return errors.New("it did not come")
		}
	}
	return nil
}

func (p *player) hold(d time.Duration) error {
	end := time.Now().Add(d)
	return p.until(func() bool { return time.Now().After(end) })
}

// find gives the middle of a text on the screen, or nothing.
func (p *player) find(text string) (at spot, there bool) {
	return place(p.screen.Screen().Lines(), text)
}

func place(rows []string, text string) (at spot, there bool) {
	first, second, two := strings.Cut(text, " … ")
	if two {
		text = second
	}
	for y, l := range rows {
		skipped := 0
		if two {
			before, rest, found := strings.Cut(l, first)
			if !found {
				continue
			}
			skipped, l = utf8.RuneCountInString(before+first), rest
		}
		if before, _, found := strings.Cut(l, text); found {
			return spot{x: float64(skipped+utf8.RuneCountInString(before)) + float64(utf8.RuneCountInString(text))/2, y: float64(y) + 0.5}, true
		}
	}
	return at, false
}

// aimAt waits until a text stands still, and puts a finger there.
func (p *player) aimAt(text string) (t touch, err error) {
	var last spot
	var since time.Time
	steady := func(d time.Duration) func() bool {
		return func() bool {
			if at, there := p.find(text); !there || at != last {
				last, since = at, time.Now()
			}
			return last != spot{} && time.Since(since) > d
		}
	}
	if err := p.until(steady(still)); err != nil {
		return t, err
	}
	t = touch{spot: last, comes: time.Since(p.began)}
	if err := p.hold(cmp.Or(p.aims, aim)); err != nil {
		return t, err
	}
	if now, _ := p.find(text); now != last {
		return t, errors.New("it moved under the finger: run this again")
	}
	t.down = time.Since(p.began)
	return t, nil
}

func (p *player) mouse(button int, at spot, end string) error {
	_, err := fmt.Fprintf(p.outside, "\x1b[<%d;%d;%d%s", button, int(at.x)+1, int(at.y)+1, end)
	return err
}

func (p *player) step(s step, w *world.World) error {
	switch s.do {
	case "wait":
		return p.until(func() bool { _, there := p.find(s.with); return there })
	case "record":
		p.from = time.Since(p.began)
	case "hold":
		n, err := strconv.ParseFloat(s.with, 64)
		if err != nil {
			return err
		}
		return p.hold(time.Duration(n * float64(time.Second)))
	case "until":
		n, err := strconv.ParseFloat(s.with, 64)
		if err != nil {
			return err
		}
		return p.hold(time.Duration(n*float64(time.Second)) - time.Since(p.began))
	case "finger":
		n, err := strconv.ParseFloat(s.with, 64)
		p.aims = time.Duration(n * float64(time.Second))
		return err
	case "pass":
		n, err := strconv.Atoi(s.with)
		if err != nil {
			return err
		}
		return w.Pass(n)
	case "keys":
		text, err := strconv.Unquote(s.with)
		if err != nil {
			return err
		}
		_, err = io.WriteString(p.outside, text)
		return err
	case "tap":
		t, err := p.aimAt(s.with)
		if err != nil {
			return err
		}
		p.touches = append(p.touches, t)
		return errors.Join(p.mouse(0, t.spot, "M"), p.mouse(0, t.spot, "m"))
	case "find":
		for range 50 {
			if at, there := p.find(s.with); there && at.y < float64(p.rows-7) { // above what is always at the bottom
				return nil
			}
			if err := errors.Join(p.mouse(65, spot{x: float64(p.cols) / 2, y: 5}, "M"), p.hold(200*time.Millisecond)); err != nil {
				return err
			}
		}
		return errors.New("it is not on the page")
	case "show":
		return show(w, s.with)
	}
	return nil
}

// finger is where a finger is at a time, and how much of it is seen: it comes and goes softly.
func (f film) finger(at time.Duration) (is spot, seen, down float64) {
	for _, t := range f.touches {
		last := t.down + lift/2
		if at < t.comes || at > last+lift {
			continue
		}
		if at >= t.down {
			down = 1
		}
		return t.spot, min(1, float64(at-t.comes)/float64(lift), 1-float64(at-last)/float64(lift)), down
	}
	return is, 0, 0
}
