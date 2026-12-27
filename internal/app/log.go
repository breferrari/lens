package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/screen"
)

// logs is what was written last, so that only what changed is written again.
type logs struct {
	last    *screen.Action // what a key did
	note    string
	page    string
	saw     map[string]string // by the id of the session
	prompts map[string]string
	dialogs [2]map[string]string // the dialogs with several questions, and the pages of them
	device  core.Device
	colours record.Word
	asking  bool
}

// record starts the log, which goes on until Lens ends.
func (l *loop) record() {
	l.logs = logs{device: l.logs.device, colours: l.logs.colours}
	l.pane()
	if err := l.Log.Start(l.About...); err != nil {
		l.view.Note = "nothing is recorded: " + err.Error()
		return
	}
	before := l.view.Note
	l.view.Note = "debug: Lens writes down what it does in " + core.Short(l.Log.Path(), l.Home)
	if before != "" {
		l.view.Note = before + ". " + l.view.Note
	}
	l.device()
	l.saw()
	l.noteNews()
}

// depths is what Bubble Tea calls the colours of a terminal.
var depths = map[string]record.Word{"TrueColor": "16 million", "ANSI256": "256", "ANSI": "16", "Ascii": "none", "NoTTY": "none"}

func (l *loop) recording() bool {
	_, on := l.Log.On()
	return on
}

// where is the kind of page that is open.
func (l *loop) where() record.Fact {
	switch {
	case l.view.Quitting:
		return record.Is("page", "quit?")
	case l.view.Session != "":
		return record.Is("page", "session")
	case l.view.News != nil:
		return record.Is("page", "what is new")
	case l.view.Ask != nil:
		return record.Is("page", "question of an agent")
	case l.view.Doc == nil:
		return record.Is("page", "home")
	case l.view.Doc.Pull != nil:
		return record.Is("page", "pull request")
	case l.view.Doc.Task != nil:
		return record.Is("page", "task")
	case l.view.Doc.Board != nil:
		return record.Is("page", "board")
	}
	return record.Is("page", "document")
}

// did is what a button does. Its kind is a word of Lens, and what it is about is a sign.
func (l *loop) did(a screen.Action, where record.Fact) []record.Fact {
	out := []record.Fact{record.Is("what", record.Word(a.Kind)), where}
	if a.Session != "" {
		out = append(out, record.ID("session", a.Session))
	}
	if a.Ref != (core.Ref{}) {
		out = append(out, record.Is("kind", record.Word(a.Ref.Kind)), record.ID("ref", a.Ref.Name))
	}
	if a.Version != "" {
		out = append(out, record.Version("version", a.Version))
	}
	if a.Prompt != "" {
		id, at := core.PageOf(a.Prompt)
		if out = append(out, record.ID("prompt", id)); at > 0 {
			out = append(out, record.Count("at", at))
		}
	}
	if a.Edit != (core.Edit{}) {
		return append(out, about(a.Edit)...)
	}
	_, at := core.PageOf(a.Prompt)
	keys, writes := digits(a.Answer), l.writing != nil && a.Kind == screen.Confirm // then it is the words of the user
	switch {
	case a.Answer == "":
	case at > 0 && core.Press(a.Answer) == core.Left && !writes:
		out = append(out, record.Is("press", "left"))
	case at > 0 && core.Press(a.Answer) == core.Right && !writes:
		out = append(out, record.Is("press", "right"))
	case at > 0 && a.Answer == core.Enter && !writes:
		out = append(out, record.Is("press", "enter"))
	case at > 0 && keys != nil && !writes: // in a dialog each key has its lines, and is no text from outside
		out = append(out, record.Counts("keys", keys))
	default:
		out = append(out, record.Text("text", a.Answer))
	}
	return out
}

// pressed writes what a key did. Which key it was is only written if it did nothing and is not a letter or a number.
func (l *loop) pressed(name string, at record.Fact) {
	switch {
	case l.quit:
		l.Log.Add("key", record.Is("what", "quit"), at)
	case l.logs.last != nil:
		l.Log.Add("key", l.did(*l.logs.last, at)...)
	case slices.Contains([]string{"up", "down", "k", "j"}, name):
		l.Log.Add("key", record.Is("what", "scroll"), at)
	default:
		l.Log.Add("key", record.Is("what", "nothing"), at)
	}
}

// jot compares what is there with what was written last.
func (l *loop) jot() {
	if !l.recording() {
		return
	}
	l.pane()
	about := l.view.Session
	if l.view.Doc != nil {
		about = l.view.Doc.Title
	}
	facts := []record.Fact{l.where(), record.ID("about", about)}
	if at := record.Same(facts) + about; at != l.logs.page {
		l.logs.page = at
		l.Log.Add("opened", facts...)
	}
	if n := l.view.Note; n != l.logs.note {
		if l.logs.note = n; n != "" {
			l.Log.Add("said", reason("what", n)...)
		}
	}
}

func (l *loop) pane() {
	d := l.logs.device
	app := map[string]record.Word{"macos": "Rex for macOS", "ios": "Rex for iOS", "linux": "Rex for Linux", "windows": "Rex for Windows", "web": "Rex in a browser"}[d.Platform]
	l.Log.Pane(record.Count("cols", l.w), record.Count("rows", l.h), record.Is("colours", cmp.Or(l.logs.colours, "not known")), record.Yes("pictures", l.view.CellW > 0),
		record.Is("app", cmp.Or(app, "not known")), record.Version("app-version", d.Version))
}

// updated writes down how the installation of a release ended.
func (l *loop) updated(u core.Update, err error) {
	facts := []record.Fact{record.Version("version", u.Version), record.Is("outcome", "installed")}
	if err != nil {
		facts = append(facts[:1:1], append([]record.Fact{record.Is("outcome", "not installed")}, reason("why", err.Error())...)...)
	}
	l.Log.Add("updated", facts...)
}

// learned writes down whether the notes of a release could be read, and how many there are. Their words are not written,
// and neither is why not: an error can have some of them.
func (l *loop) learned(version string, list []core.News, err error) {
	if err != nil {
		l.Log.Add("news", record.Version("version", version), record.Is("outcome", "not read"))
		return
	}
	n := 0
	for _, r := range list {
		n += len(r.Notes)
	}
	l.Log.Add("news", record.Version("version", version), record.Is("outcome", "read"), record.Count("releases", len(list)), record.Count("notes", n))
}

// device asks which app shows Lens. The user may go from the phone to the computer while it records.
func (l *loop) device() {
	own := l.view.Picture.Own
	if !l.recording() || l.Device == nil || own == "" || l.logs.asking {
		return
	}
	l.logs.asking = true
	l.start(func(ctx context.Context) func() {
		d, err := l.Device(ctx, own)
		return func() {
			if l.logs.asking = false; err == nil {
				l.logs.device = d
			}
		}
	})
}

var kinds = map[string]record.Word{"question": "question", "permission": "permission", "": "no kind"}

var states = map[core.State]record.Word{core.Asking: "asks", core.Working: "works", core.AtRest: "at rest", core.Unknown: "unknown"}

// saw writes what the terminal says about each session, and what Lens makes of it, when that is not as before.
func (l *loop) saw() {
	if !l.recording() {
		return
	}
	if l.logs.saw == nil {
		l.logs.saw, l.logs.prompts = map[string]string{}, map[string]string{}
		l.logs.dialogs = [2]map[string]string{{}, {}}
	}
	for _, s := range l.view.Picture.Sessions.Value {
		var all []record.Word
		counts := record.Word("none")
		for _, p := range l.found.Panes {
			if p.ID != s.Pane {
				continue
			}
			own, r, certain := p.Counts(s.PID)
			for i, x := range own {
				kind, known := kinds[x.Kind]
				if !known {
					kind = "another kind"
				}
				id := record.Word("without id")
				if x.Part != "" {
					id = "with id"
				}
				all = append(all, states[x.State]+" "+kind+" "+id)
				if certain && x.ID == r.ID && x.Part == r.Part {
					counts = numbers[min(i, len(numbers)-1)]
				}
			}
		}
		facts := []record.Fact{record.ID("session", s.ID), record.Yes("pane", s.Pane != ""), record.Count("records", len(all)), record.List("each", all), record.Is("counts", counts), record.Is("state", states[s.State])}
		if s.NoTyping != "" {
			facts = append(facts, reason("no-typing", s.NoTyping)...)
		}
		l.once(l.logs.saw, "saw", s, facts)
		p, there := l.view.Picture.Prompts[s.ID]
		if !there {
			delete(l.logs.prompts, s.ID)
			continue
		}
		facts = []record.Fact{record.ID("session", s.ID), record.ID("prompt", p.ID()), record.Count("answers", len(p.Answers)), record.Count("rows", len(p.Seen.Lines)), record.Count("above", p.Above)}
		if p.Refusal != "" {
			facts = append(facts, reason("no-answers", p.Refusal)...)
		}
		l.once(l.logs.prompts, "prompt", s, facts)
		l.sawDialog(s, p)
	}
}

var numbers = []record.Word{"first", "second", "third", "fourth", "later"}

func (l *loop) once(last map[string]string, what record.Word, s core.Session, facts []record.Fact) {
	if now := record.Same(facts); last[s.ID] != now {
		last[s.ID] = now
		l.Log.Add(what, facts...)
	}
}

// reason is a sentence of Lens. Some go on with another one, and some with a text from outside, such as a name. That is
// not written, only a sign for it.
func reason(name record.Word, text string) []record.Fact {
	var said []record.Word
	for more := true; more; {
		var known record.Word
		for _, s := range sentences {
			if len(s) > len(known) && strings.HasPrefix(text, string(s)) {
				known = s
			}
		}
		if known == "" {
			break
		}
		said, text = append(said, known), strings.TrimPrefix(text, string(known))
		if text, more = strings.CutPrefix(text, ": "); !more {
			text, more = strings.CutPrefix(text, ". ")
		}
	}
	if len(said) == 0 {
		said = []record.Word{"something else"}
	}
	out := []record.Fact{record.List(name, said)}
	if text != "" {
		out = append(out, record.Text("rest", text))
	}
	return out
}

// sentences is what Lens says about what it did or did not do. A test finds those that are missing.
var sentences = []record.Word{
	"that question has changed, nothing was sent",
	"it has said something new: nothing was sent",
	"it is asking now: answer that first",
	"it has your answer",
	"No answers",
	"that session is not in its repository now",
	"nothing was typed",
	"nothing was typed: this session has ended",
	"it is working now: nothing was typed",
	"it has an unsent draft: nothing was typed",
	"cannot read its message box: nothing typed",
	"it changed just then: nothing was typed",
	"put in its box, not sent",
	"not sure whether it arrived, look in its pane",
	"sent, but Lens could not see what became of it",
	"sent, but the question is still open there",
	"sent, but it has another question open now",
	"not shown",
	"its pane could not be read",
	"what is above in its pane could not be read",
	"agents cannot reach Lens any more",
	"this Lens cannot restart by itself",
	"trying the new version…",
	underWay,
	"Lens is about to restart, so nothing was installed",
	"a newer release came, look again",
	"that release is no longer there",
	"The update did not work",
	"the new version cannot start",
	"the session that asked is not there",
	"another session is in that pane now: choose again",
	"still working: it can be sent after that",
	"nothing found for that",
	"GitHub gave no answer",
	"git gave no answer",
	"it could not be read",
	"notes not searched",
	"Follow is off: what you copy opens nothing here",
	"Follow is on: what you copy elsewhere opens here",
	"the list moved just then, tap again",
	"Lens cannot tell which pane it is in.",
	"this pane is as large as before",
	"Could not be read again",
	"Could not be opened",
	"nothing here can open it yet",
	"nothing here can open it",
	"could not be opened",
	"opened on this computer",
	"the terminal did not answer",
	"nothing found for",
	"could not read the notes",
	"could not search the notes",
	"could not open",
	"it is gone",
	"it took too long",
	"Git and GitHub did not answer",
	"Not read",
	"Pull requests not read",
	"GitHub did not answer",
	"no session and no pane is in this project any more",
	"no session and no pane is in this project any more, or it has no tasks",
	"it is not on the board any more",
	"git has not answered yet",
	"folder is missing",
	"not read",
	"that question is not open any more",
	"this task changed, look again",
	"Backlog.md is not installed",
	"Backlog.md refused",
	"Backlog.md took too long, and the file does not have it yet",
	"Backlog.md says that it is done, but the file does not have it",
	"that is too long to paste here",
	"it has said something new: read it, then send",
	"the row for your words did not open: they were not sent",
	"they were not sent",
	"your words were not sent",
	"the terminal does not say that it is asking something",
	"more than one question is open in that pane",
	"the question changed while Lens was reading it",
	"the question belongs to another program in that pane",
	"Lens does not know this kind of question",
	"a plan has to be read and answered in its own pane",
	"the question is not on screen from its first line to its last",
	"something else is on screen below the question",
	"part of the question is hidden, or the pane is too small for it",
	"part of it is hidden, and what is above does not fit: the pane may have changed its size",
	"it asks several questions in one",
	"Lens cannot tell which of its questions is open",
	"not every question has an answer yet",
	"an answer does not fit into its line on the last page, so Lens cannot read it",
	"words you replaced are still on the last page as a note, so submit it in its pane",
	"the cursor is on Next, where Lens does not know what a key does",
	"it keeps changing",
	"another question of it is open now, nothing was sent",
	"another question of it is open now",
	"sent, but that dialog is not open any more",
	"it did not take the answer",
	"Ticked there now",
	"the page was turned: that question has no answer yet",
	"not sure whether it arrived, the last step shows what counts",
	"the page did not turn",
	"nothing is ticked there now",
	"somebody else turned the page too",
	"something else changed there. Look at the page again",
	"something else changed there, so not all of it was done",
	"it was not submitted",
	"it was closed without answers",
	"submitted, and it has another question open now",
	"not sure whether it was submitted, look in its pane",
	"only left and right can be pressed, and alone",
	"it takes several answers at once",
	"the cursor is on a row for typing, where a key would be typed as text",
	"something has already been typed into the question",
	"what is on screen is not what the terminal says is being asked",
	"Lens cannot read this question: this version of Claude Code may draw it in another way",
	"the question holds characters that cannot be shown",
	"this terminal does not say whether it can do that",
	"the pane is gone",
	"working: this comes back when it is at rest",
	"it has a question open: answer that first",
	"its pane is not certain",
	"its state is not known yet",
	"this session has ended",
	"Lens has not read it yet",
	"Lens found no answers in it",
	"it is not in a pane here",
	"its state could not be read",
	"its state just changed",
	"list the panes",
	"read the status of a pane",
	"look at a pane",
	"look at a pane: rex gave no lines",
	"rex left some out",
	"this was seen in another pane",
	"it is not certain what was open when Lens looked",
	"the lines to compare are not all there",
	"there is nothing to type",
	"the text has a line end or a control code in it",
	"it is not known where the cursor was",
	"not sure whether it arrived",
	"no Rex app shows Lens",
	"the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again",
	"it is in front already, says Rex",
	"the pane did not come to the front",
	"the Rex app did not answer",
	"read what rex answered",
	"rex did not answer in time",
	"sending…",
	"Zoom",
	"Restore",
	"Follow",
	"typed, but not sent",
	"the box has more in it",
	"something else was asked",
	"nothing is recorded",
	"could not restart",
	"nothing is recorded any more",
	"debug: Lens writes down what it does in",
	"typing is off (LENS_DRY)",
}
