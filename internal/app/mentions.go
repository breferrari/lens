package app

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
)

const (
	reread  = 20 * time.Second // between looks at what the other panes mention
	comeTo  = 5 * time.Second  // the same, when the user comes back to Home
	longest = 9                // letters of a hash on a button
	soon    = 2 * reread       // after a look, what is new at the next one was named just now
)

// Known tells whether something that a pane names is there. What is nil finds nothing.
type Known struct {
	File    func(ctx context.Context, name string, folders []string) (string, error) // its whole path
	Commits func(ctx context.Context, hashes, folders []string) (map[string]core.Commit, error)
	Project func(name string) bool                  // a folder with one of the user's repositories
	Notes   func(context.Context) ([]string, error) // the names of all notes
}

// mentions is when the other panes were read, and what was in each.
type mentions struct {
	at      time.Time
	runs    bool
	away    bool // the user was not on Home since
	of      map[core.PaneID][]core.Mention
	seen    map[core.PaneID]sight
	titled  bool // the names of the notes were read
	commits asked
}

// sight is when a pane was read, and since when each name stands in it, as it is written there. A time is zero if the
// name can have been there long before.
type sight struct {
	at    time.Time
	since map[core.Ref]time.Time
}

// asked is what git said, to ask it only when there is something new.
type asked struct {
	what string
	in   map[string]core.Commit
}

// mentioned reads what the other panes name, while Home can be seen.
func (l *loop) mentioned() {
	m, wait := &l.named, reread
	if !l.home {
		m.away = true
		return
	}
	if m.away {
		wait = comeTo
	}
	if m.runs || !l.found.asked || !m.at.IsZero() && time.Since(m.at) < wait {
		return
	}
	beside, err := core.Beside(l.found.Panes, l.view.Picture.Own, l.Watch)
	if l.found.NoPanes != nil {
		err = l.found.NoPanes
	}
	if err != nil {
		l.view.Picture.Mentions.Set(nil, err, l.Now())
		return
	}
	m.runs, m.away, m.at = true, false, time.Now()
	last, now := *m, l.Now()
	known := core.Picture{Repos: slices.Clone(l.view.Picture.Repos)}
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, 2*patience)
		defer end()
		now, err := l.readMentions(ctx, beside, last, known, now)
		if err != nil {
			err = errors.New(why(err))
		}
		return func() {
			m.runs = false
			l.calmly(func() {
				p := &l.view.Picture.Mentions
				if now.of == nil { // nothing could be read
					p.Set(nil, err, l.Now())
					return
				}
				m.of, m.seen, m.titled, m.commits = now.of, now.seen, now.titled, now.commits
				p.Value, p.Err = nil, err
				for _, b := range beside {
					p.Value = append(p.Value, now.of[b.ID]...)
				}
				if err == nil { // or some could not be read, and show what they named before
					p.At = l.Now()
				}
			})
			l.numbers(func(core.Repo) bool { return false })
		}
	})
}

// spot is a mention and where it stands in the text of its pane.
type spot struct {
	core.Mention
	at  int
	raw core.Ref // as it is written
}

// readMentions touches nothing of the loop but what never changes.
func (l *loop) readMentions(ctx context.Context, beside []core.Pane, last mentions, known core.Picture, at time.Time) (now mentions, err error) {
	var ids []core.PaneID
	for _, p := range beside {
		ids = append(ids, p.ID)
	}
	texts, err := l.Terminal.Read(ctx, ids)
	if err != nil {
		return now, err
	}
	var failed error
	var names []string
	if l.Known.Notes != nil {
		if names, err = l.Known.Notes(ctx); err != nil {
			failed = errors.New("the notes: " + why(err))
		}
	}
	titles := newTitles(names)
	now.titled = failed == nil

	now.of, now.seen = map[core.PaneID][]core.Mention{}, map[core.PaneID]sight{}
	found, hashes := make([][]spot, len(beside)), []string(nil)
	for i, t := range texts {
		switch {
		case errors.Is(t.Err, core.ErrGone): // it names nothing any more
		case t.Err != nil:
			failed = cmp.Or(failed, t.Err)
			now.of[beside[i].ID], now.seen[beside[i].ID] = last.of[beside[i].ID], last.seen[beside[i].ID]
		default:
			look := finder{loop: l, folder: beside[i].Folder, places: where(beside, i, l.Folders), notes: titles, repos: known, raw: map[core.Ref]bool{}}
			found[i] = look.find(ctx, t.Text)
			now.seen[beside[i].ID] = last.seen[beside[i].ID].next(look.raw, at, last.titled)
		}
		for _, s := range found[i] {
			if s.Ref.Kind == core.RefCommit && !slices.Contains(hashes, s.Ref.Name) {
				hashes = append(hashes, s.Ref.Name)
			}
		}
	}

	folders := where(beside, 0, nil)
	slices.Sort(hashes)
	now.commits = last.commits
	if what := strings.Join(slices.Concat(hashes, []string{""}, folders), "\n"); l.Known.Commits != nil && len(hashes) > 0 && what != last.commits.what {
		in, err := l.Known.Commits(ctx, hashes, folders)
		now.commits = asked{what, in}
		if err != nil {
			failed, now.commits.what = cmp.Or(failed, err), "" // ask again
		}
	}
	for i, p := range beside {
		if texts[i].Err != nil {
			continue
		}
		slices.SortStableFunc(found[i], func(a, b spot) int { return b.at - a.at }) // the newest is at the end
		for _, s := range found[i] {
			if s.Ref.Kind == core.RefCommit {
				in := now.commits.in[s.Ref.Name]
				if len(in.In) == 0 {
					continue
				}
				if s.Ref.In = in.In[0]; slices.Contains(in.In, p.Folder) {
					s.Ref.In = p.Folder
				}
				s.Commit = in
			}
			s.Pane, s.Folder, s.Seen = p.ID, p.Folder, now.seen[p.ID].since[s.raw]
			if !slices.ContainsFunc(now.of[p.ID], func(m core.Mention) bool { return m.Text == s.Text && m.Ref == s.Ref }) {
				now.of[p.ID] = append(now.of[p.ID], s.Mention)
			}
		}
	}
	if ctx.Err() != nil { // what was not found may only have come too late
		return mentions{}, ctx.Err()
	}
	return now, failed
}

// where is the folders to look in for what the pane at i names: its own, and those of the others.
func where(beside []core.Pane, i int, more []string) (out []string) {
	add := func(d string) {
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	if i < len(beside) {
		add(beside[i].Folder)
	}
	for _, p := range beside {
		add(p.Folder)
	}
	for _, d := range more {
		add(d)
	}
	return out
}

var (
	before = regexp.MustCompile(`([\w.-]+) $`)
	dotted = regexp.MustCompile(`\w\.\w`)
)

// next is what is known after another look at the pane. A note can only be recognised if the names of all were read before.
func (s sight) next(names map[core.Ref]bool, at time.Time, titled bool) sight {
	now := sight{at, map[core.Ref]time.Time{}}
	for r := range names {
		t, there := s.since[r]
		if !there && !s.at.IsZero() && at.Sub(s.at) <= soon && (titled || r.Kind != core.RefNote) {
			t = at
		}
		now.since[r] = t
	}
	return now
}

// finder looks for what the text of one pane names.
type finder struct {
	*loop
	folder string   // of the pane
	places []string // to look in
	notes  titles
	repos  core.Picture
	raw    map[core.Ref]bool // every name, also of what is not there
}

// find gives what a text names. Files and notes are there. Whether a commit is, has to be asked for all at once, and
// GitHub is asked about an issue once it is on Home.
func (l finder) find(ctx context.Context, text string) (out []spot) {
	start := 0
	for line := range strings.Lines(text) {
		for _, f := range core.FindRefs(line) {
			l.raw[f.Ref] = true
			m := core.Mention{Text: f.Ref.String(), Ref: f.Ref}
			switch f.Kind {
			case core.RefIssue:
				if strings.HasPrefix(f.Name, "#") {
					if len(f.Name) < 3 { // as in the prototype: "#1" is mostly the first of a few things
						continue
					}
					m.Ref.Name = l.inProject(line, f)
					m.Text = m.Ref.Name
				}
				if strings.HasPrefix(m.Ref.Name, "#") {
					m.Ref.In = l.folder
				}
			case core.RefFile:
				if l.Known.File == nil || !dotted.MatchString(f.Name) {
					continue
				}
				if !l.file(ctx, &m) {
					continue
				}
			case core.RefCommit:
				m.Text = f.Name[:min(longest, len(f.Name))]
			case core.RefNote:
				if !l.notes.has(f.Name) {
					continue
				}
			default:
				continue
			}
			out = append(out, spot{m, start + f.From, f.Ref})
		}
		start += len(line)
	}
	for _, s := range l.notes.in(text) {
		l.raw[s.raw] = true
		out = append(out, s)
	}
	return out
}

// file finds out where a file is, and says whether it is worth a place on Home. One that is not there is, if git says that
// it was deleted, or if the pane's project has the first folder of its path: anything else with a dot in it may be no file
// at all.
func (l finder) file(ctx context.Context, m *core.Mention) bool {
	in := path.Clean(m.Ref.Name) // the folder of the pane, if it is in there
	if path.IsAbs(in) {
		in = strings.TrimPrefix(in, l.folder+"/")
	}
	lost := ""
	if l.folder != "" && !path.IsAbs(in) {
		lost = path.Join(l.folder, in)
	}
	if lost != "" && l.repos.WasDeleted(lost) { // another project can have one by that name, but it is not meant
		if _, err := l.Known.File(ctx, lost, nil); errors.Is(err, fs.ErrNotExist) {
			m.Lost = lost
			return true
		}
	}
	at, err := l.Known.File(ctx, m.Ref.Name, l.places)
	switch {
	case errors.Is(err, core.ErrNoText):
		return false
	case err == nil:
		m.Ref.Name = at
		return !l.passing(at)
	}
	first, _, deep := strings.Cut(in, "/")
	if lost == "" || !deep || first == ".." || first == "~" || path.Ext(in) == ".sock" {
		return false
	}
	if _, err := l.Known.File(ctx, first, []string{l.folder}); err != nil {
		return false
	}
	m.Lost = lost
	return true
}

// passing says whether a path is in a folder for what is thrown away. A folder where somebody works can be in there, and
// then what is in it counts.
func (l finder) passing(at string) bool {
	under := func(dir string) bool { return dir != "" && (at == dir || strings.HasPrefix(at, dir+"/")) }
	temp := path.Clean(os.TempDir())
	if !slices.ContainsFunc([]string{"/tmp", "/private/tmp", temp, "/private" + temp}, under) || slices.ContainsFunc(l.places, under) {
		return false
	}
	for _, r := range l.repos.Repos {
		if slices.ContainsFunc(r.Trees.Value, func(t core.Tree) bool { return under(t.Folder) }) {
			return false
		}
	}
	return true
}

// titles is the names of the notes by their first word, in small letters, so that a long text is gone through once and
// not once for each note.
type titles map[string][]string

func newTitles(names []string) titles {
	t := titles{}
	for _, n := range names {
		first, _, _ := strings.Cut(strings.ToLower(n), " ")
		t[first] = append(t[first], n)
	}
	return t
}

func (t titles) has(name string) bool {
	name = strings.ToLower(strings.TrimSuffix(path.Base(name), ".md"))
	first, _, _ := strings.Cut(name, " ")
	return slices.ContainsFunc(t[first], func(n string) bool { return strings.ToLower(n) == name })
}

// in finds names that stand in a text as they are. By the prototype's rule they need a space and eight letters: others
// are words that mean something else.
func (t titles) in(text string) (out []spot) {
	if len(t) == 0 {
		return nil
	}
	text = strings.ToLower(text)
	last := ' '
	for i, c := range text {
		inside := letter(last)
		if last = c; inside || unicode.IsSpace(c) {
			continue
		}
		end := strings.IndexAny(text[i:], " \n")
		if end < 0 {
			break // no name is only a word
		}
		for _, n := range t[text[i:i+end]] {
			low := strings.ToLower(n)
			if utf8.RuneCountInString(n) < 8 || !strings.Contains(n, " ") || !strings.HasPrefix(text[i:], low) {
				continue
			}
			if next, _ := utf8.DecodeRuneInString(text[i+len(low):]); !letter(next) {
				r := core.Ref{Kind: core.RefNote, Name: n}
				out = append(out, spot{core.Mention{Text: core.Readable(n), Ref: r}, i, r})
			}
		}
	}
	return out
}

func letter(r rune) bool { return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsNumber(r)) }
