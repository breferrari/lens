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

// update has the release that is newer than this Lens. It is an outline without a button, because nothing can be done with it
// here.
func (s *sheet) update() {
	u, failed := s.v.Picture.Update.Value, updateFailure(s.v.Picture)
	if u.Version == "" && failed == "" {
		return
	}
	s.heading("UPDATE", 0, "")
	if failed != "" {
		s.warnings([]string{failed})
	}
	if u.Version != "" {
		s.panels([]panel{{edge: rules, side: lilac, lines: []ends{
			left(newer, bit{outNow(u), strong}),
			left(bit{"  this one: " + u.This, soft}),
		}}}, 1)
	}
	s.gap()
}
