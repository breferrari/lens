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

func TestThePageOfATaskToVerify(t *testing.T) {
	t.Parallel()
	b := parcels()
	k := b.Tasks[2]
	k.Moved = now.Add(-3 * time.Hour)
	var brief core.Brief
	for _, c := range k.Criteria {
		brief.Criteria = append(brief.Criteria, say1(c.Text))
	}
	v := View{Picture: withBoards(picture(), b), Doc: &core.Document{Title: k.Title, Board: &b, Task: &k, Brief: &brief}, Back: true}
	has(t, Draw(v, 95, 40), "┃ ○ SHOP-3 Print a label", " to verify 3 h ")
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
