package app

import (
	"context"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

// brought is what releases of Lens say about themselves, as far as it could be read. What is missing is left out: nothing on
// the screen says so, and an update works without it.
type brought struct {
	out  told  // of the newer release
	here told  // of the update that started this Lens
	came bool  // Home still says that there was one
	page *page // that the user reads, in the place of Home, or nil
}

// told is what is new up to a version.
type told struct {
	version string // that was asked for last
	list    []core.News
	known   bool // it was read, also if there is nothing in it
	asking  bool
	next    time.Time // when to ask again if it is not known
	note    func()    // writes down how the last read ended
}

// learn reads what is new, for each of the two that Home tells about. It downloads no program.
func (l *loop) learn() {
	if l.News == nil || !l.home || l.update.doing != "" {
		return
	}
	l.askNews(&l.brought.out, "", l.view.Picture.Update.Value.Version)
	if l.brought.came {
		l.askNews(&l.brought.here, l.Came.From, l.Came.Version)
	}
}

// askNews asks once for each version, and again after a while if that failed.
func (l *loop) askNews(t *told, from, to string) {
	if to == "" || t.asking || t.version == to && (t.known || time.Now().Before(t.next)) {
		return
	}
	*t = told{version: to, asking: true}
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		list, err := l.News(ctx, from, to)
		return func() {
			t.asking, t.next = false, time.Now().Add(renewer)
			t.note = func() { l.learned(to, list, err) }
			t.note()
			l.calmly(func() {
				if t.version == to { // and not another one that is asked for by now
					t.list, t.known = list, err == nil
				}
			})
		}
	})
}

// noteNews writes down what was read before the log began. The notes can be there before the terminal says how large the
// pane is, and the log begins with that.
func (l *loop) noteNews() {
	for _, t := range []*told{&l.brought.out, &l.brought.here} {
		if t.note != nil {
			t.note()
		}
	}
}

// upTo is what is known up to a version.
func (t told) upTo(version string) []core.News {
	if t.version != version {
		return nil
	}
	return t.list
}

// headline is what the release itself is about, or "" if that is not known.
func headline(list []core.News, version string) string {
	for _, r := range list {
		if r.Version == version {
			return r.Headline
		}
	}
	return ""
}

// readNews opens what the update brought. Whoever opens it has seen that there was one.
func (l *loop) readNews() {
	list := l.brought.here.upTo(l.Came.Version)
	if !l.brought.came || len(list) == 0 {
		return
	}
	l.leave()
	l.brought.came = false
	l.brought.page = &page{news: &screen.News{Version: l.Came.Version, This: l.Came.Was, Releases: list}}
}

// chooses opens what the release brings, after the first tap on its tile. Without notes the tile itself says what the second
// tap does. If they come later, it stays so, because the user reads it already.
func (l *loop) chooses(u core.Update) {
	if list := l.brought.out.upTo(u.Version); len(list) > 0 {
		l.brought.page = &page{news: &screen.News{Version: u.Version, This: u.This, Install: true, Releases: list}}
	}
}

// showNews tells the screen what is known. The page with the button is open only as long as the first tap counts.
func (l *loop) showNews() {
	v := &l.view
	if p := l.brought.page; p != nil && p.news.Install && p.news.Version != l.update.chosen {
		l.brought.page = nil
	}
	v.News, v.Came = nil, nil
	if p := l.brought.page; p != nil {
		v.News = p.news
	}
	if l.brought.came {
		list := l.brought.here.upTo(l.Came.Version)
		v.Came = &screen.Came{Version: l.Came.Version, Headline: headline(list, l.Came.Version), News: len(list) > 0}
	}
}
