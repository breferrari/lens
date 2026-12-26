package app

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
)

// This file goes through a dialog that asks several questions, one confirmed step at a time. The dialog has all of the
// state: after each key Lens looks at what became of it, and types no key a second time.

const pageTurned = "another question of it is open now, nothing was sent"

// asksFor is what a session asks, and why the choice cannot be made. A key to the question beside it needs no answers.
func (l *loop) asksFor(s core.Session, key string) (core.Prompt, string) {
	p, why := l.view.Picture.Asked(s)
	turns := core.Press(key) == core.Left && p.At > 1 || core.Press(key) == core.Right && !p.Last()
	if turns && p.Moves && s.MayType() {
		why = ""
	}
	return p, why
}

func turns(key string) bool { return core.Press(key) == core.Left || core.Press(key) == core.Right }

// other says what happened when the page that was meant is not the one that is open.
func other(meant, open core.Prompt) string {
	if meant.At > 0 && meant.ID() == open.ID() && meant.Page() != open.Page() {
		return pageTurned
	}
	return questionChanged
}

// toggled adds an answer to those that are marked, or takes it away.
func toggled(keys, key string) string {
	all := strings.Fields(keys)
	if i := slices.Index(all, key); i >= 0 {
		return strings.Join(slices.Delete(all, i, i+1), " ")
	}
	return strings.Join(append(all, key), " ")
}

// steady reads a page again until two looks are the same. One that is being drawn could mix two questions, and the
// record is the same for both.
func steady(ctx context.Context, term core.Terminal, agent core.Agent, s core.Session, p, like core.Prompt) core.Prompt {
	for range 4 {
		if p.At == 0 || p.Same(like) {
			return p
		}
		like, p = p, prompt(ctx, term, agent, s)
	}
	return core.Prompt{Seen: p.Seen, Refusal: "it keeps changing"}
}

// stepped is what became of a step.
type stepped struct {
	note string
	is   record.Word
	now  *core.Prompt // what is open now, if that is known
	took string       // the answer that the question has now, or ""
	own  bool         // which is in the user's own words
	none bool         // it has none any more
	over bool         // the dialog was submitted
}

// answers is what was chosen here in one dialog, by the place of the question.
type answers struct {
	id    string
	of    map[int]string
	words map[int]string // the user's own words, also after a listed answer took their place: the dialog keeps them as a note
}

// remember keeps what was chosen, to compare it with the last page.
func (l *loop) remember(s core.Session, p core.Prompt, text string, own bool) {
	if l.gave == nil {
		l.gave = map[string]answers{}
	}
	if l.gave[s.ID].id != p.ID() {
		l.gave[s.ID] = answers{p.ID(), map[int]string{}, map[int]string{}}
	}
	l.gave[s.ID].of[p.At] = text
	if own {
		l.gave[s.ID].words[p.At] = text
	}
}

const notFromHere = "not chosen here"

// elsewhere says for each answer on the last page, and for the note below it, whether it is not what was chosen here.
func (l *loop) elsewhere(s core.Session, p core.Prompt) (out, notes []string) {
	gave := l.gave[s.ID]
	for i, said := range p.Review {
		mine, here := gave.of[i+1]
		switch {
		case said == "":
			out = append(out, "")
		case !here || gave.id != p.ID():
			out = append(out, notFromHere)
		case !sameAnswer(mine, said):
			out = append(out, "you chose "+strings.ReplaceAll(mine, "\n", ", ")+" here")
		default:
			out = append(out, "")
		}
	}
	for i, note := range p.Notes {
		says := ""
		if note != "" && !l.wrote(s, p, i+1, note) {
			says = notFromHere
		}
		notes = append(notes, says)
	}
	return out, notes
}

// wrote says whether a note is what the user wrote here for that question. How many spaces are between two words cannot
// be seen where it goes on in a second row.
func (l *loop) wrote(s core.Session, p core.Prompt, at int, note string) bool {
	gave := l.gave[s.ID]
	mine, here := gave.words[at]
	return here && gave.id == p.ID() && slices.Equal(strings.Fields(mine), strings.Fields(note))
}

// sameAnswer compares what was chosen with what the dialog shows. Several answers have a line each, and the dialog has
// them in the order in which they were ticked. It puts one with a comma or a quote mark into quote marks, with a backslash
// before a quote mark inside, where the answers are ticked.
func sameAnswer(mine, said string) bool {
	squash := func(s string) string { return strings.Join(strings.Fields(s), "") }
	shown := func(a string) []string { // the forms in which the dialog can show it, the longer one first
		if !strings.ContainsAny(a, `,"`) {
			return []string{squash(a)}
		}
		return []string{squash(`"` + strings.ReplaceAll(a, `"`, `\"`) + `"`), squash(a)}
	}
	all := strings.Split(mine, "\n")
	if len(all) == 1 {
		return slices.Contains(shown(mine), squash(said))
	}
	left := squash(said)
	slices.SortFunc(all, func(a, b string) int { return len(b) - len(a) })
	for _, a := range all {
		forms := shown(a)
		i := slices.IndexFunc(forms, func(f string) bool { return strings.Contains(left, f) })
		if i < 0 {
			return false
		}
		left = strings.Replace(left, forms[i], "", 1)
	}
	return strings.Trim(left, ",") == ""
}

// step does what was confirmed, beside the loop.
func (l *loop) step(ctx context.Context, s core.Session, p core.Prompt, key string) (r stepped) {
	switch {
	case turns(key):
		return l.turn(ctx, s, p, core.Press(key))
	case p.Last():
		return l.submit(ctx, s, p, key)
	case p.Many:
		return l.ticks(ctx, s, p, strings.Fields(key))
	}
	if why, is := l.types(ctx, s, p, core.Input{Text: key}); why != "" {
		return stepped{note: why, is: is}
	}
	text := ""
	for _, a := range p.Answers {
		if a.Key == key {
			text = a.Text
		}
	}
	return l.answered(ctx, s, p, text)
}

// types types for a page. It says why if that is not sure to have arrived.
func (l *loop) types(ctx context.Context, s core.Session, p core.Prompt, in core.Input) (why string, is record.Word) {
	in.At, in.Ask = p.At, p.Request
	l.chose(p, in)
	switch o, err := l.Terminal.SendIf(ctx, s.Pane, p.Seen, p.Part, in); {
	case o == core.Changed:
		return questionChanged, "not typed"
	case o == core.Sent:
		return "", ""
	case err != nil && o == core.Failed:
		return err.Error(), "not typed"
	case err != nil:
		return err.Error(), "unclear"
	}
	return "not sure whether it arrived, look in its pane", "unclear"
}

// watch looks at the dialog until judge knows what became of the key. Without that, it is what judge said of the last
// look, if that could be read: an older one says nothing about now.
func (l *loop) watch(ctx context.Context, s core.Session, p core.Prompt, judge func(core.Prompt) (stepped, bool)) stepped {
	unseen := stepped{note: "sent, but Lens could not see what became of it", is: "unclear"}
	last, like := unseen, core.Prompt{}
	for range glances {
		select {
		case <-time.After(glance):
		case <-ctx.Done():
			return last
		}
		seen, err := l.Terminal.Look(ctx, s.Pane, 0)
		r, sure := seen.Record()
		if err != nil || !sure {
			last = unseen
			continue
		}
		if r.ID != p.ID() {
			return stepped{note: "sent, but that dialog is not open any more", is: "gone"}
		}
		q := l.Agent.Prompt(s, seen)
		if q.At == 0 || !q.Same(like) { // it may be half drawn
			like = q
			q = steady(ctx, l.Terminal, l.Agent, s, prompt(ctx, l.Terminal, l.Agent, s), like)
		}
		if q.At == 0 || q.ID() != p.ID() {
			last = unseen
			continue
		}
		like = q
		got, done := judge(q)
		got.now = &q
		if last = got; done {
			break
		}
	}
	return last
}

// answered waits until the question has its mark.
func (l *loop) answered(ctx context.Context, s core.Session, p core.Prompt, text string) stepped {
	had := p.Steps[p.At-1].Answered
	r := l.watch(ctx, s, p, func(q core.Prompt) (stepped, bool) {
		has := q.Steps[p.At-1].Answered
		yes := stepped{is: "taken", took: text}
		switch {
		case q.At == p.At && q.Refusal == "" && slices.ContainsFunc(q.Answers, func(a core.Answer) bool { return a.Given && a.Text == text }), has && !had, has && q.At == p.At+1:
			return yes, true
		case q.At == p.At:
			return stepped{note: "it did not take the answer", is: "not taken"}, false
		case !has:
			return stepped{note: "the page was turned: that question has no answer yet", is: "turned"}, true
		}
		return stepped{note: "not sure whether it arrived, the last step shows what counts", is: "unclear"}, true
	})
	l.showed(p, r)
	return r
}

// turn goes to the question beside the one that is open.
func (l *loop) turn(ctx context.Context, s core.Session, p core.Prompt, press core.Press) stepped {
	to := p.At + 1
	if press == core.Left {
		to = p.At - 1
	}
	r := stepped{}
	if why, is := l.types(ctx, s, p, core.Input{Press: press}); why != "" {
		r = stepped{note: why, is: is}
	} else {
		r = l.watch(ctx, s, p, func(q core.Prompt) (stepped, bool) {
			switch q.At {
			case to:
				return stepped{is: "moved"}, true
			case p.At:
				return stepped{note: "the page did not turn", is: "not moved"}, false
			}
			return stepped{note: "somebody else turned the page too", is: "turned"}, true
		})
	}
	l.Log.Add("moved", record.ID("id", p.ID()), record.Count("from", p.At), record.Count("to", to), record.Is("outcome", r.is))
	return r
}

// ticks types a key for each answer that is to change. Between two keys nothing else may.
func (l *loop) ticks(ctx context.Context, s core.Session, p core.Prompt, keys []string) stepped {
	now, r := p, stepped{}
	for n, key := range keys {
		want := now
		want.Answers, want.Steps = slices.Clone(now.Answers), slices.Clone(now.Steps)
		for i, a := range want.Answers {
			if a.Key == key {
				want.Answers[i].Given = !a.Given
			}
		}
		want.Steps[p.At-1].Answered = slices.ContainsFunc(want.Answers, func(a core.Answer) bool { return a.Given })
		if why, is := l.types(ctx, s, now, core.Input{Text: key}); why != "" {
			r = stepped{note: why, is: is}
			if n == 0 {
				break
			}
			r.keep(now)
			if is == "not typed" {
				r.note = "something else changed there, so not all of it was done"
			}
			if q := steady(ctx, l.Terminal, l.Agent, s, prompt(ctx, l.Terminal, l.Agent, s), core.Prompt{}); q.Page() == p.Page() && q.Many {
				r.note, r.now = r.note+". Ticked there now: "+ticked(q, ", "), &q
			}
			break
		}
		was := now
		r = l.watch(ctx, s, p, func(q core.Prompt) (stepped, bool) {
			switch {
			case q.Same(want):
				r := stepped{is: "taken"}
				if r.keep(q); r.none {
					r.note = "nothing is ticked there now"
				}
				return r, true
			case q.Same(was):
				return stepped{note: "it did not take the answer. Ticked there now: " + ticked(q, ", "), is: "not taken"}, false
			}
			return stepped{note: "something else changed there. Look at the page again", is: "turned"}, true
		})
		l.showed(p, r)
		if r.is != "taken" {
			if n > 0 {
				r.keep(now)
			}
			break
		}
		now = *r.now
	}
	return r
}

// keep takes what is ticked on a page as the answer that was given here.
func (r *stepped) keep(p core.Prompt) {
	if r.none = len(picks(p)) == 0; !r.none {
		r.took = ticked(p, "\n")
	}
}

func ticked(p core.Prompt, by string) string {
	var all []string
	for _, a := range p.Answers {
		if a.Given {
			all = append(all, a.Text)
		}
	}
	if len(all) == 0 {
		return "nothing"
	}
	return strings.Join(all, by)
}

// submit gives the answers to the session. It is said to be submitted only if the dialog is gone, and nothing on the
// screen says that it was declined.
func (l *loop) submit(ctx context.Context, s core.Session, p core.Prompt, key string) (r stepped) {
	defer func() {
		l.Log.Add("submitted", record.ID("id", p.ID()), record.Count("questions", len(p.Steps)), record.Is("outcome", r.is))
	}()
	in := core.Input{Text: key}
	if key == core.Enter {
		in = core.Input{Enter: true}
	}
	if why, is := l.types(ctx, s, p, in); why != "" {
		return stepped{note: why, is: is}
	}
	unsure := stepped{note: "not sure whether it was submitted, look in its pane", is: "unclear"}
	like := core.Prompt{}
	r = unsure
	for range glances {
		select {
		case <-time.After(glance):
		case <-ctx.Done():
			return r
		}
		seen, err := l.Terminal.Look(ctx, s.Pane, 0)
		rec, sure := seen.Record()
		if err != nil || !sure {
			r = unsure
			continue
		}
		q := l.Agent.Prompt(s, seen)
		said, more := len(q.Ends) > 0, len(q.Ends) > len(p.Ends) // what stood there before may have gone with the page
		asks := rec.State == core.Asking
		switch {
		case rec.ID == p.ID() && asks:
			r = stepped{note: "it was not submitted", is: "still open"}
			if q.At > 0 && q.Same(like) { // one look may be at a page that is half drawn
				r.now = &q
			}
			like = q
		case said && more && !q.Ends[len(q.Ends)-1]:
			return stepped{note: "it was closed without answers", is: "declined"}
		case said && more && asks:
			return stepped{note: "submitted, and it has another question open now", is: "submitted"}
		case said && more:
			return stepped{is: "submitted", over: true}
		case asks || said && !q.Ends[len(q.Ends)-1]: // an older one may be what the screen speaks of
			r = unsure
		default: // the words may still come
			r = stepped{is: "submitted", over: true}
		}
	}
	return r
}

// arrived puts what became of a step on the screen.
func (l *loop) arrived(s core.Session, p core.Prompt, r stepped) {
	l.sending, l.stepping, l.chosen, l.view.Note, l.news = false, "", nil, r.note, true
	if r.took != "" {
		l.remember(s, p, r.took, r.own)
		if r.note == "" {
			l.sent(s, strings.ReplaceAll(r.took, "\n", ", "))
		}
	}
	if r.none && l.gave[s.ID].id == p.ID() {
		delete(l.gave[s.ID].of, p.At)
	}
	if r.over {
		l.toast("submitted to " + s.Name)
		if !l.home && l.pages[l.at].session == s.ID {
			l.leave()
			l.home, l.homeTop = true, 0
		}
	}
	if r.now != nil {
		l.found.Prompts = maps.Clone(l.found.Prompts) // a look that runs has the other one
		if l.found.Prompts == nil {
			l.found.Prompts = map[string]core.Prompt{}
		}
		l.found.Prompts[s.ID] = *r.now
		l.steps++
		Update(&l.view.Picture, l.found, l.can, l.PID, l.Now())
		l.saw()
	}
	l.catchUp()
}

// newer keeps the page that a step has led to, if a look began before that. While a step goes on, its page stays.
func (l *loop) newer(found Found, steps int) Found {
	for id, p := range l.found.Prompts {
		if steps == l.steps && l.stepping != id {
			continue
		}
		if q, there := found.Prompts[id]; there && p.At > 0 && q.ID() == p.ID() {
			found.Prompts[id] = p
			l.news = true
		}
	}
	return found
}

// openDialog is the session whose page is open, if it has such a dialog. That can be turned in its pane, and the
// terminal does not tell.
func (l *loop) openDialog() string {
	if l.home {
		return ""
	}
	id := l.pages[l.at].session
	if l.view.Picture.Prompts[id].At == 0 {
		return ""
	}
	return id
}

// ----- the log -----

// picks is the numbers of the answers that a question has.
func picks(p core.Prompt) (out []int) {
	for i, a := range p.Answers {
		if a.Given {
			out = append(out, i+1)
		}
	}
	return out
}

func marked(p core.Prompt) (out []int) {
	for i, s := range p.Steps {
		if s.Answered {
			out = append(out, i+1)
		}
	}
	return out
}

func looksLike(p core.Prompt) string {
	var b strings.Builder
	lines, _ := p.Part.Of(p.Seen)
	for _, l := range lines {
		b.WriteString(l.Raw + "\n")
	}
	return b.String()
}

// showed writes what the dialog showed after a key.
func (l *loop) showed(p core.Prompt, r stepped) {
	facts := []record.Fact{record.ID("id", p.ID()), record.Count("after", p.At)}
	if r.now != nil {
		facts = append(facts, record.Count("at", r.now.At), record.Counts("marked", marked(*r.now)), record.Counts("picked", picks(*r.now)), record.ID("screen", looksLike(*r.now)))
	}
	l.Log.Add("shows", append(facts, record.Is("outcome", r.is))...)
}

// chose writes what a key is for, just before it is typed, with the same signs that the lines of the terminal have.
func (l *loop) chose(p core.Prompt, in core.Input) {
	about := []record.Fact{record.ID("id", p.ID()), record.Count("at", p.At), record.ID("sign", in.Ask)}
	switch in.Press {
	case core.Left:
		l.Log.Add("chose", append(about, record.Is("press", "left"))...)
		return
	case core.Right:
		l.Log.Add("chose", append(about, record.Is("press", "right"))...)
		return
	}
	if in.Enter && in.Text == "" {
		l.Log.Add("chose", append(about, record.Is("press", "enter"))...)
		return
	}
	for i, a := range p.Answers {
		if a.Key == in.Text {
			l.Log.Add("chose", append(about, record.Count("answer", i+1), record.Counts("key", digits(in.Text)), record.Text("text", a.Text))...)
		}
	}
}

// digits is the keys of answers as numbers, or nothing if it is something else.
func digits(keys string) (out []int) {
	for k := range strings.FieldsSeq(keys) {
		n, err := strconv.Atoi(k)
		if err != nil || len(k) != 1 {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// sawDialog writes which page is open and what it has, when that is not as before.
func (l *loop) sawDialog(s core.Session, p core.Prompt) {
	if p.At == 0 {
		return
	}
	last := l.logs.dialogs
	id := record.ID("id", p.ID())
	var titles []string
	for _, x := range p.Steps {
		titles = append(titles, x.Title)
	}
	l.once(last[0], "dialog", s, []record.Fact{record.ID("session", s.ID), id, record.Count("questions", len(p.Steps)), record.IDs("titles", titles)})
	by := record.Word("titles")
	if p.At == 1 && p.Refusal == "" {
		by = "record and titles"
	}
	facts := []record.Fact{id, record.Count("at", p.At), record.ID("sign", p.Request), record.Count("answers", len(p.Answers)), record.Counts("picked", picks(p)), record.Counts("marked", marked(p)), record.Is("by", by)}
	now := record.Same(facts) + strings.Join(slices.Concat(p.Review, p.Notes), "\n")
	if last[1][s.ID] == now {
		return
	}
	last[1][s.ID] = now
	l.Log.Add("question", facts...)
	gave := l.gave[s.ID]
	for i, said := range p.Review {
		is := record.Word("no answer")
		mine, here := gave.of[i+1]
		switch {
		case said == "":
		case !here || gave.id != p.ID():
			is = "not from here"
		case sameAnswer(mine, said):
			is = "yes"
		default:
			is = "no"
		}
		l.Log.Add("review", id, record.Count("at", i+1), record.Text("text", said), record.Is("same", is))
	}
	for i, note := range p.Notes {
		if note == "" {
			continue
		}
		is := record.Word("not from here")
		if l.wrote(s, p, i+1, note) {
			is = "yes"
		}
		l.Log.Add("note", id, record.Count("at", i+1), record.Text("text", note), record.Is("same", is))
	}
}
