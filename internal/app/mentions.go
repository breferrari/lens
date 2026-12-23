package app

import (
	"cmp"
	"context"
	"errors"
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
)

// Known tells whether something that a pane names is there. What is nil finds nothing.
type Known struct {
	File    func(ctx context.Context, name string, folders []string) (string, error)         // its whole path
	Commits func(ctx context.Context, hashes, folders []string) (map[string][]string, error) // the folders that have each
	Project func(name string) bool                                                           // a folder with one of the user's repositories
	Notes   func(context.Context) ([]string, error)                                          // the names of all notes
}

// mentions is when the other panes were read, and what was in each.
type mentions struct {
	at      time.Time
	runs    bool
	away    bool // the user was not on Home since
	of      map[core.PaneID][]core.Mention
	commits asked
}

// asked is what git said, to ask it only when there is something new.
type asked struct {
	what string
	in   map[string][]string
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
	last := *m
	l.start(func(ctx context.Context) func() {
		ctx, end := context.WithTimeout(ctx, 2*patience)
		defer end()
		now, err := l.readMentions(ctx, beside, last)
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
				m.of, m.commits = now.of, now.commits
				p.Set(join(beside, now.of), nil, l.Now())
				p.Err = err // then some could not be read, and show what they named before
			})
		}
	})
}

// spot is a mention and where it stands in the text of its pane.
type spot struct {
	core.Mention
	at int
}

// readMentions touches nothing of the loop but what never changes.
func (l *loop) readMentions(ctx context.Context, beside []core.Pane, last mentions) (now mentions, err error) {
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

	now.of = map[core.PaneID][]core.Mention{}
	found, hashes := make([][]spot, len(beside)), []string(nil)
	for i, t := range texts {
		switch {
		case errors.Is(t.Err, core.ErrGone): // it names nothing any more
		case t.Err != nil:
			failed = cmp.Or(failed, t.Err)
			now.of[beside[i].ID] = last.of[beside[i].ID]
		default:
			found[i] = l.find(ctx, t.Text, where(beside, i, l.Folders), titles)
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
				if len(hashes) == 0 || len(in) == 0 {
					continue
				}
				if s.Ref.In = in[0]; slices.Contains(in, p.Folder) {
					s.Ref.In = p.Folder
				}
			}
			now.of[p.ID] = append(now.of[p.ID], s.Mention)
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

// find gives what a text names. Files and notes are there. Whether a commit is, has to be asked for all at once, and an
// issue is only looked for when it is tapped: that takes a server.
func (l *loop) find(ctx context.Context, text string, folders []string, notes titles) (out []spot) {
	start := 0
	for line := range strings.Lines(text) {
		for _, f := range core.FindRefs(line) {
			m := core.Mention{Text: f.Ref.String(), Ref: f.Ref}
			switch f.Kind {
			case core.RefIssue:
				if strings.HasPrefix(f.Name, "#") {
					if len(f.Name) < 3 { // as in the prototype: "#1" is mostly the first of a few things
						continue
					}
					if p := before.FindStringSubmatch(line[:f.From]); p != nil && l.Known.Project != nil && l.Known.Project(p[1]) {
						m.Text = p[1] + " " + f.Name
						m.Ref.Name = m.Text
					}
				}
			case core.RefFile:
				if l.Known.File == nil || !dotted.MatchString(f.Name) {
					continue
				}
				at, err := l.Known.File(ctx, f.Name, folders)
				if err != nil { // it is not there, or cannot be opened either
					continue
				}
				m.Ref.Name = at
			case core.RefCommit:
				m.Text = f.Name[:min(longest, len(f.Name))]
			case core.RefNote:
				if !notes.has(f.Name) {
					continue
				}
			default:
				continue
			}
			out = append(out, spot{m, start + f.From})
		}
		start += len(line)
	}
	return append(out, notes.in(text)...)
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
				out = append(out, spot{core.Mention{Text: core.Readable(n), Ref: core.Ref{Kind: core.RefNote, Name: n}}, i})
			}
		}
	}
	return out
}

func letter(r rune) bool { return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsNumber(r)) }

// join puts what each pane names into one list without doubles. As in the prototype, a number alone gives way to the
// same number with its repository.
func join(beside []core.Pane, of map[core.PaneID][]core.Mention) (out []core.Mention) {
	repo := func(m core.Mention) (name, number string) {
		if m.Ref.Kind == core.RefIssue {
			name, number, _ = strings.Cut(m.Ref.Name, "#")
		}
		return path.Base("/" + strings.TrimSpace(name)), number
	}
	for _, p := range beside {
		for _, m := range of[p.ID] {
			name, number := repo(m)
			alone := name == "/"
			if slices.ContainsFunc(out, func(o core.Mention) bool {
				other, same := repo(o)
				return strings.EqualFold(o.Text, m.Text) || number != "" && number == same && (alone || strings.EqualFold(name, other))
			}) {
				continue
			}
			if number != "" {
				out = slices.DeleteFunc(out, func(o core.Mention) bool { other, same := repo(o); return other == "/" && same == number })
			}
			out = append(out, m)
		}
	}
	return out
}
