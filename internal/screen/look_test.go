package screen

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/world/reference"
)

// likeThePrototype is what the prototype on the branch prototype/look shows, at the same moment of its motion.
func likeThePrototype() View {
	var p core.Picture
	at := time.Date(2026, 1, 1, 15, 41, 0, 0, time.UTC)
	p.Now = at
	p.Sessions.Set([]core.Session{
		{ID: "a", Name: "storefront", State: core.Asking, Want: "has a question", Last: "What should the empty cart show?", Since: at.Add(-2 * time.Minute)},
		{ID: "b", Name: "shop-api", State: core.Asking, Want: "wants permission", Last: "npm run migrate", Since: at.Add(-2 * time.Minute)},
		{ID: "c", Name: "docs-site", State: core.Working, Last: "The search page now loads in half the time.", Since: at.Add(-4 * time.Minute)},
	}, nil, at)
	for _, r := range []struct {
		name           string
		trees, changed int
		pulls          []core.Pull
	}{
		{"docs-site", 1, 0, nil},
		{"shop-api", 3, 1, []core.Pull{{Ref: core.Ref{Kind: core.RefIssue, Name: "acme/shop-api#42"}, Number: 42, Title: "fix: keep the cart after signing in", Stage: core.Ready, State: "can be merged"}}},
		{"storefront", 4, 1, []core.Pull{
			{Ref: core.Ref{Kind: core.RefIssue, Name: "acme/storefront#87"}, Number: 87, Title: "feat: show delivery dates at checkout", Stage: core.Running, State: "2 checks running", Checks: 6, Done: 5},
			{Ref: core.Ref{Kind: core.RefIssue, Name: "acme/storefront#81"}, Number: 81, Title: "chore: update the icon set", Stage: core.Failing, State: "1 check failing"}}},
	} {
		x := core.Repo{Name: r.name, Dir: r.name}
		trees := make([]core.Tree, r.trees)
		for i := range r.changed {
			trees[i].Changed = 1
		}
		x.Trees.Set(trees, nil, at)
		x.Pulls.Set(r.pulls, nil, at)
		p.Repos = append(p.Repos, x)
	}
	p.Mentions.Set([]core.Mention{
		{Text: "#42", Ref: core.Ref{Kind: core.RefIssue, Name: "#42"}}, {Text: "#81", Ref: core.Ref{Kind: core.RefIssue, Name: "#81"}},
		{Text: "cart/empty.tsx:18", Ref: core.Ref{Kind: core.RefFile, Name: "cart/empty.tsx", Line: 18}}, {Text: "checkout.md", Ref: core.Ref{Kind: core.RefFile, Name: "checkout.md"}},
	}, nil, at)
	return View{Picture: p, Can: core.Abilities{core.Zoom: "", core.Follow: ""}, Follow: true, CellW: 8, CellH: 16, Beat: 200}
}

// prototype reads a saved frame of the prototype.
func prototype(t *testing.T, name string, w, h int) reference.Screen {
	t.Helper()
	b, err := os.ReadFile("testdata/look/" + name + ".ansi")
	if err != nil {
		t.Fatal(err)
	}
	term := reference.NewTerminal(w, h)
	if _, err := term.Write([]byte(strings.ReplaceAll(strings.TrimRight(string(b), "\n"), "\n", "\r\n"))); err != nil {
		t.Fatal(err)
	}
	return term.Screen()
}

func cellOf(c Cell) reference.Cell {
	hex := func(c Color) string {
		if c.Kind == Default {
			return ""
		}
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return reference.Cell{Text: c.Text, FG: hex(c.FG), BG: hex(c.BG), Bold: c.Bold, Dim: c.Dim, Italic: c.Italic, Underline: c.Underline}
}

// same compares an area cell by cell. The looks of an empty cell are only its background.
func same(t *testing.T, f *Frame, want reference.Screen, x0, y0, x1, y1 int) {
	t.Helper()
	wrong := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			got, w := cellOf(f.Rows[y][x]), want.Cells[y][x]
			for _, c := range []*reference.Cell{&got, &w} {
				if c.Text == "" {
					c.Text = " "
				}
				if c.Text == " " {
					c.Style = reference.Style{BG: c.BG}
				}
			}
			if got != w {
				if wrong++; wrong <= 12 {
					t.Errorf("row %d, column %d: got %+v, want %+v", y, x, got, w)
				}
			}
		}
	}
	if wrong > 0 {
		t.Errorf("%d cells differ. Lens draws\n%s", wrong, f)
	}
}

// sameBar compares the looks of each button and of the rule above it. The prototype has two more, Up and Down, so the
// places differ.
func sameBar(t *testing.T, f *Frame, want reference.Screen) {
	t.Helper()
	line := func(at func(x int) reference.Cell) (s string) {
		for x := range f.W {
			s += cmp.Or(at(x).Text, " ")
		}
		return s
	}
	y, end := f.H-2, 0
	ours := line(func(x int) reference.Cell { return cellOf(f.Rows[y][x]) })
	theirs := line(func(x int) reference.Cell { return want.Cells[y][x] })
	if got := strings.Fields(ours); !slices.Equal(got, []string{"Back", "Next", "Home", "Zoom", "Follow"}) {
		t.Errorf("the bar has %q", got)
	}
	for name := range strings.FieldsSeq(ours) {
		a, b := strings.Index(ours, name), strings.Index(theirs, strings.Replace(name, "Zoom", "Full", 1)) // the prototype calls it so
		for _, up := range []int{0, 2} {                                                                   // the name, and the rule
			for i := range name {
				got, w := cellOf(f.Rows[y-up][a+i]), want.Cells[y-up][b+i]
				if name == "Zoom" && up == 0 {
					got.Text, w.Text = "", ""
				}
				if got != w {
					t.Errorf("%s at %d columns: got %+v, want %+v", name, f.W, got, w)
				}
			}
		}
	}
	for _, b := range f.Taps { // side by side, over the whole width
		if b.Bar && b.Do.Kind != Confirm {
			end = max(end, b.X+b.W)
			if b.W < (f.W-2)/5-2 || b.W > (f.W-2)/5+2 {
				t.Errorf("%q is %d of %d columns wide", b.Do.Kind, b.W, f.W)
			}
		}
	}
	if end < f.W-2 {
		t.Errorf("the bar ends at column %d of %d", end, f.W)
	}
}

func TestHomeIsAsInThePrototype(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{50, 66}, {66, 66}, {95, 50}} {
		t.Run(fmt.Sprint(size[0]), func(t *testing.T) {
			t.Parallel()
			w, h := size[0], size[1]
			f := Draw(likeThePrototype(), w, h)
			want := prototype(t, fmt.Sprintf("home-%d", w), w, h)
			row := func(lines []string, heading string) int {
				y := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, heading) })
				if y < 0 {
					t.Fatalf("there is no %s:\n%s", heading, strings.Join(lines, "\n"))
				}
				return y
			}
			ours, theirs := strings.Split(f.String(), "\n"), want.Lines()
			// The sum in the header is not that of the prototype any more (LENS-69). The name is, and so is the button that quits,
			// which at 66 columns was one row higher.
			name, sum, button := 7, 1, 0
			if w >= 60 {
				name, sum, button = 21, 3, 1
			}
			same(t, f, want, 0, 0, name, sum)
			if w != 66 {
				same(t, f, want, w-9, button, w, button+1)
			}
			same(t, f, want, 0, sum, w, row(ours, "WAITING ON YOU")+1)
			sameBar(t, f, want)
			// The cards of pull requests (LENS-54) and of sessions (LENS-55) are not those of the prototype any more, and may
			// be taller, and neither are those of the worktrees (LENS-66). Their headings are. The mentions are lines and chips now
			// (LENS-67).
			all := want.Cells
			for _, name := range []string{"PULL REQUESTS", "SESSIONS", "WORKTREES"} {
				at, down := row(ours, name), row(ours, name)-row(theirs, name)
				want.Cells = slices.Concat(make([][]reference.Cell, max(0, down)), all[max(0, -down):])
				same(t, f, want, 0, at, w, min(at+1, h-4, at+h-row(theirs, name)-4))
			}
			want.Cells = all
			if len(f.Pictures) != 5 {
				t.Errorf("there are %d icons", len(f.Pictures))
			}
		})
	}
}

// asking is the question that the prototype shows.
func asking() View {
	v := likeThePrototype()
	r := []core.Record{{ID: "1", State: core.Asking, PID: 1}}
	s := v.Picture.Sessions.Value[0]
	s.Folder, s.PID = "/h/dev/storefront", 1
	v.Can = core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
	v.Picture.Sessions.Value = append(core.Place([]core.Session{s}, []core.Pane{{ID: "p", PIDs: []int{1}, Records: r}}, v.Can), v.Picture.Sessions.Value[1:]...)
	q := core.Prompt{
		Request: "What should the empty cart show?",
		Answers: []core.Answer{{Key: "1", Text: "Products they might like", More: "Based on what they looked at last"}, {Key: "2", Text: "Their last order", More: "One tap to buy it again"}, {Key: "3", Text: "A friendly message", More: "Quickest to build"}},
		ByHand:  []string{"Type something else"}, Blank: core.Blank{Name: "Type something else", Key: "4"},
	}
	q.Seen.Before, q.Seen.After = r, r
	v.Picture.Prompts = map[string]core.Prompt{"a": q}
	v.Session, v.Home, v.Back = "a", "/h", true
	return v
}

// The page of a session has a look of its own. The bar below it is that of the prototype.
func TestTheBarBelowAQuestionIsAsInThePrototype(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{50, 66}, {66, 66}, {95, 50}} {
		w, h := size[0], size[1]
		v := asking()
		v.Can[core.Focus] = "not here" // the prototype has no button that goes to the pane
		v.Chosen, v.Beat = "2", 0
		f, want := Draw(v, w, h), prototype(t, fmt.Sprintf("question-%d", w), w, h)
		sameBar(t, f, want)
	}
}

// The user writes in the card of the question, and sees all of the question and of the words.
func TestWritingIsInTheCard(t *testing.T) {
	t.Parallel()
	v := asking()
	q := v.Picture.Prompts["a"]
	v.Answers, v.Writing = &q, &Field{Before: "both of them"}
	f := Draw(v, 50, 44)
	for _, want := range []string{"○ Their last order", "✎ Type something else", "both of them", "Choose what you wrote"} {
		if !strings.Contains(f.String(), want) {
			t.Errorf("%q is not there:\n%s", want, f)
		}
	}
	if !slices.ContainsFunc(f.Taps, func(a Tap) bool {
		return a.Do.Kind == Confirm && a.Do.Answer == "both of them" && a.Do.Prompt == q.ID()
	}) {
		t.Errorf("it cannot be sent: %+v", f.Taps)
	}
	if v.Writing.Before = strings.Repeat("many words ", 60); strings.Contains(Draw(v, 50, 30).String(), "✎ Type") {
		t.Error("the card does not fit, so the field has to be below")
	}
}

func TestANoteIsNotCutToKeepItsMargin(t *testing.T) {
	t.Parallel()
	v := likeThePrototype()
	v.Note = strings.Repeat("x", 48)
	if f := Draw(v, 50, 44); !strings.Contains(f.String(), v.Note) {
		t.Errorf("it is cut:\n%s", f)
	}
}

// The question before Lens ends is the prototype's too. Around it nothing can be tapped any more.
func TestTheQuestionBeforeQuittingIsAsInThePrototype(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{50, 66}, {95, 50}} {
		w, h := size[0], size[1]
		v := likeThePrototype()
		v.Beat, v.Quitting, v.QuitAt = 30, true, 1
		f := Draw(v, w, h)
		x, y := (w-40)/2, (h-10)/2
		same(t, f, prototype(t, fmt.Sprintf("quit-%d", w), w, h), x, y, x+40, y+10)
		if len(f.Taps) != 2 || f.Taps[0].Do.Kind != Stay || f.Taps[1].Do.Kind != Quit || len(f.Pictures) != 0 {
			t.Errorf("got %d pictures and the taps %+v", len(f.Pictures), f.Taps)
		}
		if c := f.Rows[2][4]; c.FG != behind || c.BG != (Color{}) {
			t.Errorf("behind it is %+v", c)
		}
	}
}

func TestQuittingWorksAtEverySize(t *testing.T) {
	t.Parallel()
	odd := asks
	odd.Name = strings.Repeat("日本", 40)
	for w := range 121 {
		for h := range 30 {
			f := Draw(View{Picture: picture(odd), Quitting: true}, w, h)
			for y, r := range f.Rows {
				n := 0
				for _, c := range r {
					n += Width(c.Text)
				}
				if n != w {
					t.Fatalf("at %d×%d row %d is %d wide", w, h, y, n)
				}
			}
			if w < 20 || h < 6 {
				continue
			}
			if has(t, f, "Quit Lens?", "Stay", "Quit"); len(f.Taps) != 2 {
				t.Fatalf("at %d×%d: %+v", w, h, f.Taps)
			}
			for _, a := range f.Taps {
				if a.W < 5 || a.H < 1 || a.X < 0 || a.Y < 0 || a.X+a.W > w || a.Y+a.H > h {
					t.Fatalf("at %d×%d: the button %+v", w, h, a)
				}
			}
		}
	}
}

// While something moves, a tap works where the thing is going to be, so nothing jumps away from under a finger.
func TestWhatMovesIsTappedWhereItGoes(t *testing.T) {
	t.Parallel()
	still := Draw(likeThePrototype(), 50, 66)
	var texts []string
	for beat := 1; beat < 40; beat++ {
		v := likeThePrototype()
		v.Entered, v.Beat = 1, beat
		f := Draw(v, 50, 66)
		if fmt.Sprint(f.Taps) != fmt.Sprint(still.Taps) {
			t.Fatalf("after %d frames the taps are elsewhere:\n%v\n%v", beat, f.Taps, still.Taps)
		}
		texts = append(texts, f.String())
	}
	if texts[0] == texts[10] || !strings.Contains(texts[0], "           ╭") {
		t.Errorf("the cards do not come in:\n%s", texts[0])
	}
}

// The bar of running checks comes in with its card, so a part of it is still beyond the edge of the pane.
func TestTheBarOfRunningChecksComesIn(t *testing.T) {
	t.Parallel()
	for _, full := range []float64{0, 0.5, 1} {
		for _, w := range []int{20, 46, 50, 89, 95} {
			for beat := 1; beat < 40; beat++ {
				v := likeThePrototype()
				v.Filled = map[core.Ref]float64{{Kind: core.RefIssue, Name: "acme/storefront#87"}: full}
				v.Moves, v.Entered, v.Beat = true, 1, beat
				Draw(v, w, 40)
			}
		}
	}
}

func TestAPageSlidesIn(t *testing.T) {
	t.Parallel()
	v := View{Picture: picture(works), Session: works.ID, Back: true}
	still := Draw(v, 50, 40)
	v.Slide = 20
	f := Draw(v, 50, 40)
	if got, want := strings.Split(f.String(), "\n"), strings.Split(still.String(), "\n"); got[1] != strings.Repeat(" ", 20)+string([]rune(want[1])[:30]) || got[37] != want[37] {
		t.Errorf("the page is not 20 columns away, or the bar moved too:\n%s", f)
	}
	if fmt.Sprint(f.Taps) != fmt.Sprint(still.Taps) {
		t.Error("the taps moved")
	}
	for slide := range 60 { // also with half of a wide character at the edge
		v.Picture, v.Slide = picture(core.Session{ID: works.ID, Name: strings.Repeat("日", 40)}), slide
		for y, r := range Draw(v, 50, 40).Rows {
			n := 0
			for _, c := range r {
				n += Width(c.Text)
			}
			if n != 50 {
				t.Fatalf("at %d row %d is %d wide", slide, y, n)
			}
		}
	}
}

func TestAToastFades(t *testing.T) {
	t.Parallel()
	v := View{Picture: picture(works), Toast: "sent to shop: Yes", Toasted: 10, Beat: 10}
	f := Draw(v, 50, 40)
	has(t, f, "✓ sent to shop: Yes")
	at := func(f *Frame) Color { return f.Rows[35][20].FG }
	if v.Beat = 80; at(f) != good || at(Draw(v, 50, 40)) == good {
		t.Errorf("it is %+v at first, and later %+v", at(f), at(Draw(v, 50, 40)))
	}
	if v.Beat = 10 + ToastBeats; strings.Contains(Draw(v, 50, 40).String(), "sent to") {
		t.Error("it stays")
	}
	v.Beat, v.Note = 10, "what went wrong"
	if f := Draw(v, 50, 40); strings.Contains(f.String(), "sent to") {
		t.Errorf("it hides a note:\n%s", f)
	}
}

func TestTheBarOfRunningChecks(t *testing.T) {
	t.Parallel()
	count := func(v View) (n int) {
		full := map[Color]bool{}
		for _, r := range Draw(v, 50, 66).Rows {
			for _, c := range r {
				if c.Text == "▄" && c.FG != track {
					n++
					full[c.FG] = true
				}
			}
		}
		return n
	}
	v := likeThePrototype()
	want := count(v)
	v.Filled = map[core.Ref]float64{{Kind: core.RefIssue, Name: "acme/storefront#87"}: 0.25}
	if got := count(v); got >= want || got == 0 {
		t.Errorf("%d are full on its way to %d", got, want)
	}
}

// The colours of the bar travel with those of the name. With motion off, it stands still.
func TestTheBarOfRunningChecksMoves(t *testing.T) {
	t.Parallel()
	bar := func(full float64, beat int, moves bool) (out []Color) {
		v := likeThePrototype()
		v.Filled = map[core.Ref]float64{{Kind: core.RefIssue, Name: "acme/storefront#87"}: full}
		v.Beat, v.Moves = beat, moves
		for _, r := range Draw(v, 50, 66).Rows {
			for _, c := range r {
				if c.Text == "▄" {
					out = append(out, c.FG)
				}
			}
		}
		return out
	}
	lit := func(row []Color) (n int) {
		for _, c := range row {
			if c != track {
				n++
			}
		}
		return n
	}
	for _, full := range []float64{0, 0.5} {
		if a, b := bar(full, 10, false), bar(full, 40, false); !slices.Equal(a, b) {
			t.Errorf("%v full: it moves with motion off", full)
		}
		if a, b := bar(full, 10, true), bar(full, 40, true); slices.Equal(a, b) || lit(a) != lit(b) {
			t.Errorf("%v full: it stands still, or %d are lit and then %d", full, lit(a), lit(b))
		}
	}
	if n, still := lit(bar(0, 10, true)), lit(bar(0, 10, false)); n < 3 || still != 0 {
		t.Errorf("nothing is full: %d are lit while it moves, and %d while it stands", n, still)
	}
	if a, b := lit(bar(0.5, 10, true)), lit(bar(0.5, 10, false)); a != b {
		t.Errorf("half full: %d are lit while it moves, and %d while it stands", a, b)
	}
	name := func(beat int) Color { return darker(shade(0, 16, beat), barDim) }
	if got := bar(0.5, 25, true)[0]; got != name(25) {
		t.Errorf("it begins with %+v, and the name with %+v", got, name(25))
	}
}

func TestTheHeaderLeavesOutWhatIsZero(t *testing.T) {
	t.Parallel()
	v := likeThePrototype()
	for i := range v.Picture.Repos {
		v.Picture.Repos[i].Pulls.Set(nil, nil, v.Picture.Now)
	}
	if text := Draw(v, 95, 50).String(); strings.Contains(text, "ready to merge") || !strings.Contains(text, "1 session working") {
		t.Errorf("got\n%s", text)
	}
}

// Of two cards beside each other the lower one shows more of its question, instead of empty rows.
func TestATextUsesTheHeightOfItsCard(t *testing.T) {
	t.Parallel()
	v := likeThePrototype()
	list := v.Picture.Sessions.Value
	list[0].Last = strings.Repeat("What should the empty cart show to a guest? ", 6)
	list[1].NoTyping = strings.Repeat("it is not certain which pane is its own, ", 3)
	f := Draw(v, 95, 50)
	lines := strings.Split(f.String(), "\n")
	for y := range lines {
		if strings.Contains(lines[y], "● storefront") {
			for lines[y] = ""; !strings.Contains(lines[y], "answer ›"); y++ {
				if r := []rune(lines[y]); len(r) > 45 && strings.Trim(string(r[2:45]), " │") == "" {
					t.Fatalf("row %d of the card is empty:\n%s", y, f)
				}
			}
			return
		}
	}
	t.Fatalf("no card:\n%s", f)
}

// The way to the pane is no answer: it stands with the buttons, which do not scroll.
func TestGoToPaneIsNoAnswer(t *testing.T) {
	t.Parallel()
	for _, w := range []int{30, 50, 95} {
		f := Draw(asking(), w, 50)
		var last, pane Tap
		for _, a := range f.Taps {
			switch a.Do.Kind {
			case Choose, Write:
				last = a
			case GoToPane:
				pane = a
			}
		}
		if pane.W == 0 || !pane.Bar || last.W == 0 || last.Bar || pane.Y < last.Y+last.H {
			t.Errorf("at %d columns it is at %+v, and the last answer at %+v", w, pane, last)
		}
	}
}

// A header takes the rows it needs, and leaves the page the rest.
func TestAHeaderIsNotCut(t *testing.T) {
	t.Parallel()
	d := core.Document{Title: "A title with more words than one row has", Sub: "its place, which is long too · and what is known about it", Text: says("the text").Text}
	f := Draw(View{Doc: &d}, 34, 40)
	if got := strings.Join(strings.Fields(f.String()), " "); !strings.Contains(got, d.Title+" "+d.Sub) || !strings.Contains(got, "the text") {
		t.Errorf("it is cut:\n%s", f)
	}
	d.Title = strings.Repeat("words ", 200)
	for h := 18; h < 50; h++ {
		if f := Draw(View{Doc: &d}, 34, h); !strings.Contains(f.String(), "the text") {
			t.Fatalf("at %d rows there is only the title:\n%s", h, f)
		}
	}
}
