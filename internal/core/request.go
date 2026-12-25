package core

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// Request is what a command wants from the Lens that runs: to show something, to ask something, to start again, or to make room for another start.
type Request struct {
	Pane    string   `json:"pane,omitempty"` // it came from, by what it is called inside: Pane.Inside
	Show    string   `json:"show,omitempty"` // a path in full
	Title   string   `json:"title,omitempty"`
	Ask     string   `json:"ask,omitempty"`
	Options []Option `json:"options,omitempty"`
	Reload  bool     `json:"reload,omitempty"` // with the version that is installed now
	Start   bool     `json:"start,omitempty"`  // another Lens was started: end, unless this one is in a pane
}

// Elsewhere is why another start is refused: a Lens is there already.
type Elsewhere struct {
	Pane  PaneID // it is in, or empty if that is not known
	Label string // of the session of the terminal that this pane is in
}

func (e Elsewhere) Error() string {
	if e.Label == "" {
		return "a Lens pane is already running"
	}
	return fmt.Sprintf("a Lens pane is already running in “%s”", e.Label)
}

// Option is one answer to choose.
type Option struct {
	Text    string `json:"text"`
	Picture string `json:"picture,omitempty"` // a path in full
}

// Wrong says what does not fit, or gives nil.
func (r Request) Wrong() error {
	switch {
	case r.Reload != r.Start && r.Show == "" && r.Ask == "":
		return nil
	case r.Reload || r.Start || (r.Show == "") == (r.Ask == ""):
		return errors.New("ask for one thing: show, ask or reload")
	case r.Show != "" && !filepath.IsAbs(r.Show):
		return errors.New("the path is not whole")
	case r.Ask != "" && len(r.Options) < 2:
		return errors.New("a question needs at least two options")
	}
	for i, o := range r.Options {
		if o.Name() == "" {
			return fmt.Errorf("option %d is empty", i+1)
		}
		if o.Picture != "" && !filepath.IsAbs(o.Picture) {
			return fmt.Errorf("the path of option %d is not whole", i+1)
		}
	}
	return nil
}

// Name is what stands on the button, on one line. A picture goes by the name of its file.
func (o Option) Name() string {
	name := o.Text
	if o.Picture != "" {
		name = filepath.Base(o.Picture)
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	return strings.Join(strings.Fields(Readable(name)), " ")
}

// Answer is what is typed for an option, from 0.
func (r Request) Answer(i int) string { return fmt.Sprintf("%d. %s", i+1, r.Options[i].Name()) }
