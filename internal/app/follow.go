package app

import (
	"errors"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
)

const (
	twice    = 1500 * time.Millisecond // a terminal may tell of one copy in two ways
	shortest = 2                       // By the prototype's rule, characters that can mean something,
	lengthy  = 400                     // and the most;
	sentence = 120                     // and of a text that has the number of an issue somewhere in it.
)

// heard is what came out of another pane last.
type heard struct {
	text core.Copied
	at   time.Time
}

// follow opens what was copied, selected or clicked in another pane. Nothing of the text is ever shown or put into an
// error: it could be a password. The line above the bar says only what kind it was and how long it is.
func (l *loop) follow(e core.Event) {
	panes, own := l.places()
	group, err := core.GroupOf(panes, own, l.Watch)
	text := e.Text.Text()
	if err != nil || e.Group != group || e.Pane == own || text == "" {
		return
	}
	if text == l.heard.text.Text() && time.Since(l.heard.at) < twice {
		return
	}
	l.heard.text, l.heard.at = e.Text, time.Now()
	l.Log.Add("copied", record.Is("how", record.Word(e.Kind)), record.Count("length", utf8.RuneCountInString(text)))
	what := string(e.Kind) + ", " + e.Text.String()
	l.view.Heard = what
	if !l.view.Follow {
		return
	}
	refs := slices.DeleteFunc(l.copied(text), func(r core.Ref) bool { return l.Openers[r.Kind] == nil })
	if len(refs) == 0 {
		l.view.Note = "nothing found for that " + what
		return
	}
	first := ""
	if i := slices.IndexFunc(panes, func(p core.Pane) bool { return p.ID == e.Pane }); i >= 0 {
		first = panes[i].Folder
	}
	l.arrive() // what was copied last wins
	l.seek(refs, first, !l.answering(), func(asked core.Ref, d core.Document, err error) {
		switch {
		case !l.view.Follow: // it was turned off meanwhile
			return
		case errors.Is(err, fs.ErrNotExist):
			l.view.Note = "nothing found for that " + what
			return
		case err != nil:
			l.view.Note = silent(asked.Kind) + ": " + what
			return
		}
		p := l.newPage()
		p.title, p.ref, p.doc = d.Title, d.Ref, &d
		if l.answering() {
			l.offer(p)
			l.view.Note = "that " + string(e.Kind) + " can be opened: it waits on Home"
			return
		}
		l.open(p)
		l.view.Note = d.Note
	})
}

// silent says who could not tell what a copied text is. The error itself stays out, because it may name the text.
func silent(k core.RefKind) string {
	switch k {
	case core.RefIssue:
		return "GitHub gave no answer"
	case core.RefCommit:
		return "git gave no answer"
	case core.RefFile:
		return "it could not be read"
	}
	return "notes not searched"
}

func (l *loop) toggleFollow() {
	if why := l.can.Why(core.Follow); why != "" {
		l.view.Note = "Follow: " + why
		return
	}
	l.view.Follow = !l.view.Follow
	if !l.view.Follow {
		l.view.Note = "Follow is off: what you copy opens nothing here"
		return
	}
	l.view.Note = "Follow is on: what you copy elsewhere opens here"
	if panes, own := l.places(); l.view.Deaf != "" {
		l.view.Note = "" // the line about that is there again
	} else if _, err := core.GroupOf(panes, own, l.Watch); err != nil {
		l.view.Note = "Follow: " + err.Error()
	}
}

var (
	broken   = regexp.MustCompile(`\s*\n\s*`)
	leading  = regexp.MustCompile("^[`\"'(\\[⏺•-]+\\s*")
	ending   = regexp.MustCompile("[`\"')\\],.;:]+$")
	located  = regexp.MustCompile(`^([^:]*[^:\s])(?::(\d+))?(?::\d+)?$`)
	numbered = regexp.MustCompile(`^([\w.-]+)#\d{1,6}$`) // of a project
	hash     = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
)

// copied is what a copied text can mean, in the order to try, as in the prototype. Only a number or an address of
// GitHub is asked for outside of this machine, and then nothing else of the text.
func (l *loop) copied(text string) (all []core.Ref) {
	text = strings.TrimSpace(broken.ReplaceAllString(core.Readable(text), " "))
	text = strings.TrimSpace(ending.ReplaceAllString(leading.ReplaceAllString(text, ""), ""))
	n := utf8.RuneCountInString(text)
	if n < shortest || n > lengthy {
		return nil
	}
	if r, ok := l.issueIn(text, n < sentence); ok {
		all = append(all, r)
	}
	if m := located.FindStringSubmatch(text); m != nil && strings.ContainsAny(m[1], "/.") {
		r := core.Ref{Kind: core.RefFile, Name: m[1]}
		if line, err := strconv.Atoi(m[2]); err == nil {
			r.Line = line
		}
		all = append(all, r)
	}
	if hash.MatchString(text) {
		all = append(all, core.Ref{Kind: core.RefCommit, Name: text})
	}
	name, _, _ := strings.Cut(text, "|")
	name, _, _ = strings.Cut(name, "#")
	if name = strings.TrimSpace(name); name != "" {
		all = append(all, core.Ref{Kind: core.RefNote, Name: name})
	}
	return append(all, core.Ref{Kind: core.RefSearch, Name: text})
}

// issueIn finds the first issue or pull request that a text names. If that is only a part of the text, it has to stand
// alone: a piece out of the middle of something longer, such as a password, is no number to ask GitHub for.
func (l *loop) issueIn(text string, part bool) (core.Ref, bool) {
	if strings.HasPrefix(text, "github.com/") {
		text = "https://" + text
	}
	if p := numbered.FindStringSubmatch(text); p != nil && l.Known.Project != nil && l.Known.Project(p[1]) {
		return core.Ref{Kind: core.RefIssue, Name: text}, true
	}
	for _, f := range core.FindRefs(text) {
		if f.Kind != core.RefIssue {
			continue
		}
		whole := f.From == 0 && f.To == len(text)
		alone := (f.From == 0 || strings.ContainsRune(" ([", rune(text[f.From-1]))) &&
			(f.To == len(text) || strings.ContainsRune(" )],.;:", rune(text[f.To])))
		if whole || part && alone {
			f.Name = l.inProject(text, f)
			return f.Ref, true
		}
	}
	return core.Ref{}, false
}

// inProject is the name of an issue with the project that stands before the number, if there is one of that name here.
func (l *loop) inProject(text string, f core.Found) string {
	p := before.FindStringSubmatch(text[:f.From])
	if p == nil || !strings.HasPrefix(f.Name, "#") || l.Known.Project == nil || !l.Known.Project(p[1]) {
		return f.Name
	}
	return p[1] + " " + f.Name
}
