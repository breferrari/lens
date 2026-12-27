// Package rextest is a stand-in for the rex command. It answers from a file, in the shape of the real one
// (Rex 1.0.1), and records what was typed. What it does not know, it refuses.
package rextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const session = "session:00000000-0000-4000-8000-000000000000"

// Name is the command this stands in for. PaneVar is how a program learns which pane it runs in, and
// ServerVar which server it belongs to.
const (
	Name      = "rex"
	PaneVar   = "REX_BLOCK"
	ServerVar = "REX_SERVER"
)

// Record is one program status record.
type Record struct {
	ID    string `json:"id,omitempty"` // of a subagent or of a command in the background; the session itself has none
	At    string `json:"updated_at"`   // changes each time something is asked; the stand-in fills it in
	State string `json:"state"`
	Kind  string `json:"kind,omitempty"`
	App   string `json:"app"`
	Msg   string `json:"msg,omitempty"`
}

// Look is what a pane shows, and the files its program writes when it gets there.
type Look struct {
	Screen string // with escape codes
	Record *Record
	Next   map[string]Look // what each key leads to from here
	Files  map[string]string
}

// Pane is one terminal.
type Pane struct {
	ID, Name, CWD string
	PID           int
	Rows          int // how much of the screen is visible; the lines before are the scrollback. 0 is all of it
	Now           Look
	Beside        map[string]Record // what the program reports under a name of its own, as for a subagent
	Next          map[string]Look   // what one typed text leads to
	Late          []string          // what it draws right after the script that types has read the records, one for each time
	Dialog        *Dialog           // draws the screen and takes the keys, until it is over
}

// Key is something that was typed.
type Key struct{ Session, Text string }

type state struct {
	Panes  []*Pane
	Keys   []Key
	Turn   int // counts what was asked or said, so that every record is a new one
	Copies []copied
	Unseen string // why the app does not show a pane that Lens goes to, in the words of the script
	Front  string // the name of the pane that somebody went to last
	Zoomed string // the pane that fills the window
	View   int    // counts the changes of the layout, as the real Rex does
	Looks  int    // counts the scripts that ran: each one attaches to the session, and the real Rex tells that too
}

// copied is a text that left a pane, in the words of Rex.
type copied struct{ Pane, Name, Text string }

// stamp makes a record a new one, even if it says the same as the one before.
func (st *state) stamp(l *Look) {
	if l.Record == nil {
		return
	}
	st.Turn++
	r := *l.Record
	r.At = time.Date(2026, 1, 1, 10, 0, 0, st.Turn*1000, time.UTC).Format("2006-01-02T15:04:05.000000Z07:00")
	l.Record = &r
}

// process is what a pane says about its program.
func (p *Pane) process() map[string]any {
	return map[string]any{"foreground": map[string]any{"pid": p.PID, "name": "claude", "cwd": p.CWD}, "ancestors": []any{}, "home": filepath.Dir(filepath.Dir(p.CWD))}
}

// reported is every record of a pane, the one without a name first.
func (p *Pane) reported() (all []Record) {
	if p.Now.Record != nil {
		all = append(all, *p.Now.Record)
	}
	for _, name := range slices.Sorted(maps.Keys(p.Beside)) {
		all = append(all, p.Beside[name])
	}
	return all
}

// open copies same in send.lua: which record counts.
func (p *Pane) open(asking string) (Record, bool) {
	all := p.reported()
	if a := slices.DeleteFunc(slices.Clone(all), func(r Record) bool { return r.State != asking }); len(a) > 0 {
		all = a
	} else {
		all = slices.DeleteFunc(all, func(r Record) bool { return r.ID != "" })
	}
	if len(all) != 1 {
		return Record{}, false
	}
	return all[0], true
}

// records is what the program in a pane reported.
func (p *Pane) records() []any {
	out := []any{}
	for _, r := range p.reported() {
		out = append(out, struct {
			Record
			Owner map[string]any `json:"owner"`
		}{r, map[string]any{"pid": p.PID, "name": "claude"}})
	}
	return out
}

// Store is the file the stand-in answers from. Each call of the command is its own process.
type Store string

func (s Store) with(change bool, f func(*state) error) (err error) {
	h, err := os.OpenFile(string(s), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, h.Close()) }()
	if err := syscall.Flock(int(h.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	var st state
	if err := json.NewDecoder(h).Decode(&st); err != nil && err != io.EOF {
		return err
	}
	if err := f(&st); err != nil || !change {
		return err
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if err := h.Truncate(0); err != nil {
		return err
	}
	_, err = h.WriteAt(b, 0)
	return err
}

func (l Look) write() error {
	for f, text := range l.Files {
		how := os.O_TRUNC
		if filepath.Ext(f) == ".jsonl" { // a conversation, which only grows
			how = os.O_APPEND
		}
		h, err := os.OpenFile(f, os.O_WRONLY|os.O_CREATE|how, 0o600)
		if err != nil {
			return err
		}
		_, err = h.WriteString(text)
		if err := errors.Join(err, h.Close()); err != nil {
			return err
		}
	}
	return nil
}

// Put adds a pane, or replaces the one with the same id.
func (s Store) Put(p Pane) error {
	return s.with(true, func(st *state) error {
		if p.Dialog != nil {
			p.Now.Screen, p.Now.Record.Msg = p.Dialog.screen(), p.Dialog.msg()
		}
		st.stamp(&p.Now)
		if err := p.Now.write(); err != nil {
			return err
		}
		p.Now.Files = nil // they can be large, and each call reads all of this
		for i, q := range st.Panes {
			if q.ID == p.ID {
				st.Panes[i] = &p
				return nil
			}
		}
		st.Panes = append(st.Panes, &p)
		return nil
	})
}

// Remove takes a pane away.
func (s Store) Remove(id string) error {
	return s.with(true, func(st *state) error {
		st.Panes = slices.DeleteFunc(st.Panes, func(p *Pane) bool { return p.ID == id })
		return nil
	})
}

// Front is the name of the pane that somebody went to last.
func (s Store) Front() (name string, err error) {
	err = s.with(false, func(st *state) error { name = st.Front; return nil })
	return
}

// Draw clears the screen of a pane and draws on it, as a program does. What was there goes to the scrollback.
// With a record, the program also reports that, and without a screen it reports only that.
func (s Store) Draw(id, screen string, r *Record) error {
	return s.with(true, func(st *state) error {
		for _, p := range st.Panes {
			if p.ID != id {
				continue
			}
			lines := append(p.lines(), strings.Split(screen, "\n")...)
			if screen != "" || r == nil {
				p.Now.Screen = strings.Join(append(lines, make([]string, max(0, p.Rows-strings.Count(screen, "\n")-1))...), "\n")
			}
			if r != nil {
				p.Now.Record = r
				st.stamp(&p.Now)
			}
			return nil
		}
		return fmt.Errorf("no pane %q", id)
	})
}

// Late has a pane draw a screen right after the script that types has read its records, one for each time that it does. ""
// draws nothing.
func (s Store) Late(id string, screens ...string) error {
	return s.with(true, func(st *state) error {
		for _, p := range st.Panes {
			if p.ID == id {
				p.Late = screens
				return nil
			}
		}
		return fmt.Errorf("no pane %q", id)
	})
}

// late does that.
func (s Store) late(id string, all []string) error {
	if len(all) == 0 {
		return nil
	}
	if err := s.Late(id, all[1:]...); err != nil || all[0] == "" {
		return err
	}
	return s.Draw(id, all[0], nil)
}

// Copy tells that a text left a pane. The name is that of the event: "selection_copied", "clipboard_written" or
// "url_clicked".
func (s Store) Copy(id, name, text string) error {
	return s.with(true, func(st *state) error {
		st.Copies = append(st.Copies, copied{id, name, text})
		return nil
	})
}

// Unseen makes the app refuse to show another pane, with a reason. Without one it shows it.
func (s Store) Unseen(why string) error {
	return s.with(true, func(st *state) error {
		st.Unseen = why
		return nil
	})
}

// zoom fills the window with a pane, or restores the layout if there is none.
func (st *state) zoom(id string) {
	if st.Zoomed != id {
		st.Zoomed = id
		st.View++
	}
}

// Zoom does that from elsewhere, as an app does by itself. No pane means that the layout is restored.
func (s Store) Zoom(id string) error {
	return s.with(true, func(st *state) error { st.zoom(id); return nil })
}

// Report adds a record under a name, or replaces it. Without a state it takes it away.
func (s Store) Report(id, name string, r Record) error {
	return s.with(true, func(st *state) error {
		for _, p := range st.Panes {
			if p.ID != id {
				continue
			}
			if r.State == "" {
				delete(p.Beside, name)
				return nil
			}
			r.ID = name
			l := Look{Record: &r}
			st.stamp(&l)
			if p.Beside == nil {
				p.Beside = map[string]Record{}
			}
			p.Beside[name] = *l.Record
			return nil
		}
		return fmt.Errorf("no pane %q", id)
	})
}

// lines is the screen with its scrollback.
func (p *Pane) lines() []string { return strings.Split(p.Now.Screen, "\n") }

var moves = regexp.MustCompile(`\x1b\[(\d+);(\d+)H`)

type cell struct{ Row, Col int }

// cursor is where the last code in the screen that moves it put it.
func (p *Pane) cursor() (c cell) {
	for _, l := range p.rows() {
		for _, m := range moves.FindAllStringSubmatch(l, -1) {
			c.Row, _ = strconv.Atoi(m[1])
			c.Col, _ = strconv.Atoi(m[2])
		}
	}
	return c
}

// visible is the screen with so many lines of its scrollback, or as many as there are, and how many that is.
func (p *Pane) visible(above int) ([]string, int) {
	l, hidden := p.rows(), []string{}
	if all := p.lines(); p.Rows > 0 && len(all) > p.Rows {
		hidden = all[:len(all)-p.Rows]
	}
	above = min(above, len(hidden))
	l = append(slices.Clone(hidden[len(hidden)-above:]), l...)
	for i := range l {
		l[i] = moves.ReplaceAllString(l[i], "")
	}
	return l, above
}

func (p *Pane) rows() []string {
	l := p.lines()
	if p.Rows > 0 && len(l) > p.Rows {
		l = l[len(l)-p.Rows:]
	}
	return append(l, make([]string, max(0, p.Rows-len(l)))...)
}

// Keys returns everything typed so far, in order.
func (s Store) Keys() (keys []Key, err error) {
	err = s.with(false, func(st *state) error { keys = st.Keys; return nil })
	return
}

type refusal struct {
	code int
	text string
}

func (r refusal) Error() string { return r.text }

// Main answers one call of rex and returns its exit code.
func (s Store) Main(args []string) int {
	err := s.answer(args)
	if err == nil {
		return 0
	}
	fmt.Fprintln(os.Stderr, "Error:", err)
	if r, ok := errors.AsType[refusal](err); ok {
		return r.code
	}
	return 1
}

var escape = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func (s Store) answer(args []string) error {
	at := map[string]string{"-b": os.Getenv(PaneVar), "--format": "text"}
	var words []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "-b", "-s", "--format", "-e", "--args":
			if i++; i == len(args) {
				return refusal{2, "flag needs an argument: " + a}
			}
			at[a] = args[i]
		case "--json", "--trim":
		case "--all", "--on", "--off":
			at[a] = "yes"
		default:
			if strings.HasPrefix(a, "-") {
				return refusal{2, "the stand-in does not know the flag " + a}
			}
			words = append(words, a)
		}
	}
	say := func(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }
	pane := func(change bool, f func(*state, *Pane) error) error {
		return s.with(change, func(st *state) error {
			for _, p := range st.Panes {
				if p.ID == at["-b"] {
					return f(st, p)
				}
			}
			return refusal{3, fmt.Sprintf("block target %q not found", at["-b"])}
		})
	}
	typed := func(text string) error {
		return pane(true, func(st *state, p *Pane) error {
			st.Keys = append(st.Keys, Key{p.Name, text})
			if p.Dialog != nil {
				return p.press(st, text)
			}
			if next, ok := p.Next[text]; ok {
				if was := p.Now.Record; was != nil && next.Record != nil && next.Record.State == was.State && next.Next != nil {
					next.Record = was // text that only appears in a message box is nothing to report
				} else {
					st.stamp(&next)
				}
				p.Now, p.Next = next, next.Next
				return next.write()
			}
			return nil
		})
	}
	var in input
	given := func() error { // what a script is given comes through the input
		if at["--args"] != "-" {
			return refusal{2, "the stand-in reads arguments only from the input"}
		}
		if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
			return err
		}
		if in.Session != session {
			return refusal{1, fmt.Sprintf("session.attach: session %q not found", in.Session)}
		}
		at["-b"] = in.Block
		return nil
	}

	if len(words) > 0 && words[0] == "do" {
		if err := s.with(true, func(st *state) error { st.Looks++; return nil }); err != nil {
			return err
		}
	}

	switch call := strings.Join(words[:min(3, len(words))], " "); {
	case call == "whoami":
		return say(map[string]any{"session_id": session, "block_id": os.Getenv(PaneVar), "rex_version": "1.0.1"})
	case call == "capture":
		return pane(false, func(_ *state, p *Pane) error {
			text := p.Now.Screen
			if at["--format"] == "text" {
				text = escape.ReplaceAllString(text, "")
			}
			fmt.Println(text)
			return nil
		})
	case len(words) == 2 && words[0] == "send":
		return typed(words[1])
	case len(words) == 2 && words[0] == "send-key":
		return typed("<" + words[1] + ">")
	case call == "zoom":
		return pane(true, func(st *state, p *Pane) error {
			switch {
			case at["--on"] != "" || at["--off"] == "" && st.Zoomed != p.ID:
				st.zoom(p.ID)
			case st.Zoomed != "": // to restore one that is not zoomed gives it the focus, and that ends the zoom of another
				st.zoom("")
			}
			return nil
		})
	case call == "do" && strings.HasPrefix(at["-e"], "-- focus:"):
		var in struct{ From, To target }
		if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
			return err
		}
		return s.with(true, func(st *state) error {
			find := func(at target) int {
				return slices.IndexFunc(st.Panes, func(p *Pane) bool { return p.ID == at.Block && at.Session == session })
			}
			i, why := find(in.To), st.Unseen
			if i < 0 {
				return refusal{1, "the pane is gone"}
			}
			to := st.Panes[i]
			if find(in.From) < 0 { // then no app is known to ask, but the focus moves
				why = "nobody"
			}
			if st.Zoomed != to.ID { // another pane in the same window takes the focus
				st.zoom("")
			}
			st.Front = to.Name
			return say(map[string]string{"why": why})
		})
	case call == "do" && strings.HasPrefix(at["-e"], "-- device:"):
		return say(map[string]string{"platform": "macos", "version": "1.0.2"})
	case call == "events" && at["--all"] != "":
		return s.events(say)
	case call == "events":
		for os.Getppid() != 1 { // nothing happens by itself; end with the program that listens
			time.Sleep(time.Second)
		}
		return nil
	case call == "api call session.view":
		return s.with(false, func(st *state) error {
			blocks := []map[string]string{}
			for _, p := range st.Panes {
				blocks = append(blocks, map[string]string{"block_id": p.ID, "label": p.Name})
			}
			return say(map[string]any{"session_id": session, "windows": []any{map[string]any{"window_id": "window:0", "layers": []any{map[string]any{"layer_id": "layer:0", "blocks": blocks}}}}})
		})
	case call == "do" && strings.HasPrefix(at["-e"], "-- panes:"): // it cannot run Lua, so it knows each script by its first line
		return s.with(false, func(st *state) error {
			panes := []map[string]any{}
			for _, p := range st.Panes {
				q := map[string]any{"session": session, "label": "invented", "window": "window:0", "zoomed": st.Zoomed == p.ID, "alone": len(st.Panes) == 1, "id": p.ID, "process": p.process()}
				if r := p.records(); len(r) > 0 {
					q["records"] = r
				}
				panes = append(panes, q)
			}
			return say(map[string]any{"panes": panes})
		})
	case call == "do" && strings.HasPrefix(at["-e"], "-- text:"):
		var in struct {
			Panes []struct{ Session, Block string }
			Lines int
		}
		if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
			return err
		}
		return s.with(false, func(st *state) error {
			var texts []map[string]string
			for _, w := range in.Panes {
				i := slices.IndexFunc(st.Panes, func(p *Pane) bool { return p.ID == w.Block && w.Session == session })
				if i < 0 {
					texts = append(texts, map[string]string{"failed": "format: not_found: no such block"})
					continue
				}
				l := strings.Split(strings.TrimRight(escape.ReplaceAllString(st.Panes[i].Now.Screen, ""), "\n"), "\n")
				texts = append(texts, map[string]string{"text": strings.Join(l[max(0, len(l)-in.Lines):], "\n")})
			}
			return say(map[string]any{"texts": texts})
		})
	case call == "do" && strings.HasPrefix(at["-e"], "-- look:"):
		if err := given(); err != nil {
			return err
		}
		return pane(false, func(_ *state, p *Pane) error {
			lines, above := p.visible(in.Above)
			c := p.cursor()
			if c != (cell{}) {
				c.Row += above
			}
			return say(map[string]any{"before": p.records(), "lines": lines, "after": p.records(), "cursor": c, "above": above})
		})
	case call == "do" && strings.HasPrefix(at["-e"], "-- send:"):
		if err := given(); err != nil {
			return err
		}
		return s.send(in, pane, typed, say)
	case strings.HasPrefix(call, "block call "):
		return pane(false, func(_ *state, p *Pane) error {
			switch words[2] {
			case "size":
				return say(map[string]int{"cell_width_px": 9, "cell_height_px": 19})
			case "process":
				return say(p.process())
			case "program_status":
				return say(map[string]any{"records": p.records()})
			}
			return refusal{1, "the stand-in does not know the method " + words[2]}
		})
	}
	return refusal{1, "the stand-in does not know: rex " + strings.Join(args, " ")}
}

// target is how a script is told of a pane.
type target struct{ Session, Block string }

// input is what the scripts look and send are given.
type input struct {
	Session, Block, ID, Text, Asking, Press string
	Part                                    []string
	Enter, Dry, Page                        bool
	Above                                   int
	Shows                                   string
	Cursor                                  cell
	Calm                                    []string
	PID                                     int
}

// holds copies holds in send.lua.
func (in input) holds(rows []string) bool {
	to := len(rows) - 1
	for to >= 0 && rows[to] != in.Part[len(in.Part)-1] {
		to--
	}
	from := to - 1
	for from >= 0 && rows[from] != in.Part[0] {
		from--
	}
	return from >= 0 && strings.Join(strings.Fields(escape.ReplaceAllString(strings.Join(rows[from+1:to], ""), "")), "") == in.Shows
}

// send copies send.lua: the same checks in the same order, and the same wait before Enter.
func (s Store) send(in input, pane func(bool, func(*state, *Pane) error) error, typed func(string) error, say func(any) error) error {
	type result struct {
		Outcome string `json:"outcome"`
		Why     string `json:"why,omitempty"`
		By      string `json:"by,omitempty"`
	}
	same := func(p *Pane) bool {
		r, ok := p.open(in.Asking)
		if len(in.Calm) > 0 {
			return ok && slices.Contains(in.Calm, r.State) && p.PID == in.PID
		}
		return ok && r.At == in.ID
	}
	ok, by, accepted := false, "screen", ""
	if err := pane(false, func(_ *state, p *Pane) error {
		n, at := 0, 0
		lines, above := p.visible(in.Above)
		for i := range lines {
			if i+len(in.Part) <= len(lines) && slices.Equal(lines[i:i+len(in.Part)], in.Part) {
				n, at = n+1, i
			}
		}
		c := p.cursor()
		accepted = p.Now.Screen // all that the terminal gives, with the cursor
		ok = n == 1 && (in.Shows == "" || c.Row+above-at == in.Cursor.Row && c.Col == in.Cursor.Col)
		return nil
	}); err != nil {
		return say(result{"failed", err.Error(), "terminal"})
	}
	record := func() error { // whether it still counts, by a call of its own. The pane can change before and after it
		var late []string
		if err := pane(false, func(_ *state, p *Pane) error { ok, late = same(p), p.Late; return nil }); err != nil {
			return err
		}
		return s.late(in.Block, late)
	}
	still := func() error { // the last read of the screen, for a page of a dialog
		return pane(false, func(_ *state, p *Pane) error { ok = p.Now.Screen == accepted; return nil })
	}
	if ok {
		if err := pane(false, func(*state, *Pane) error { return nil }); err != nil { // the size once more
			return say(result{"failed", err.Error(), "terminal"})
		}
		if err := record(); err != nil {
			return say(result{"failed", err.Error(), "terminal"})
		}
		if by = "record"; ok && in.Page {
			by = "screen"
			if err := still(); err != nil {
				return say(result{"failed", err.Error(), "terminal"})
			}
		}
	}
	if !ok {
		return say(result{Outcome: "changed", By: by})
	}
	write := func(text string) error {
		if in.Dry {
			return nil
		}
		return typed(text)
	}
	if key := map[string]string{"left": "\x1b[D", "right": "\x1b[C"}[in.Press]; key != "" {
		if err := write(key); err != nil {
			return say(result{"unclear", err.Error(), "terminal"})
		}
	}
	if in.Text != "" {
		if err := write(in.Text); err != nil {
			return say(result{"unclear", err.Error(), "terminal"})
		}
	}
	if in.Enter {
		if in.Text != "" {
			time.Sleep(300 * time.Millisecond)
			if in.Shows != "" && !in.Dry {
				full := false
				for try := 0; !full && try <= 20; try++ {
					if try > 0 {
						time.Sleep(100 * time.Millisecond)
					}
					if err := pane(false, func(_ *state, p *Pane) error {
						rows, _ := p.visible(0)
						full, accepted = in.holds(rows), p.Now.Screen
						return nil
					}); err != nil {
						return say(result{"unclear", err.Error(), "terminal"})
					}
				}
				if !full {
					return say(result{"unclear", "typed, but not sent: the box has more in it", "box"})
				}
			}
			if err := record(); err != nil || !ok {
				return say(result{"unclear", "typed, but not sent: something else was asked", "record"})
			}
			if in.Page && in.Shows != "" && !in.Dry {
				if err := still(); err != nil || !ok {
					return say(result{"unclear", "typed, but not sent: the screen changed", "screen"})
				}
			}
		}
		if err := write("\r"); err != nil {
			return say(result{"unclear", err.Error(), "terminal"})
		}
	}
	return say(result{Outcome: "sent"})
}

// events tells what changes in the store, until the program that listens is gone. It hears every way to change it,
// so a test makes an event with Put, or by typing something that leads to another Look.
func (s Store) events(say func(any) error) error {
	inSession := func(event map[string]any) error {
		return say(map[string]any{"type": "session_event", "payload": map[string]any{"session_id": session, "event": event}})
	}
	looks, view, copies, told := -1, 0, 0, map[string]map[string]string{} // -1: what is there at the start is not told
	for ; os.Getppid() != 1; time.Sleep(10 * time.Millisecond) {
		var now state
		if err := s.with(false, func(st *state) error { now = *st; return nil }); err != nil {
			return err
		}
		if looks >= 0 && now.Looks != looks {
			for _, what := range []string{"client_connected", "client_disconnected"} {
				if err := inSession(map[string]any{"type": what, "payload": map[string]any{"client_id": "client:0"}}); err != nil {
					return err
				}
			}
		}
		if looks >= 0 && now.View != view {
			if err := inSession(map[string]any{"type": "session_view_changed", "payload": map[string]any{"revision": now.View}}); err != nil {
				return err
			}
		}
		status := func(p, name string, payload map[string]any) error {
			if looks < 0 {
				return nil
			}
			return inSession(map[string]any{"type": "block_event", "payload": map[string]any{
				"block_id": p, "creator_name": "com.superlogical.terminal", "name": name, "payload": payload,
			}})
		}
		for _, p := range now.Panes {
			there := map[string]string{}
			named := map[string]Record{}
			maps.Copy(named, p.Beside)
			if p.Now.Record != nil {
				named[""] = *p.Now.Record
			}
			for id, r := range named {
				there[id] = r.At
				if told[p.ID][id] != r.At {
					if err := status(p.ID, "program_status_changed", map[string]any{"id": id, "record": r, "reason": "report"}); err != nil {
						return err
					}
				}
			}
			for id := range told[p.ID] {
				if there[id] == "" {
					if err := status(p.ID, "program_status_removed", map[string]any{"ids": []string{id}, "reason": "clear"}); err != nil {
						return err
					}
				}
			}
			told[p.ID] = there
		}
		for _, c := range now.Copies[min(copies, len(now.Copies)):] {
			key := "text"
			if c.Name == "url_clicked" {
				key = "url"
			}
			if err := status(c.Pane, c.Name, map[string]any{key: c.Text, "id": 1}); err != nil {
				return err
			}
		}
		looks, view, copies = now.Looks, now.View, len(now.Copies)
	}
	return nil
}
