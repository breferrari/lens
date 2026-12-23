package core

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
}

// Record is the one record that held during the whole look. Without exactly one, nothing about the pane is certain.
func (s Seen) Record() (Record, bool) {
	if len(s.Before) != 1 || len(s.After) != 1 || s.Before[0] != s.After[0] || s.Before[0].ID == "" {
		return Record{}, false
	}
	return s.Before[0], true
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

// Input is what gets typed.
type Input struct {
	Text  string
	Enter bool // press Enter after it
}

// Prompt is what a session asks. It has answers, or the reason it cannot be answered here, never both.
type Prompt struct {
	Seen    Seen
	Part    Part
	Request string // everything the user has to read before answering
	Answers []Answer
	ByHand  []string // rows that are no answers here, only a way to the pane: free text, or a permission whose rule is not known
	Refusal string
}

// Answer is one choice.
type Answer struct {
	Key, Text, More string
	Lasting         bool   // grants more than this one request
	Rule            string // for a lasting one: all that it grants, with the name of the tool, folder or site. A line break is where the pane broke a name
}

// Box is the message box of a session.
type Box struct {
	State BoxState
	Part  Part
}

// BoxState says what is in a message box. The zero value is "cannot tell", and only an empty box may be typed into.
type BoxState int

const (
	BoxUnclear BoxState = iota
	BoxEmpty
	BoxDraft
)
