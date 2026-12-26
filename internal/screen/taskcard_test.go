package screen

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// onHome draws the card of one project, and gives its rows.
func onHome(t *testing.T, p core.Picture, b core.Board, w int) (f *Frame, rows []string, x, y int) {
	t.Helper()
	f = Draw(View{Picture: withBoards(p, b)}, w, 90)
	all := strings.Split(f.String(), "\n")
	y = slices.IndexFunc(all, func(l string) bool { return strings.Contains(l, "board ›") })
	if y < 0 {
		t.Fatalf("there is no card:\n%s", f)
	}
	x = len([]rune(all[y][:strings.Index(all[y], "│")]))
	for _, l := range all[y:] {
		if strings.Contains(l, "╰") {
			break
		}
		rows = append(rows, l)
	}
	return f, rows, x, y
}

func TestTheCardOfTheTasks(t *testing.T) {
	t.Parallel()
	ask := job("A-3", "In Progress", "Show a map", 0, 2)
	ask.Asks = []core.Question{{Text: "Which map may it be?"}}
	early := job("A-9", "Done", "Weigh it", 1, 1)
	early.Moved = now.Add(-2 * time.Hour)
	old := job("A-10", "Done", "Before", 1, 1)
	old.Moved = now.Add(-50 * time.Hour)
	b := board("shop", "a-4-cart", job("A-1", "In Progress", "Nobody is on it", 0, 0), ask, job("A-4", "In Progress", "Keep the cart", 5, 7),
		job("A-5", "To Do", "First", 0, 2), job("A-6", "To Do", "Second", 0, 0), job("A-7", "To Do", "Third", 0, 0), job("A-8", "To Do", "Fourth", 0, 0), early, old)
	r := repo("shop", core.Pull{Number: 42, Stage: core.Failing, Branch: "a-4-cart"})
	r.Trees.Set([]core.Tree{{Folder: "/shop", Branch: "main", Main: true}, {Folder: "/shop.x", Branch: "a-4-cart"}}, nil, now)
	x := works
	x.Folder = "/work"
	p := picture(x)
	p.Repos = []core.Repo{r}
	for _, w := range []int{46, 95, 137, 288} {
		_, rows, _, _ := onHome(t, p, b, w)
		text := strings.Join(rows, "\n")
		at := 0
		for _, want := range []string{ // in this order
			"│ shop ", "board ›", "▄", "4 to do · 3 in progress · 2 done",
			"WAITS ON YOU  1", "● A-3 Show a map", "answer ›", "Which map may it be?", "0 of 2 checked",
			"IN PROGRESS  2", "◐ A-4 Keep the cart", "✗ #42", "▄ ", "5 of 7 checked", "◐ docs", "next: Criterion 6",
			"◐ A-1 Nobody is on it", "no criteria yet",
			"TO DO  3 of 4", "○ A-5 First", "0 of 2 ", "○ A-6 Second", "○ A-7 Third",
			"DONE TODAY  1", "✓ A-9 Weigh it", "2 h ago",
		} {
			i := strings.Index(text[at:], want)
			if i < 0 {
				t.Fatalf("at %d columns there is no %q, or not at its place:\n%s", w, want, text)
			}
			at += i + len(want)
		}
		for _, not := range []string{"A-8", "A-10", "…"} {
			if strings.Contains(text, not) {
				t.Errorf("at %d columns there is %q:\n%s", w, not, text)
			}
		}
		if n := strings.Count(text, "answer ›"); n != 1 {
			t.Errorf("%d tasks wait on the user:\n%s", n, text)
		}
	}
}

// A title may say that it waits on somebody. Only a question without an answer makes it so.
func TestWordsDoNotMakeATaskWait(t *testing.T) {
	t.Parallel()
	k := job("A-1", "In Progress", "It waits on you: decide?", 0, 1)
	f, rows, x, y := onHome(t, picture(), board("shop", "x", k), 95)
	if text := strings.Join(rows, "\n"); !strings.Contains(text, "◐ A-1") || strings.Contains(text, "WAITS") || f.Rows[y+4][x+2].FG == warm {
		t.Errorf("got\n%s", text)
	}
}

// The bar of a task has 17 columns, whatever it has to show, so the counts of all tasks begin at one place.
func TestTheBarOfTheCriteria(t *testing.T) {
	t.Parallel()
	const long = 17
	for _, w := range []int{46, 137, 288} {
		for of := 1; of <= 60; of++ {
			for _, met := range []int{0, of / 2, of} {
				f, rows, x, y := onHome(t, picture(), board("shop", "x", job("A-1", "In Progress", "One", met, of)), w)
				at := slices.IndexFunc(rows, func(l string) bool { return strings.Contains(l, " checked") })
				if at < 0 {
					t.Fatalf("%d of %d at %d: no count\n%s", met, of, w, strings.Join(rows, "\n"))
				}
				words, row := fmt.Sprintf("%d of %d checked", met, of), f.Rows[y+at][x+4:]
				if met == of && of > 1 {
					words = fmt.Sprintf("all %d checked", of)
				}
				if got := textOf(row[long:]); !strings.HasPrefix(got, "  "+words) {
					t.Fatalf("%d of %d at %d: after the bar comes %q", met, of, w, got)
				}
				looks, pieces, was := map[Color]int{}, 0, " "
				for _, c := range row[:long] {
					if c.Text != " " {
						looks[c.FG]++
						pieces += btoi(was != "▄" && c.Text != "▖" || was != "▗" && c.Text == "▖")
					}
					was = c.Text
				}
				text := strings.Join(rows, "\n")
				switch {
				case met == of:
					if len(looks) != 1 || looks[good] != long || strings.Contains(text, "next:") {
						t.Fatalf("%d of %d at %d: %v\n%s", met, of, w, looks, text)
					}
					continue
				case of > long: // one smooth bar
					if pieces != 1 || (looks[calm] == 0) != (met == 0) || looks[track] == 0 {
						t.Fatalf("%d of %d at %d: %d pieces, %v\n%s", met, of, w, pieces, looks, text)
					}
				case of <= 9 && pieces != of, looks[calm]*of != met*(looks[calm]+looks[track]) && of <= 9:
					t.Fatalf("%d of %d at %d: %d pieces, %v\n%s", met, of, w, pieces, looks, text)
				}
				if !strings.Contains(text, fmt.Sprintf("next: Criterion %d ", met+1)) {
					t.Fatalf("%d of %d at %d: the next one is missing\n%s", met, of, w, text)
				}
			}
		}
	}
}

func TestTheCountsAreABarInThreeParts(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 95, 137, 288} {
		for _, n := range [][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 3}, {1, 1, 1}, {40, 1, 900}, {3, 0, 1}} {
			var list []core.Task
			for i, status := range []string{"To Do", "In Progress", "Done"} {
				for range n[i] {
					list = append(list, job(fmt.Sprintf("A-%d", len(list)+1), status, "One", 0, 0))
				}
			}
			f, rows, x, y := onHome(t, picture(), board("shop", "x", list...), w)
			parts := map[Color]int{}
			for _, c := range f.Rows[y+1][x:] {
				if c.Text == "▄" {
					parts[c.FG]++
				}
			}
			for i, c := range []Color{track, calm, good} {
				if (parts[c] > 0) != (n[i] > 0) {
					t.Errorf("%v at %d: the parts are %v\n%s", n, w, parts, rows[1])
				}
			}
			words := strings.Contains(rows[1], "to do")
			if beside := w > 46; words != beside {
				t.Errorf("at %d the words are beside the bar: %v", w, words)
			}
		}
	}
	_, rows, _, _ := onHome(t, picture(), board("shop", "x"), 95)
	if strings.Contains(rows[1], "▄") {
		t.Errorf("no task has a bar: %s", rows[1])
	}
}

// Only the signs of a task that somebody works on move: that of itself, of its session, and before its number.
func TestNothingRunsInTheCardOfTheTasks(t *testing.T) {
	t.Parallel()
	x := works
	x.Folder = "/work"
	b := board("shop", "a-1", job("A-1", "In Progress", "One", 2, 3), job("A-2", "In Progress", "Two", 3, 3))
	moved := 0
	var was [][]Cell
	for beat := range 2 * Beats {
		f := Draw(View{Picture: withBoards(picture(x), b), Beat: beat, Moves: true}, 95, 60)
		y := slices.IndexFunc(strings.Split(f.String(), "\n"), func(l string) bool { return strings.Contains(l, "TASKS") })
		for i := range was[min(y, len(was)):min(y+14, len(was))] {
			for k, c := range f.Rows[y+i] {
				if c != was[y+i][k] && c.Text != " " {
					if !strings.Contains("◐◓◑◒◕", c.Text) {
						t.Fatalf("%q moves in row %d:\n%s", c.Text, i, f)
					}
					moved++
				}
			}
		}
		was = f.Rows
	}
	if moved == 0 {
		t.Error("no sign moves")
	}
}

// A task to do that waits on the user is among those that wait, and nowhere else. An empty group has no name.
func TestTheGroupsOfATaskCard(t *testing.T) {
	t.Parallel()
	ask := job("A-9", "To Do", "Ninth", 0, 1)
	ask.Asks = []core.Question{{Text: "Now?"}}
	list := []core.Task{job("A-1", "To Do", "First", 0, 1), job("A-2", "To Do", "Second", 0, 1), job("A-3", "To Do", "Third", 0, 1), ask}
	_, rows, _, _ := onHome(t, picture(), board("shop", "x", list...), 95)
	text := strings.Join(rows, "\n")
	if strings.Count(text, "A-9") != 1 || strings.Index(text, "A-9") > strings.Index(text, "A-1") || !strings.Contains(text, "TO DO  3 ") {
		t.Errorf("got\n%s", text)
	}
	for _, not := range []string{"IN PROGRESS", "DONE TODAY"} {
		if strings.Contains(text, not) {
			t.Errorf("%q has no task:\n%s", not, text)
		}
	}
}

// Whatever its length, a title to do has one row, and what stands beside it is whole.
func TestATaskToDoHasOneRow(t *testing.T) {
	t.Parallel()
	_, rows, _, _ := onHome(t, picture(), board("shop", "x", job("A-1", "To Do", strings.Repeat("a long title ", 30), 0, 3)), 46)
	if text := strings.Join(rows, "\n"); strings.Count(text, "long") > 5 || !strings.Contains(text, "… 0 of 3") {
		t.Errorf("got\n%s", text)
	}
}

// A project with a task that waits on the user comes first. The others stay where they were.
func TestAProjectThatWaitsComesFirst(t *testing.T) {
	t.Parallel()
	ask := job("C-1", "To Do", "One", 0, 1)
	ask.Asks = []core.Question{{Text: "Now?"}}
	a, b, c := board("aa", "x", job("A-1", "To Do", "One", 0, 1)), board("bb", "x", job("B-1", "In Progress", "One", 0, 1)), board("cc", "x", ask)
	var at []int
	text := Draw(View{Picture: withBoards(picture(), a, b, c)}, 50, 90).String()
	for _, id := range []string{"C-1", "A-1", "B-1"} {
		at = append(at, strings.Index(text, id))
	}
	if at[0] < 0 || !slices.IsSorted(at) {
		t.Errorf("they stand at %v:\n%s", at, text)
	}
}
