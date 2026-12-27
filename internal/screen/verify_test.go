package screen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// tried is a board that has a status for what is built and waits for somebody's try.
func tried(name string, list ...core.Task) core.Board {
	return core.Join("/"+name, name, []core.Copy{{Tree: core.Tree{Folder: "/" + name}, Statuses: []string{"To Do", "In Progress", "To verify", "Done"}, Tasks: list}})
}

// toTry is a task that is built, with what is left to try.
func toTry(id, title, try string) core.Task {
	t := job(id, "To verify", title, 2, 3)
	t.Criteria[2].Text = try
	return t
}

func parcels() core.Board {
	return tried("shop",
		job("SHOP-1", "To Do", "Weigh a parcel", 0, 2),
		job("SHOP-2", "In Progress", "Keep the basket when somebody signs in", 1, 3),
		toTry("SHOP-3", "Print a label", "A label comes out of the printer in the shop"),
		toTry("SHOP-4", "Scan a parcel with the camera of a phone", "A phone reads the code of a parcel in the dark"),
		job("SHOP-5", "Done", "Say that a basket is empty", 1, 1))
}

func TestTheCardHasWhatIsToVerify(t *testing.T) {
	t.Parallel()
	b := parcels()
	for _, w := range []int{46, 95, 110, 137, 288} {
		f, rows, x, _ := onHome(t, picture(), b, w)
		text := strings.Join(rows, "\n")
		inOrder(t, f, "TO VERIFY  2", "○ SHOP-3 Print a label · A label", "○ SHOP-4 Scan a", " · A phone", "IN PROGRESS  1", "◐ SHOP-2 Keep", "next: Criterion 2", "TO DO  1")
		if strings.Count(text, "SHOP-3") != 1 || strings.Count(text, "SHOP-4") != 1 || strings.Contains(text, "2 of 3 checked") {
			t.Errorf("at %d columns they have more than a line each:\n%s", w, text)
		}
		at := slices.IndexFunc(rows, func(l string) bool { return strings.Contains(l, "SHOP-3") })
		if !strings.Contains(rows[at+1], "SHOP-4") {
			t.Errorf("at %d columns something is between them:\n%s", w, text)
		}
		if got := does1(t, f, "SHOP-3 Print"); got != openTask(b, b.Tasks[2]) {
			t.Errorf("the line does %+v", got)
		}
		if got := does1(t, f, "A label"); got != openTask(b, b.Tasks[2]) {
			t.Errorf("what is to be tried does %+v", got)
		}
		for i, l := range rows { // nothing runs over the edge
			if cells := []rune(l); len(cells) > x && !strings.Contains(l, "│") {
				t.Errorf("at %d columns row %d has no edge: %s", w, i, l)
			}
		}
	}
}

// Where there is room, nothing of a line is cut. Where there is none, both the title and the try have some of it.
func TestALineToVerifyFits(t *testing.T) {
	t.Parallel()
	f, _, _, _ := onHome(t, picture(), parcels(), 110)
	has(t, f, "SHOP-4 Scan a parcel with the camera of a phone · A phone reads the code of a parcel in the dark")
	long := toTry("A-1", strings.Repeat("a long title ", 30), strings.Repeat("much to try ", 30))
	_, rows, _, _ := onHome(t, picture(), tried("shop", long), 46)
	if text := strings.Join(rows, "\n"); strings.Count(text, "…") != 2 || !strings.Contains(text, "A-1 a long title") || !strings.Contains(text, " · much to try") {
		t.Errorf("got\n%s", text)
	}
}

// What is not known is left out: a task whose criteria are all met, or that has none, is its number and its title.
func TestATaskWithNothingLeftToTry(t *testing.T) {
	t.Parallel()
	_, rows, _, _ := onHome(t, picture(), tried("shop", job("A-1", "To verify", "All met", 2, 2), job("A-2", "to verify", "None", 0, 0)), 95)
	for _, want := range []string{"○ A-1 All met", "○ A-2 None"} {
		if !slices.ContainsFunc(rows, func(l string) bool { return strings.Contains(l, want+"  ") }) {
			t.Errorf("there is no line with only %q:\n%s", want, strings.Join(rows, "\n"))
		}
	}
}

func TestWhatIsToVerifyIsCountedApart(t *testing.T) {
	t.Parallel()
	ask := job("SHOP-6", "To Do", "Ask", 0, 1)
	ask.Asks = []core.Question{{Text: "Now?"}}
	quietly := parcels()
	asking := tried("shop", append(slices.Clone(quietly.Tasks), ask)...)
	for w, want := range map[int][]string{
		110: {"○ 2 tasks to verify  ◐ 1 task in progress", " 1 waits on you · 2 to verify · 1 in progress", "2 to do · 1 in progress · 2 to verify · 1 done"},
		60:  {"○ 2 tasks to verify  ◐ 1 in progress", " 1 waits on you · 2 to verify · 1 in progress", "2 to do · 1 in progress · 2 to verify · 1 done"},
		46:  {"─ 1 waits on you · 2 to verify\n", "2 to do · 1 in progress · 2 to verify", "1 done"}, // what does not fit is not there, or in the next row
	} {
		f := Draw(View{Picture: withBoards(picture(), asking)}, w, 90)
		has(t, f, want...)
		if strings.Contains(f.String(), "● 3 waiting") || !strings.Contains(f.String(), "WAITS ON YOU  1") {
			t.Errorf("they are among those that wait on the user:\n%s", f)
		}
	}
	has(t, Draw(View{Picture: withBoards(picture(), quietly)}, 46, 90), "nothing waiting", "✓ Nothing", "─ 2 to verify · 1 in progress")
	for w, want := range map[int]string{46: "shop: 1 in progress · 2 to verify", 95: "shop: 1 to do · 1 in progress · 2 to verify · 1 done"} {
		f := Draw(View{Picture: withBoards(picture(), quietly)}, w, 14)
		has(t, f, want)
		if strings.Contains(f.String(), "…") {
			t.Errorf("a number is cut:\n%s", f)
		}
	}
}

// A question waits on the user wherever its task stands.
func TestAQuestionOnATaskToVerifyWaits(t *testing.T) {
	t.Parallel()
	k := toTry("A-1", "Print a label", "A label comes out")
	k.Asks = []core.Question{{Text: "Which printer?"}}
	f, rows, _, _ := onHome(t, picture(), tried("shop", k), 95)
	has(t, f, "WAITS ON YOU  1", "● A-1 Print a label", "Which printer?")
	if text := strings.Join(rows, "\n"); strings.Contains(text, "TO VERIFY") || strings.Count(text, "A-1") != 1 {
		t.Errorf("it is there twice:\n%s", text)
	}
}

func TestTheBarHasAPartToVerify(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 110} {
		f, _, x, y := onHome(t, picture(), parcels(), w)
		var parts []Color
		for _, c := range f.Rows[y+1][x:] {
			if c.Text == "▄" && !slices.Contains(parts, c.FG) {
				parts = append(parts, c.FG)
			}
		}
		if want := []Color{track, calm, blue, good}; !slices.Equal(parts, want) {
			t.Errorf("at %d columns the parts are %v, want %v", w, parts, want)
		}
	}
}

func TestTheBoardHasTheColumnToVerify(t *testing.T) {
	t.Parallel()
	b := parcels()
	for _, w := range []int{46, 110} {
		f := Draw(onBoard(b, 2), w, 40)
		has(t, f, "To Do 1", "In Progress 1", "To verify 2", "Done 1", "○ SHOP-3", "Print a label", "○ SHOP-4", "2 of 3 checked")
		if strings.Contains(f.String(), "SHOP-2") {
			t.Errorf("it has another column too:\n%s", f)
		}
		if got := does1(t, f, "To verify 2"); got != (Action{Kind: OpenColumn, Page: 2}) {
			t.Errorf("its button does %+v", got)
		}
	}
}

// trying is the page of SHOP-3, which waits for somebody's try, with a Backlog.md that can change it.
func trying(change func(*core.Task)) View {
	k := toTry("SHOP-3", "Print a label", "A label comes out of the printer in the shop")
	k.Path, k.Moved = "/shop/backlog/tasks/shop-3 - x.md", now.Add(-3*time.Hour)
	for i := range k.Criteria {
		k.Criteria[i].Place = i + 1
	}
	if change != nil {
		change(&k)
	}
	b := tried("shop", k)
	k = b.Tasks[0]
	brief := core.Brief{Text: []core.Paragraph{say1("Description"), say1("People write labels by hand.")}}
	for _, c := range k.Criteria {
		brief.Criteria = append(brief.Criteria, say1(c.Text))
	}
	return View{Picture: withBoards(picture(), b), Doc: &core.Document{Title: k.Title, Board: &b, Task: &k, Brief: &brief}, Back: true, Edits: true}
}

var (
	itWorks = core.Edit{Kind: core.TickCriterion, Task: "SHOP-3", Path: "/shop/backlog/tasks/shop-3 - x.md", At: 3, Text: "A label comes out of the printer in the shop",
		To: "Done", From: "To verify", Since: now.Add(-3 * time.Hour).UTC()}
	itFails = core.Edit{Kind: core.FailedTry, Task: itWorks.Task, Path: itWorks.Path, At: 3, Text: itWorks.Text, To: "In Progress", From: "To verify", Since: itWorks.Since}
)

var tryWidths = []int{46, 50, 104, 137, 288}

// flat is the text of a frame without its edges and line ends.
func flat(f *Frame) string {
	return strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┃", " ").Replace(f.String())), " ")
}

func TestThePageOfATaskToVerifySaysThatItWaitsForYou(t *testing.T) {
	t.Parallel()
	for _, w := range tryWidths {
		f := Draw(trying(nil), w, 60)
		inOrder(t, f, "┃ ○ SHOP-3 Print a", " waits for your try ", "to verify 3 h", "YOUR TRY", "A label comes out")
		for _, want := range []string{
			"YOUR TRY A label comes out of the printer in the shop If it works, it is ticked and SHOP-3 is Done. If it does not, you write what you saw, and SHOP-3 goes back to In Progress.",
			"try this",
		} {
			if !strings.Contains(flat(f), want) {
				t.Errorf("at %d columns there is no %q:\n%s", w, want, f)
			}
		}
		if strings.Contains(f.String(), "next") {
			t.Errorf("at %d columns what is to be tried is called next:\n%s", w, f)
		}
		y := slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool { return strings.Contains(l, "YOUR TRY") })
		if got := f.At(4, y); got != nil {
			t.Errorf("the box does %+v", got.Do)
		}
	}
	f := Draw(trying(func(k *core.Task) { k.Criteria[1].Checked = false }), 50, 60)
	if text := flat(f); !strings.Contains(text, "YOUR TRY Criterion 2 If it works, it is ticked, and 1 more is left to try. If it does not") {
		t.Errorf("it does not say what is left:\n%s", f)
	}
}

func TestTheAnswersToATry(t *testing.T) {
	t.Parallel()
	for _, w := range tryWidths {
		for _, h := range []int{24, 40, 60} {
			v := trying(nil)
			f := Draw(v, w, h)
			if got := does1(t, f, "It works"); got != (Action{Kind: Choose, Edit: itWorks}) {
				t.Errorf("at %d columns it works does %+v", w, got)
			}
			if got := does1(t, f, "It does not"); got != (Action{Kind: Write, Edit: itFails}) {
				t.Errorf("at %d columns it does not does %+v", w, got)
			}
			var buttons []Tap
			for _, x := range f.Taps {
				if x.Bar && x.Do.Edit != (core.Edit{}) {
					buttons = append(buttons, x)
				}
			}
			if len(buttons) != 2 || buttons[0].Y != buttons[1].Y || w < 90 && min(buttons[0].W, buttons[1].W) < w/2-2 || h >= 30 && buttons[0].H != 3 {
				t.Fatalf("at %d columns and %d rows they are not two whole buttons beside each other: %+v", w, h, buttons)
			}

			// The first tap says what the second one does, and nothing moves.
			v.Marked = itWorks
			g := Draw(v, w, h)
			has(t, g, "Tap again: Done")
			if got := does1(t, g, "Tap again: Done"); got != (Action{Kind: Confirm, Edit: itWorks}) {
				t.Errorf("a second tap does %+v", got)
			}
			same := len(f.Taps) == len(g.Taps)
			for i := 0; same && i < len(f.Taps); i++ {
				a, b := f.Taps[i], g.Taps[i]
				same = a.X == b.X && a.Y == b.Y && a.W == b.W && a.H == b.H
			}
			if !same {
				t.Errorf("at %d columns and %d rows something moved:\n%s\n%s", w, h, f, g)
			}

			// While it is made, no tap does it again.
			for _, e := range []core.Edit{itWorks, itFails} {
				v.Marked, v.Editing = core.Edit{}, e
				g = Draw(v, w, h)
				has(t, g, map[core.EditKind]string{core.TickCriterion: "ticking…", core.FailedTry: "noting…"}[e.Kind])
				if slices.ContainsFunc(g.Taps, func(x Tap) bool { return x.Do.Edit != core.Edit{} }) {
					t.Errorf("something can be changed meanwhile: %+v", g.Taps)
				}
			}
		}
	}
}

// The card of what is to be tried does what the button does, so the task is Done after either.
func TestTheCardOfATryIsItsButton(t *testing.T) {
	t.Parallel()
	for _, w := range tryWidths {
		v := trying(nil)
		if got := does1(t, Draw(v, w, 60), "○ A label comes"); got != (Action{Kind: Choose, Edit: itWorks}) {
			t.Errorf("at %d columns the card does %+v", w, got)
		}
		v.Marked = itWorks
		has(t, Draw(v, w, 60), "tap again to tick it, then Done")
	}
}

func TestWhatFailedIsWrittenInTheField(t *testing.T) {
	t.Parallel()
	for _, w := range tryWidths {
		v := trying(nil)
		v.Writing, v.Replies = &Field{}, &itFails
		f := Draw(v, w, 40)
		inOrder(t, f, "YOUR TRY", "A label comes out", "what did you see?")
		if slices.ContainsFunc(f.Taps, func(x Tap) bool { return x.Do.Kind == Confirm }) {
			t.Error("nothing can be sent")
		}
		v.Writing = &Field{Before: "The label is ", After: "blank"}
		f = Draw(v, w, 40)
		inOrder(t, f, "YOUR TRY", "The label is blank", "Note it on SHOP-3", "Enter sends it")
		noted := itFails
		noted.Words = "The label is blank"
		if got := does1(t, f, "Note it on SHOP-3"); got != (Action{Kind: Confirm, Edit: noted}) {
			t.Errorf("the button that sends does %+v", got)
		}
		if !strings.Contains(flat(f), "Note it on SHOP-3, back to In Progress") {
			t.Errorf("it does not say where the task goes:\n%s", f)
		}
	}
}

// Somebody ticked all of it elsewhere, or it never had criteria. There is still somebody to say that it works.
func TestATryWithoutACriterion(t *testing.T) {
	t.Parallel()
	finish, failed := itWorks, itFails
	finish.Kind, finish.At, finish.Text, failed.At, failed.Text = core.FinishTask, 0, "", 0, ""
	for says, change := range map[string]func(*core.Task){
		"YOUR TRY All criteria are met. If it works, SHOP-3 is Done.": func(k *core.Task) { k.Criteria[2].Checked = true },
		"YOUR TRY It has no criteria. If it works, SHOP-3 is Done.":   func(k *core.Task) { k.Criteria = nil },
	} {
		f := Draw(trying(change), 50, 60)
		if !strings.Contains(flat(f), says) {
			t.Errorf("there is no %q:\n%s", says, f)
		}
		if got := does1(t, f, "It works"); got != (Action{Kind: Choose, Edit: finish}) {
			t.Errorf("it works does %+v", got)
		}
		if got := does1(t, f, "It does not"); got != (Action{Kind: Write, Edit: failed}) {
			t.Errorf("it does not does %+v", got)
		}
	}
}

func TestWhyATryCannotBeAnswered(t *testing.T) {
	t.Parallel()
	for says, change := range map[string]func(*View){
		"Backlog.md is not installed, so Lens cannot take your answer":    func(v *View) { v.Edits = false },
		"Two tasks have this id, so Lens cannot take your answer":         func(v *View) { v.Doc.Task.Key = "SHOP-3 shop-3 - x.md" },
		"Backlog.md does not count this one, so Lens cannot take your an": func(v *View) { v.Doc.Task.Criteria[2].Place = 0 },
	} {
		for _, w := range tryWidths {
			v := trying(nil)
			change(&v)
			f := Draw(v, w, 60)
			if text := flat(f); !strings.Contains(text, "YOUR TRY A label comes out of the printer in the shop "+says) {
				t.Errorf("at %d columns it does not say %q:\n%s", w, says, f)
			}
			if text := f.String(); strings.Contains(text, "It works") || strings.Contains(text, "It does not") {
				t.Errorf("it has a button:\n%s", f)
			}
		}
	}
}

// A question goes first: only its button is green.
func TestATaskToVerifyWithAQuestion(t *testing.T) {
	t.Parallel()
	f := Draw(trying(func(k *core.Task) { k.Asks = []core.Question{{Number: 1, Text: "Which printer?"}} }), 50, 60)
	inOrder(t, f, " waits on you ", "IT ASKS YOU", "Which printer?", "YOUR TRY", "Answer the question", "It works", "It does not", "Open its file")
	green := func(text string) bool {
		for _, r := range f.Rows {
			var l strings.Builder
			for _, c := range r {
				l.WriteString(c.Text)
			}
			if at := strings.Index(l.String(), text); at >= 0 {
				return r[len([]rune(l.String()[:at]))].BG == darker(good, 0.55)
			}
		}
		return false
	}
	if !green("Answer the question") || green("It works") {
		t.Errorf("the wrong button is the thing to do:\n%s", f)
	}
}

// Every other task looks as before.
func TestOnlyATaskToVerifyIsTried(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"To Do", "In Progress", "Done", "Review"} {
		f := Draw(trying(func(k *core.Task) { k.Status = status }), 50, 60)
		for _, not := range []string{"your try", "YOUR TRY", "try this", "It works", "It does not"} {
			if strings.Contains(f.String(), not) {
				t.Errorf("a task that is %s says %q:\n%s", status, not, f)
			}
		}
	}
}

// A project that has the status and no task in it, or that calls it something else, looks as one without it.
func TestWithoutATaskToVerifyNothingChanges(t *testing.T) {
	t.Parallel()
	list := []core.Task{job("A-1", "To Do", "One", 0, 1), job("A-2", "In Progress", "Two", 1, 2), job("A-3", "Done", "Three", 1, 1)}
	plain := board("shop", "x", list...)
	plain.Trees = nil
	with := tried("shop", list...)
	with.Trees = nil
	for _, w := range []int{30, 46, 60, 110} {
		for _, h := range []int{12, 90} {
			a, b := Draw(View{Picture: withBoards(picture(), plain)}, w, h), Draw(View{Picture: withBoards(picture(), with)}, w, h)
			if !slices.EqualFunc(a.Rows, b.Rows, func(x, y []Cell) bool { return slices.Equal(x, y) }) {
				t.Errorf("at %d columns and %d rows:\n%s\nwant\n%s", w, h, b, a)
			}
		}
	}
	list[1].Status = "Review"
	b := core.Join("/shop", "shop", []core.Copy{{Statuses: []string{"To Do", "Review", "Done"}, Tasks: list}})
	f, rows, _, _ := onHome(t, picture(), b, 95)
	has(t, f, "IN PROGRESS  1", "1 to do · 1 in progress · 1 done", "next: Criterion 2")
	if text := strings.Join(rows, "\n"); strings.Contains(strings.ToLower(text), "verify") {
		t.Errorf("got\n%s", text)
	}
}
