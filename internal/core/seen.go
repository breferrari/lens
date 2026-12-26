package core

import (
	"slices"
	"strconv"
	"strings"
)

// The types that a terminal, an agent and the screens share when something is asked or typed.

// Line is one line of a pane.
type Line struct {
	Text string // without codes, safe to show
	Raw  string // as the terminal gave it: to compare, and to read its colours. Never shown and never written anywhere
}

// Seen is one look at a pane. The screen was read between the two records, so it belongs to them if they are the same.
type Seen struct {
	Pane          PaneID
	Before, After []Record
	Lines         []Line
	Above         int  // how many of the Lines, the first ones, are in the scrollback and not visible
	Cursor        Cell // its row counts from the first of the Lines. Zero if the terminal did not tell
}

// Cell is a place on the screen, counted from 1.
type Cell struct{ Row, Col int }

// Record is the one record that held during the whole look, by the rule of open. Without it, nothing about the
// pane is certain.
func (s Seen) Record() (Record, bool) {
	before, one := open(s.Before)
	after, still := open(s.After)
	if !one || !still || before != after || before.ID == "" {
		return Record{}, false
	}
	return before, true
}

// Quiet is the record of a session that asks nothing, before and after the look. The record of one that works changes
// with each step it takes, so it need not be the same one.
func (s Seen) Quiet() (Record, bool) {
	before, one := open(s.Before)
	after, still := open(s.After)
	if !one || !still || before.PID != after.PID || !before.calm() || !after.calm() {
		return Record{}, false
	}
	return after, true
}

func (r Record) calm() bool { return r.ID != "" && (r.State == Working || r.State == AtRest) }

// open finds the record that counts. A session whose subagent asks reports that it asks and that it works, so one
// that asks counts whatever is beside it. If none asks, it is the session's own, and there may be only one. While
// anything of it still works, a subagent or a command in the background, the session does too.
func open(all []Record) (Record, bool) {
	var asking []Record
	for _, r := range all {
		if r.State == Asking {
			asking = append(asking, r)
		}
	}
	if len(asking) > 0 {
		if len(asking) != 1 {
			return Record{}, false
		}
		return asking[0], true
	}
	var own []Record
	works := false
	for _, r := range all {
		if r.Part == "" {
			own = append(own, r)
		}
		works = works || r.State == Working
	}
	if len(own) != 1 {
		return Record{}, false
	}
	if works && own[0].State == AtRest {
		own[0].State = Working
	}
	return own[0], true
}

// Part is the lines of a Seen that must still be the same when something is typed: From is in it, To is not.
// The zero Part is nothing, and nothing may be typed for it.
type Part struct{ From, To int }

// Of gives the lines, or false if they are not all there.
func (p Part) Of(s Seen) ([]Line, bool) {
	if p.From < 0 || p.From >= p.To || p.To > len(s.Lines) {
		return nil, false
	}
	return s.Lines[p.From:p.To], true
}

// Enter is the Key of an answer that is chosen with Enter, and not with a text.
const Enter = "enter"

// Press is a key that is no text. There are only these, so nothing from outside can become one.
type Press string

const (
	Left  Press = "left"
	Right Press = "right"
)

// Input is what gets typed.
type Input struct {
	Text  string
	Enter bool  // press Enter after it
	Press Press // in place of both

	At  int    // the place of the question in a dialog that asks several. All have one record, so the screen is read again last
	Ask string // for the log only: what it asks

	// Shows is for a message box and a Blank, "" for a key. Then the cursor must still be where it was, and before Enter exactly
	// this must stand between the first and the last line of the Part, leaving out white space.
	Shows string

	// Working is for a message to a session that works. Then its record may have changed, but at both checks nothing may
	// be asked, and it must be known what the session does.
	Working bool
}

// Outcome is what became of an Input. The zero value is the careful one: a result nobody set never looks harmless.
type Outcome int

const (
	Unclear Outcome = iota // it may have arrived, or a part of it. The error says why that is not known
	Sent                   // typed, all of it, once
	Changed                // nothing was typed: the pane no longer has what was seen
	Failed                 // nothing was typed: it could not be checked, or may not be typed. The error says why
)

func (o Outcome) String() string {
	switch o {
	case Sent:
		return "sent"
	case Changed:
		return "changed"
	case Failed:
		return "failed"
	}
	return "unclear"
}

// Prompt is what a session asks. It has answers, or the reason it cannot be answered here, never both.
type Prompt struct {
	Seen    Seen
	Part    Part
	Short   string // what is asked, in one line. Only to be shown
	Request string // everything the user has to read before answering
	Answers []Answer
	ByHand  []string // rows that are no answers here, only a way to the pane: free text, or a permission whose rule is not known
	Refusal string
	Above   int   // so many lines above the visible ones belong to it too. Look again with them
	Blank   Blank // the row for the user's own words. A refused prompt has it too if the cursor is there already

	// These are for a dialog that asks several questions, one on each page. A page that is refused has them too if they
	// are certain.
	Steps  []Step   // its questions, in their order. nil for everything else
	At     int      // the page that is open, from 1. After the last question comes the page that submits
	Many   bool     // the question that is open takes several answers. Those that are Given are ticked
	Own    string   // the answer that it has, if that is the user's own words
	Review []string // on the last page, the answer to each question as the dialog shows it, or "" for one without
	Notes  []string // beside each of the Review, own words that this answer replaced and that are sent with it, or ""
	Moves  bool     // a key can go to the page beside it. Then there is a Part, also if the question is refused

	Ends []bool // the dialogs of that sort that are over and still on screen, the newest last: whether they were answered
}

// Step is one question of a dialog that asks several.
type Step struct {
	Title    string
	Answered bool
}

// Last says whether the page is the one that submits.
func (p Prompt) Last() bool { return p.At > 0 && p.At == len(p.Steps)+1 }

// Unanswered is the titles of the questions without an answer.
func (p Prompt) Unanswered() (titles []string) {
	for _, s := range p.Steps {
		if !s.Answered {
			titles = append(titles, s.Title)
		}
	}
	return titles
}

// Page is what a tap belongs to: the ID, which is the same for all questions of a dialog, with the place of the one that
// is open.
func (p Prompt) Page() string {
	id := p.ID()
	if id == "" || p.At == 0 {
		return id
	}
	return id + pageSign + strconv.Itoa(p.At)
}

const pageSign = "#"

// PageOf takes a Page apart. The place is 0 if it is not that of a dialog.
func PageOf(page string) (id string, at int) {
	id, n, found := strings.Cut(page, pageSign)
	if at, err := strconv.Atoi(n); found && err == nil {
		return id, at
	}
	return page, 0
}

// ID changes each time something is asked. It is empty if it is not certain what was open.
func (p Prompt) ID() string {
	r, _ := p.Seen.Record()
	return r.ID
}

// Same says whether a later look found the same question with the same answers, on the same page.
func (p Prompt) Same(q Prompt) bool {
	return p.ID() != "" && p.Page() == q.Page() && p.Request == q.Request && p.Refusal == q.Refusal && slices.Equal(p.Answers, q.Answers) &&
		slices.Equal(p.Steps, q.Steps) && p.Many == q.Many && p.Own == q.Own && p.Moves == q.Moves && slices.Equal(p.Review, q.Review) && slices.Equal(p.Notes, q.Notes)
}

// Blank is the empty row of a question in which the user can write an answer of their own. Without a Name there is none.
type Blank struct {
	Name, Key     string // how it is called, and the key that moves the cursor there
	Ready         bool   // the cursor is there, so what is typed becomes the answer
	Part          Part   // the whole question
	Before, After string // what stands around the words between the first and the last line of the Part, without white space
}

// Same says whether it belongs to the same question, wherever the cursor is.
func (b Blank) Same(c Blank) bool {
	return b.Name != "" && b.Name == c.Name && b.Key == c.Key && b.Before == c.Before
}

// Answer is one choice.
type Answer struct {
	Key, Text, More string
	Lasting         bool   // grants more than this one request
	Rule            string // for a lasting one: all that it grants, with the name of the tool, folder or site
	Given           bool   // the question has this answer already. In a dialog that asks several, it can be changed until the submit
}

// Box is the message box of a session.
type Box struct {
	State BoxState
	Part  Part   // the line above it, its row, and the line below
	Sign  string // what stands before the text in it
}

// BoxState says what is in a message box. The zero value is "cannot tell", and only an empty box may be typed into.
type BoxState int

const (
	BoxUnclear BoxState = iota
	BoxEmpty
	BoxDraft
)
