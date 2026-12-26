package screen

import "github.com/breferrari/lens/internal/core"

var newer = bit{"▲ ", Style{FG: lilac}}

func outNow(u core.Update) string { return "Lens " + u.Version + " is out" }

// updateFailure says that nobody knows whether there is a newer release, or nothing.
func updateFailure(p core.Picture) string {
	if p.Update.Err == nil {
		return ""
	}
	return "Releases not read" + since(p.Update.At) + ": " + p.Update.Err.Error()
}

// updateDo is what a tap on the update is for, or nothing if Lens cannot install it. While one is on its way a tap still gets
// an answer.
func (v View) updateDo() Action {
	u := v.Picture.Update.Value
	switch {
	case !v.Update.Can:
		return Action{}
	case v.updateChosen():
		return Action{Kind: InstallUpdate, Version: u.Version}
	}
	return Action{Kind: ChooseUpdate, Version: u.Version}
}

// updateChosen says whether the next tap installs the release that is shown.
func (v View) updateChosen() bool {
	return v.Update.Doing == "" && v.Update.Chosen != "" && v.Update.Chosen == v.Picture.Update.Value.Version
}

func installs(u core.Update) string { return "Install " + u.Version }

// replaces is what the second tap does, in words.
func replaces(u core.Update) string {
	return "It replaces this one (" + u.This + "), and Lens starts again in this pane. The old one is kept beside it."
}

// update has the release that is newer than this Lens. The first tap says what a second one does. If Lens cannot install it,
// the card is an outline without a button.
func (s *sheet) update() {
	u, failed := s.v.Picture.Update.Value, updateFailure(s.v.Picture)
	var wrong []string
	if failed != "" {
		wrong = append(wrong, failed)
	}
	if why := s.v.Update.Why; u.Version == "" && why != "" { // that release is gone, and how to go back still matters
		wrong = append(wrong, why)
	}
	if u.Version == "" && len(wrong) == 0 && s.v.Came == nil {
		return
	}
	s.heading("UPDATE", 0, "")
	s.warnings(wrong)
	if u.Version != "" {
		s.panels([]panel{s.updateCard(u)}, 1)
	}
	s.came()
	s.gap()
}

func (s *sheet) updateCard(u core.Update) panel {
	const indent = "  " // as wide as the sign
	is := s.v.Update
	out := panel{edge: rules, side: lilac, do: s.v.updateDo(), lines: headed(newer, outNow(u), is.Headline, s.inside(1))}
	say := func(text string, st Style) {
		for _, l := range wrap(oneLine(text), s.inside(1)-len(indent)) {
			out.lines = append(out.lines, left(bit{indent + l, st}))
		}
	}
	this := left(bit{indent + "this one: " + u.This, soft})
	switch {
	case is.Doing != "":
		out.edge = calm
		say(s.v.busy(is.Doing), Style{FG: calm})
	case s.v.updateChosen():
		out.edge = lilac
		out.lines = []ends{left(newer, bit{"Install Lens " + u.Version + "?", strong})} // also where the button is below the edge of the pane
		say(replaces(u), normal)
		this = ends{right: []bit{pill(clip(installs(u), s.inside(1)-2), ink, good)}}
	default:
		if is.Why != "" {
			say(is.Why, Style{FG: bad})
		}
		if is.Can {
			this.right = []bit{tinted("update ›", lilac)}
		}
	}
	out.lines = append(out.lines, this)
	return out
}

// shortUpdate is the same in a low pane: a row to tap, and below it only what has to be read.
func (s *sheet) shortUpdate(button func(line, Action)) {
	u, is := s.v.Picture.Update.Value, s.v.Update
	name, more := newer.text+outNow(u)+behindName(is.Headline), bit{is.Why, Style{FG: bad}}
	switch {
	case u.Version == "":
		name = ""
	case !is.Can:
		s.line(1, left(newer, bit{outNow(u), strong}, bit{behindName(is.Headline), normal}))
		return
	case is.Doing != "":
		name, more.text = s.v.busy(is.Doing), ""
	case s.v.updateChosen():
		name, more = newer.text+installs(u), bit{replaces(u), normal}
	}
	if name != "" {
		button(line{name, Style{Bold: true, FG: lilac}}, s.v.updateDo())
	}
	if more.text == "" {
		return
	}
	for _, l := range wrap(oneLine(more.text), s.W-4) {
		s.line(2, left(bit{l, more.Style}))
	}
}
