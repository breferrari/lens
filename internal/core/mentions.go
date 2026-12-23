package core

import (
	"errors"
	"fmt"
	"slices"
)

// Mention is something that another pane names and that is there.
type Mention struct {
	Text string // as it was written, for the button
	Ref  Ref
}

// Beside gives the panes that are read for what they name: those in the terminal's session that Lens is in, or in the
// one that watch names. Those in the window of Lens come first. Lens itself is not among them.
func Beside(panes []Pane, own PaneID, watch string) ([]Pane, error) {
	group, err := GroupOf(panes, own, watch)
	if err != nil {
		return nil, err
	}
	window := ""
	if o := slices.IndexFunc(panes, func(p Pane) bool { return p.ID == own }); o >= 0 {
		window = panes[o].Window
	}
	var near, far []Pane
	for _, p := range panes {
		switch {
		case p.Group != group || p.ID == own:
		case p.Window == window:
			near = append(near, p)
		default:
			far = append(far, p)
		}
	}
	return append(near, far...), nil
}

// GroupOf is the terminal's session that Lens is in, or the one that watch names.
func GroupOf(panes []Pane, own PaneID, watch string) (string, error) {
	is := func(p Pane) bool { return p.ID == own }
	if watch != "" {
		is = func(p Pane) bool { return p.Group == watch || p.Label == watch }
	}
	i := slices.IndexFunc(panes, is)
	switch {
	case watch != "" && i < 0:
		return "", fmt.Errorf("LENS_WATCH: no session %s", Readable(watch))
	case i < 0 || own == "" && watch == "":
		return "", errors.New("the pane of Lens is not certain")
	}
	return panes[i].Group, nil
}
