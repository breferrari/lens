package app

import (
	"context"
	"regexp"
	"strings"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// updating is an update of Lens, from the first tap on its tile to the restart.
type updating struct {
	chosen  string // the version that the first tap marked
	version string // the one that is on its way
	doing   string // what goes on, in words, or ""
	why     string // why the last one did not work
	back    string // how to go back, once it is installed
	stays   string // what the tile said before, about a version that is installed and cannot start
}

const (
	underWay     = "an update is on its way already"
	installedBut = " is installed, but it " // after a version that cannot start or take over
)

// updates says whether an update goes on, and tells the user.
func (l *loop) updates() bool {
	if l.update.doing == "" {
		return false
	}
	l.view.Note = underWay
	return true
}

// chooseUpdate is the first tap. It only says what the second one does.
func (l *loop) chooseUpdate(version string) {
	if !l.updates() && version == l.view.Picture.Update.Value.Version {
		l.update.chosen = version
		l.chooses(l.view.Picture.Update.Value)
	}
}

// installUpdate is the second tap. What it was drawn for has to be what is marked.
func (l *loop) installUpdate(version string) {
	u := l.view.Picture.Update.Value
	switch {
	case l.updates() || version != l.update.chosen || version != u.Version:
		return
	case l.trying || l.reload:
		l.view.Note = "Lens is about to restart, so nothing was installed"
		return
	}
	l.update = updating{version: version, doing: "downloading and checking " + version + "…", stays: l.update.why}
	l.start(func(ctx context.Context) func() {
		r, err := l.Install(ctx, u)
		return func() { l.calmly(func() { l.installed(u, r, err) }) }
	})
}

// installed goes on with the restart that "lens reload" has too, which tries the new version first.
func (l *loop) installed(u core.Update, r core.Installed, err error) {
	l.updated(u, err)
	switch stays := l.update.stays; {
	case err != nil && strings.HasPrefix(stays, u.Version+installedBut):
		l.update = updating{}
		l.failed(stays) // it is on disk as before, and so is the way back
		return
	case err != nil:
		l.update = updating{}
		l.failed("The update did not work: " + err.Error())
		return
	}
	l.update = updating{version: u.Version, doing: "trying " + u.Version + "…", back: "To go back, run: mv " + quoted(r.Old) + " " + quoted(r.Program)}
	l.restart()
}

// failed says what became of an update. The tile keeps it, and on another page it stands above the bar.
func (l *loop) failed(why string) {
	l.update.why, l.view.Note = why, ""
	if !l.home {
		l.view.Note = why
	}
}

// forgetsUpdate drops the mark when the release that the user read about is gone, or another one came in its place.
func (l *loop) forgetsUpdate() {
	switch now := l.view.Picture.Update.Value.Version; {
	case l.update.chosen == "" || l.update.chosen == now:
		return
	case now == "":
		l.view.Note = "that release is no longer there"
	default:
		l.view.Note = "a newer release came, look again"
	}
	l.update.chosen = ""
}

// showUpdate tells the screen how far it is.
func (l *loop) showUpdate() screen.Updating {
	version := l.view.Picture.Update.Value.Version
	return screen.Updating{
		Can: l.Install != nil && l.Try != nil, Chosen: l.update.chosen, Doing: l.update.doing, Why: l.update.why,
		Headline: headline(l.brought.out.upTo(version), version),
	}
}

var simple = regexp.MustCompile(`^[\w./@%+-]+$`)

// quoted is a path as a shell takes it.
func quoted(path string) string {
	if simple.MatchString(path) {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}
