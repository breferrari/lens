// Package core joins what a terminal and an agent report into one picture, and holds the safety rules.
// It names no terminal, no agent and no host.
package core

import (
	"cmp"
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Source is something Lens asks again and again. A failure never looks like an empty answer.
type Source[T any] struct {
	Value T
	At    time.Time // when Value came
	Err   error     // why the last try failed
}

// Set records one try. A failure keeps the last value.
func (s *Source[T]) Set(v T, err error, at time.Time) {
	if s.Err = err; err == nil {
		s.Value, s.At = v, at
	}
}

// Known says whether it ever answered.
func (s Source[T]) Known() bool { return !s.At.IsZero() }

// Ability is something a terminal may or may not be able to do.
type Ability string

const (
	Status Ability = "status" // say which question is open, and when it changed
	Send   Ability = "send"
	Focus  Ability = "focus"
	Zoom   Ability = "zoom"
	Follow Ability = "follow" // report copies and clicks
)

// Abilities holds "" for what a terminal can do, and the reason for what it cannot.
type Abilities map[Ability]string

// Why gives the reason an ability is missing, or "" if it is there.
func (a Abilities) Why(x Ability) string {
	why, said := a[x]
	if !said {
		return "this terminal does not say whether it can do that"
	}
	return why
}

// PaneID names a pane. Only its terminal knows what is in it.
type PaneID string

// Record is what a program told its terminal about itself.
type Record struct {
	ID        string // changes each time something is asked
	State     State  // Unknown if the terminal has no word of ours for it
	Kind, Msg string
	PID       int
	Part      string // which part of the program it is about, a subagent or a command in the background. Empty for the program itself
}

// Pane is one pane, with the numbers of the processes that run in it.
type Pane struct {
	Inside  string // what the programs in it are told that it is called
	ID      PaneID
	Folder  string
	PIDs    []int
	Records []Record
	Err     error // why its records could not be read; the other panes are not affected

	Group, Label string // the session of the terminal it is in, and the name of that
	Window       string
	Zoomed       bool // it fills its window. Only for a terminal with Zoom
	Alone        bool // its window certainly has no other pane, also none that is not in the list
}

// Terminal is where panes live. It grows with each task that needs more of the contract.
type Terminal interface {
	Abilities() Abilities
	Panes(context.Context) ([]Pane, error)
	// Look reads a pane once. A pane that is gone is an error, not an empty screen.
	Look(ctx context.Context, pane PaneID, above int) (Seen, error) // with so many lines of the scrollback, or as many as there are
	// Read gives the end of what several panes hold, with what has scrolled out of sight, in their order. It changes
	// nothing in them.
	Read(context.Context, []PaneID) ([]Text, error)
	// SendIf types, once, if the pane still has the record of Seen and still shows its Part.
	SendIf(context.Context, PaneID, Seen, Part, Input) (Outcome, error)
	Zoom(ctx context.Context, pane PaneID, on bool) error // fill the window with a pane, or restore its layout
	// Focus goes to the second pane and shows it where the first one is seen, which is Lens.
	Focus(ctx context.Context, from, to PaneID) error
	// Events tells what happens until the context ends, or until it cannot, and then says why. It needs
	// Status or Follow.
	Events(context.Context, func(Event)) error
}

// Device is the app of the terminal that shows a pane, such as the one on a phone.
type Device struct{ Platform, Version string }

// LinesRead is how many lines of each pane Read gives at most.
const LinesRead = 120

// Text is what a pane holds, safe to show, or why it could not be read. The other panes are not affected.
type Text struct {
	Text string
	Err  error // ErrGone if there is no such pane any more
}

// ErrNoText says that a path leads to something that nobody reads: a socket, a pipe or a device.
var ErrNoText = errors.New("it is no file to read")

// ErrGone says that a pane was closed.
var ErrGone = errors.New("the pane is gone")

// Agent is a kind of coding agent. It never talks to a terminal.
type Agent interface {
	Sessions(context.Context) ([]Session, error)
	Prompt(Session, Seen) Prompt
	Box(Session, Seen) Box // the message box of a session that asks nothing
}

// State is what a session is doing. It decides what is shown, and is never enough for typing.
type State string

const (
	Unknown State = ""
	Asking  State = "asking"
	Working State = "working"
	AtRest  State = "at rest"
)

// WantsPermission is the Want of a session that asks whether it may do something.
const WantsPermission = "wants permission"

// Session is one running agent.
type Session struct {
	ID, Name, Folder string
	PID              int
	State            State
	Want             string // what it asks for, in words
	Last             string // what it last said
	Since            time.Time
	Began            time.Time // when one that works began with it, if that is known
	Asked            string    // what the user wrote to it last, or ""
	AskedAt          time.Time // when that was
	Model            string    // the name of the model that it talks to, or ""
	Slow             time.Time // from when on one that works waits on something slow, a command or an agent, or zero if nothing says so
	Full             int       // how full its context is, in percent, or 0 if that is not known
	Helpers          []string  // the names of all agents that it ever started
	Now              string    // what one that works does right now, in its own words, or ""
	Agents           int       // how many of its agents work right now, as far as that is known
	Pane             PaneID    // empty unless it is certain
	NoTyping         string    // why nothing may be typed there
	placed           bool
}

// MayType says whether the pane and the state are certain. The question itself is checked again before sending.
func (s Session) MayType() bool { return s.placed && s.Pane != "" && s.NoTyping == "" }

// Waiting says whether it needs the user.
func (s Session) Waiting() bool { return s.State == Asking || s.Question() != "" }

// WaitsLong says whether it works, and waits on something slow meanwhile.
func (s Session) WaitsLong(now time.Time) bool {
	return s.State == Working && !s.Slow.IsZero() && !now.Before(s.Slow)
}

// Question is the last paragraph of what a session at rest said, if it ends in a question, or "". It is only shown:
// nothing may be typed because of it.
func (s Session) Question() string {
	text := strings.TrimSpace(s.Last)
	said := strings.TrimRightFunc(text, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`*_)"”`, r) })
	if s.State != AtRest || !strings.HasSuffix(said, "?") {
		return ""
	}
	from := len(text)
	for {
		line := strings.LastIndexByte(text[:from], '\n')
		if strings.TrimSpace(text[line+1:from]) == "" { // an empty line is above the paragraph
			break
		}
		if from = line; line < 0 {
			return text
		}
	}
	if from >= len(said) { // the question is in the paragraph before
		return ""
	}
	return text[from+1:]
}

// Message is something that can be said to a session at rest.
type Message struct {
	Name, Words string
	Target      string // what it is about, by its exact name, if it cannot be undone
	Main        bool   // it is the thing to do now
	Asks        bool   // it is a question that changes nothing, so a session that works may get it too
}

// Messages are those Lens offers.
func (s Session) Messages() []Message {
	if s.Question() != "" {
		return []Message{{Name: "Yes", Words: "yes"}, {Name: "No", Words: "no"}}
	}
	return []Message{{Name: "Status?", Words: "Where are we? Short answer.", Asks: true}}
}

// NoMessage is why nothing can be said to a session now, or "". Its message box is looked at just before typing.
func (s Session) NoMessage() string {
	switch {
	case s.State == Working:
		return "working: this comes back when it is at rest"
	case s.State == Asking:
		return "it has a question open: answer that first"
	case !s.MayType():
		return cmp.Or(s.NoTyping, "its pane is not certain")
	case s.State != AtRest:
		return "its state is not known yet"
	}
	return ""
}

// NoWords is why the user's own words cannot be sent to a session now, or "". One that works takes them, and reads them
// when it can.
func (s Session) NoWords() string {
	if s.State == Working && s.MayType() {
		return ""
	}
	if s.State == Working {
		return cmp.Or(s.NoTyping, "its pane is not certain")
	}
	return s.NoMessage()
}

// Not is why a message cannot be sent to a session now, or "".
func (s Session) Not(m Message) string {
	if m.Asks {
		return s.NoWords()
	}
	return s.NoMessage()
}

// NoWordsTo is NoWords of the session with this id.
func (p Picture) NoWordsTo(id string) string {
	s, there := p.Session(id)
	if !there {
		return "this session has ended"
	}
	return s.NoWords()
}

// Picture is everything the screens show.
type Picture struct {
	Now      time.Time
	Sessions Source[[]Session]
	Prompts  map[string]Prompt // what each session that asks has open, by the id of the session
	Pictures Source[int]       // how many the folder of pictures holds
	Repos    []Repo            // where somebody works
	Others   []Repo            // of which another pane names a number, though nobody works there. They have only a Name and Numbers
	Grounds  []Ground          // where projects with tasks are looked for
	Mentions Source[[]Mention] // what the panes beside Lens name. With a value and an error, some could not be read
	Update   Source[Update]    // a release that is newer than this Lens, if there is one
	NoRepos  error             // why some of them may be missing
	Panes    error             // why the terminal did not answer
	Own      PaneID            // the pane Lens is in, or empty if that is not certain
	Zoomed   bool              // that pane fills its window
	Alone    bool              // that pane is certainly the only one of its window, so it cannot be zoomed
}

// Session finds one by its id.
func (p Picture) Session(id string) (Session, bool) {
	for _, s := range p.Sessions.Value {
		if s.ID == id {
			return s, true
		}
	}
	return Session{}, false
}

// Asked is what a session asks, and why it cannot be answered here. Only without a reason may an answer be offered or
// sent. What was read is there in both cases, to be shown.
func (p Picture) Asked(s Session) (Prompt, string) {
	q, read := p.Prompts[s.ID]
	switch {
	case !s.MayType():
		return q, cmp.Or(s.NoTyping, "its pane is not certain")
	case !read:
		return q, "Lens has not read it yet"
	case q.Refusal == "" && q.Last() && len(q.Unanswered()) > 0:
		return q, "not every question has an answer yet"
	case q.Refusal == "" && (q.ID() == "" || len(q.Answers) == 0):
		return q, "Lens found no answers in it"
	}
	return q, q.Refusal
}

// PaneOf is the pane a process runs in, or empty unless it is exactly one.
func PaneOf(pid int, panes []Pane) (at PaneID) {
	for _, p := range panes {
		if slices.Contains(p.PIDs, pid) {
			if at != "" {
				return ""
			}
			at = p.ID
		}
	}
	return at
}

// Place finds the pane of each session and decides whether anything may be typed there. Who waits comes first.
func Place(sessions []Session, panes []Pane, can Abilities) []Session {
	out := slices.Clone(sessions)
	for i := range out {
		place(&out[i], panes, can)
	}
	slices.SortStableFunc(out, func(a, b Session) int {
		if a.Waiting() != b.Waiting() {
			if a.Waiting() {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}

// NoPane is why nothing may be typed into a session that runs somewhere else.
const NoPane = "it is not in a pane here"

// Counts gives the record of a pane that says what the program with this number does, from those that the program has. It
// is not certain if that cannot be told.
func (p Pane) Counts(pid int) (own []Record, r Record, certain bool) {
	for _, r := range p.Records {
		if r.PID == pid {
			own = append(own, r)
		}
	}
	r, certain = open(own)
	return own, r, certain
}

func place(s *Session, panes []Pane, can Abilities) {
	s.placed, s.Pane, s.NoTyping, s.Now, s.Agents = true, "", "", "", 0
	var at []Pane
	for _, p := range panes {
		if s.PID > 0 && slices.Contains(p.PIDs, s.PID) {
			at = append(at, p)
		}
	}
	if len(at) != 1 {
		s.NoTyping = "its pane is not certain"
		if len(at) == 0 && len(panes) > 0 {
			s.NoTyping = NoPane
		}
		return
	}
	s.Pane = at[0].ID
	if why := can.Why(Status); why != "" {
		s.NoTyping = why
		return
	}
	if at[0].Err != nil {
		s.NoTyping = "its state could not be read"
		return
	}
	state := Unknown
	own, r, ok := at[0].Counts(s.PID)
	if ok {
		state = r.State
	}
	if s.State == Working {
		for _, r := range own {
			switch {
			case r.State != Working:
			case r.Part == "":
				s.Now = r.Msg
			case slices.Contains(s.Helpers, r.Part): // the others are commands in the background
				s.Agents++
			}
		}
	}
	switch {
	case state == Unknown:
		s.NoTyping = "its state is not known yet"
	case state != s.State:
		s.State, s.NoTyping = state, "its state just changed"
	default:
		s.NoTyping = can.Why(Send)
	}
}

// strings that a terminal would act on: OSC, DCS, APC, PM and SOS up to their end, then CSI, then the rest.
var control = regexp.MustCompile(`\x1b[\]PX^_][^\x07\x1b]*(?:\x07|\x1b\\)?|\x1b\[[0-?]*[ -/]*[@-~]?|\x1b[ -/]*[0-~]?`)

var spaces = strings.NewReplacer("\r\n", "\n", "\t", "    ") // made once, because every text on the screen goes through it

// Clean takes everything out of a text from outside that a terminal would act on. Only line ends stay.
func Clean(s string) string {
	if isPlain(s) {
		return s
	}
	s = strings.ToValidUTF8(s, "\ufffd")
	if strings.IndexByte(s, 0x1b) >= 0 { // each of them begins with it, and most texts have none: they are cleaned at every drawing
		s = control.ReplaceAllString(s, "")
	}
	s = spaces.Replace(s)
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r < 0x20, r >= 0x7f && r <= 0x9f, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, s)
}

// isPlain says whether a text has only letters, digits and signs of ASCII, and line ends. Most texts are like that, and
// there is nothing to take out of them.
func isPlain(s string) bool {
	for i := range len(s) {
		if c := s[i]; (c < ' ' || c > '~') && c != '\n' {
			return false
		}
	}
	return true
}
