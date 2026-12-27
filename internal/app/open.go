package app

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/screen"
)

const (
	patience = 15 * time.Second // with something that opens
	offered  = 6                // pages that Home offers to open again
	around   = 10               // pages on each side of the open one that are kept in memory
)

// page is something that was opened. It lives as long as the user can come back to it.
type page struct {
	number  int
	asked   string // the page of a dialog that it showed last
	title   string
	session string         // or
	doc     *core.Document // which is nil once it is far away
	facts   facts          // but not these
	opened  time.Time      // by the user, the last time
	ref     core.Ref
	failed  string // why it could not be read again
	fresh   bool   // not drawn yet
	read    time.Time
	name    string      // what whoever showed it calls it, in place of its title
	ask     *screen.Ask // or a question of an agent
	scroll  int
	above   int  // what the screen said with it
	column  int  // of a board, or -1 until it is shown
	files   bool // it shows all files of a pull request

	news *screen.News // instead of all that, what releases bring
}

// facts is what Home says about a page that was open.
type facts struct {
	kind, sub string
	merged    bool
}

// holds puts a document on the page.
func (p *page) holds(d core.Document) {
	p.ref, p.doc, p.facts = d.Ref, &d, facts{kind: kindOf(d), sub: d.Sub, merged: d.Paper != nil && d.Paper.State == "MERGED"}
	if d.Ref.Kind == core.RefCommit && len(d.Text) > 0 { // it begins with its subject
		p.facts.sub = ""
		for _, s := range d.Text[0].Spans {
			p.facts.sub += s.Text
		}
	}
}

// kindOf says what a document is, in a word or two.
func kindOf(d core.Document) string {
	switch {
	case d.Paper != nil:
		return "pull request"
	case d.Ref.Kind == core.RefIssue && len(d.Items) > 0:
		return "number"
	case d.Ref.Kind == core.RefTrees:
		return "worktrees"
	case d.Ref.Kind != core.RefFile && d.Ref.Kind != core.RefPictures:
		return string(d.Ref.Kind)
	case d.Gallery:
		return "gallery"
	case d.Image != nil:
		return "picture"
	case strings.HasSuffix(d.Title, "/"):
		return "folder"
	}
	return "file"
}

// visit is a page in the order the user went. The same page can be in it twice, and is at the same place in both.
type visit struct {
	*page
	entry bool // opened from Home, so Back goes there
}

// opening is what runs beside the loop until something is open. Its number changes when the user goes elsewhere.
type opening struct {
	number int
	stop   context.CancelFunc
	loud   bool // the screen says so
}

// leave gives up what is being opened, and what was chosen: the user goes somewhere else.
func (l *loop) leave() {
	l.arrive()
	l.update.chosen, l.brought.page = "", nil // no answer on its way needs them
	if !l.sending {
		l.chosen, l.which, l.picked = nil, nil, nil
		l.putAway()
	}
}

// arrive ends the opening of something.
func (l *loop) arrive() {
	if l.opening.stop != nil {
		l.opening.stop()
	}
	l.opening = opening{number: l.opening.number + 1}
}

// open adds a page after the one that is open, and forgets those that Next would have gone to.
func (l *loop) open(p *page) {
	l.leave()
	p.opened = l.Now()
	next := 0
	if len(l.pages) > 0 {
		next = l.at + 1
	}
	l.pages = append(l.pages[:next], visit{p, l.home})
	if len(l.pages) > keep {
		l.pages = l.pages[1:]
	}
	l.at, l.home = len(l.pages)-1, false
	l.offer(p)
	l.forget()
	if l.openDialog() != "" {
		l.look() // it may have been turned meanwhile
	}
}

// offer puts a page first on the list that Home has. What the user has not seen yet stays on it.
func (l *loop) offer(p *page) {
	l.earlier = slices.DeleteFunc(l.earlier, func(q *page) bool {
		return q == p || q.ask == nil && p.ask == nil && q.session == p.session && q.ref == p.ref
	})
	l.earlier = slices.Insert(l.earlier, 0, p)
	n := 0
	l.earlier = slices.DeleteFunc(l.earlier, func(q *page) bool {
		n++
		return n > offered && !q.fresh
	})
}

// forget drops what pages far from this one hold. They are read again when the user comes back. A page that is also near
// keeps it.
func (l *loop) forget() {
	near := l.pages[max(0, l.at-around):min(len(l.pages), l.at+around+1)]
	for _, v := range l.pages {
		if !slices.ContainsFunc(near, func(n visit) bool { return n.page == v.page }) {
			v.doc = nil
		}
	}
}

func (l *loop) newPage() *page {
	l.opened++
	return &page{number: l.opened, fresh: true, read: time.Now(), column: -1}
}

func (l *loop) session(id string) *page {
	p := l.newPage()
	p.session, p.title = id, "a session"
	for _, s := range l.view.Picture.Sessions.Value {
		if s.ID == id {
			p.title = s.Name
		}
	}
	return p
}

// again opens a page that Home offered.
func (l *loop) again(number int) {
	for _, p := range l.earlier {
		if p.number == number {
			l.open(p)
			l.refresh()
			return
		}
	}
}

// entry opens one entry of a list, from 0.
func (l *loop) entry(i int) {
	if l.home {
		return
	}
	l.renew()
	if d := l.pages[l.at].doc; d != nil && i < len(d.Items) {
		l.do(screen.Action{Kind: screen.OpenRef, Ref: d.Items[i].Open})
	}
}

// read opens what a text or a list names, and stays here if it cannot.
func (l *loop) read(r core.Ref) {
	if !l.home && r.In == "" && l.pages[l.at].ref.Kind == r.Kind { // a page about one repository means that one
		r.In = l.pages[l.at].ref.In
	}
	l.beside(l.meanings(r), true, func(asked core.Ref, d core.Document, err error) {
		if err != nil {
			l.view.Note = failed(asked, err)
			return
		}
		p := l.newPage()
		p.title = d.Title
		p.holds(d)
		l.noticePage(p)
		switch d.Ref.Kind { // on Home it stands beside sessions with such names
		case core.RefBoard:
			p.title += " board"
		case core.RefTask:
			p.title = d.Task.ID + " " + d.Title
		}
		l.open(p)
		l.view.Note = d.Note
	})
}

// meanings is what a name in a text can mean, in the order to try, as in the prototype: what it looks like, a note by
// that name, and at last words that stand in the notes.
func (l *loop) meanings(r core.Ref) []core.Ref {
	all := []core.Ref{r}
	add := func(k core.RefKind) {
		if k != r.Kind && l.Openers[k] != nil {
			all = append(all, core.Ref{Kind: k, Name: r.Name})
		}
	}
	switch r.Kind {
	case core.RefNote:
		if strings.ContainsAny(r.Name, "/.") {
			add(core.RefFile)
		}
		add(core.RefSearch)
	case core.RefFile, core.RefIssue, core.RefCommit:
		add(core.RefNote)
		add(core.RefSearch)
	}
	return all
}

// refresh reads the open page again, because an agent may have changed it. What it showed stays there until then, and
// also if it cannot be read any more.
func (l *loop) refresh() {
	if l.openDialog() != "" {
		l.look()
	}
	if l.home || l.pages[l.at].session != "" || l.pages[l.at].ask != nil {
		return
	}
	p := l.pages[l.at].page
	p.read = time.Now()
	l.beside([]core.Ref{p.ref}, p.doc == nil, func(_ core.Ref, d core.Document, err error) {
		if err != nil {
			p.failed = "Could not be read again: " + why(err)
			if p.fresh && p.doc == nil {
				p.failed = "Could not be opened: " + why(err)
			}
			return
		}
		if p.name != "" {
			d.Title = p.name
		}
		p.holds(d)
		l.noticePage(p)
		p.failed = ""
		l.recheck()
	})
}

// browse shows the open pull request in the browser. That one is on this computer, wherever Lens is looked at from, so
// the address stands there too.
func (l *loop) browse() {
	if l.home || l.pages[l.at].doc == nil || l.pages[l.at].doc.Paper == nil {
		return
	}
	at := l.pages[l.at].doc.Paper.URL
	if l.Browse == nil {
		l.view.Note = "nothing here can open it: " + at
		return
	}
	if !strings.HasPrefix(at, "https://") { // it comes from GitHub's answer, and could be a path or an option
		l.view.Note = "could not be opened: " + at
		return
	}
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		err := l.Browse(ctx, at)
		return func() {
			if err != nil {
				l.view.Note = "could not be opened: " + why(err) + ". It is at " + at
				return
			}
			l.view.Note = "opened on this computer: " + at
		}
	})
}

// reread keeps the page of an open pull request current: whether it can be merged changes without the user.
func (l *loop) reread() {
	if l.home || l.opening.stop != nil {
		return
	}
	if p := l.pages[l.at]; p.doc != nil && p.doc.Pull != nil && time.Since(p.read) >= repull {
		l.refresh()
	}
}

// beside opens the first of these that is there, without holding up the loop. It tells which one it was, or which one
// could not be looked for. If the user went elsewhere meanwhile, then is not called.
func (l *loop) beside(refs []core.Ref, loud bool, then func(core.Ref, core.Document, error)) {
	l.seek(refs, "", loud, then)
}

// seek is beside with a folder to look in before all others.
func (l *loop) seek(refs []core.Ref, near string, loud bool, then func(core.Ref, core.Document, error)) {
	var turns []func(context.Context) (core.Document, error)
	for _, r := range refs {
		if d, known, err := l.known(r); known {
			then(r, d, err)
			return
		}
		opener, folders := l.Openers[r.Kind], l.folders(r.Kind)
		if opener == nil {
			then(r, core.Document{}, errors.New("nothing here can open it yet"))
			return
		}
		if near != "" {
			folders = slices.Insert(slices.DeleteFunc(folders, func(d string) bool { return d == near }), 0, near)
		}
		turns = append(turns, func(ctx context.Context) (core.Document, error) { return opener.Open(ctx, r, folders) })
	}
	stopped, stop := context.WithCancel(context.Background())
	l.opening.stop, l.opening.loud = stop, loud
	number, nowhere := l.opening.number, l.nowhere()
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, patience)
		defer end()
		defer context.AfterFunc(stopped, end)()
		asked, d, err := refs[0], core.Document{}, error(nil)
		for i, open := range turns {
			if d, err = open(ctx); !errors.Is(err, fs.ErrNotExist) {
				asked = refs[i]
				break
			}
		}
		if i := slices.IndexFunc(refs, func(r core.Ref) bool { return nowhere && byPlace(r) }); i >= 0 && errors.Is(err, fs.ErrNotExist) {
			asked, err = refs[i], errors.New("the terminal did not answer")
		}
		return func() {
			l.calmly(func() {
				if l.opening.number == number {
					l.arrive()
					then(asked, d, err)
				}
			})
		}
	})
}

// known makes the pages that need no look, because Lens has read what they show.
func (l *loop) known(r core.Ref) (d core.Document, known bool, err error) {
	switch r.Kind {
	case core.RefTrees:
		d, err = l.trees(r)
	case core.RefBoard, core.RefTask:
		d, err = l.planned(r)
	default:
		return d, false, nil
	}
	return d, true, err
}

// byPlace says whether a name can only be found where somebody works.
func byPlace(r core.Ref) bool {
	switch r.Kind {
	case core.RefFile:
		return !filepath.IsAbs(r.Name) && !strings.HasPrefix(r.Name, "~/")
	case core.RefIssue:
		return r.In == "" && !strings.Contains(r.Name, "/")
	case core.RefCommit:
		return r.In == ""
	}
	return false
}

func failed(r core.Ref, err error) string {
	if filepath.IsAbs(r.Name) {
		r.Name = filepath.Base(r.Name)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "nothing found for " + r.String()
	}
	switch r.Kind { // without the name, or the reason would not fit
	case core.RefNote:
		return "could not read the notes: " + why(err)
	case core.RefSearch:
		return "could not search the notes: " + why(err)
	}
	return "could not open " + r.String() + ": " + why(err)
}

func why(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "it is gone"
	case errors.Is(err, context.DeadlineExceeded):
		return "it took too long"
	}
	return err.Error()
}

// folders is where a name on this page is looked for. A session means its own folder first. Otherwise it is as in the
// prototype: the panes beside Lens, the others, and then the settings. Beside the file itself comes last. A number or a commit is
// looked for only where somebody works, or every number would be one in the notes too.
func (l *loop) folders(kind core.RefKind) (out []string) {
	add := func(d string) {
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	if !l.home {
		if at := l.pages[l.at].ref; at.Kind == core.RefChanges { // the same file is in every worktree, and this one is meant
			add(at.Name)
		}
		for _, d := range l.homes(l.pages[l.at].ref) {
			add(d)
		}
		for _, s := range l.view.Picture.Sessions.Value {
			if s.ID == l.pages[l.at].session {
				add(s.Folder)
			}
		}
	}
	panes, own := l.places()
	beside, _ := core.Beside(panes, own, l.Watch) // without them the order is that of the terminal
	for _, p := range slices.Concat(beside, panes) {
		if p.ID != own {
			add(p.Folder)
		}
	}
	if kind == core.RefIssue || kind == core.RefCommit {
		return out
	}
	for _, d := range l.Folders {
		add(d)
	}
	if !l.home && l.pages[l.at].ref.Kind == core.RefFile {
		add(filepath.Dir(l.pages[l.at].ref.Name))
	}
	return out
}

// show puts what is open into the view.
func (l *loop) show() {
	v := &l.view
	v.Session, v.Doc, v.Ask, v.Failed, v.Fresh, v.Earlier, v.Looking = "", nil, nil, "", false, nil, l.opening.loud
	if l.home {
		v.Scroll = *l.scroll()
		for _, p := range l.earlier {
			e := screen.Earlier{
				Page: p.number, Title: p.title, Session: p.session, Ref: p.ref, New: p.fresh, Opened: p.opened,
				Kind: p.facts.kind, Sub: p.facts.sub, Merged: p.facts.merged,
			}
			if p.ask != nil {
				s, _ := l.from(p.ask.Request.Pane)
				e.Asked, e.Waits, e.Who = true, p.ask.Answered == "", s.Name
			}
			v.Earlier = append(v.Earlier, e)
		}
		return
	}
	l.renew()
	p := l.pages[l.at]
	if p.ask != nil {
		s, _ := l.from(p.ask.Request.Pane)
		p.ask.Who = s.Name
	}
	v.Said = l.markup(p.session)
	if q := v.Picture.Prompts[p.session]; q.At > 0 && q.Page() != p.asked { // another question is read from its beginning
		p.scroll, p.asked = 0, q.Page()
	}
	v.Session, v.Scroll, v.Doc, v.Ask, v.Failed, v.Fresh = p.session, p.scroll, p.doc, p.ask, p.failed, p.fresh
	v.AllFiles, v.Above = p.files, p.above
	if p.ask == nil && p.session == "" && p.doc == nil {
		v.Doc = &core.Document{Title: p.title}
	}
}

// said is the last text of a session and how it is drawn.
type said struct {
	text string
	list []core.Paragraph
}

// markup draws what a session said, once for each text.
func (l *loop) markup(id string) []core.Paragraph {
	s, _ := l.view.Picture.Session(id)
	if l.Markdown == nil || s.Last == "" {
		return nil
	}
	if l.said.text != s.Last {
		l.said = said{s.Last, l.Markdown(s.Last)}
	}
	return l.said.list
}

// shown keeps where the page really is, once it was drawn.
func (l *loop) shown(scroll, above int) {
	if l.home {
		*l.scroll() = scroll
	} else if p := l.pages[l.at]; p.session != "" || p.doc != nil || p.ask != nil {
		p.scroll, p.above, p.fresh = scroll, above, false
	}
}
