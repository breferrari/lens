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
	ask.Asks = []string{"Which map may it be?"}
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
			"◐ A-4 Keep the cart", " ◐ docs ", " ✗ #42 ", "▄ ", "5 of 7 checked", "next: Criterion 6",
			"● A-3 Show a map", "waits on you", "Which map may it be?", "0 of 2 checked", "next: Criterion 1",
			"○ A-1 Nobody is on it", "no criteria yet",
			"○ A-5 First", "0 of 2 checked", "○ A-6 Second", "○ A-7 Third", "1 more to do",
			"✓ A-9 Weigh it", "done 2 h 0 min ago",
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
		if n := strings.Count(text, "waits on you"); n != 1 {
			t.Errorf("%d tasks wait on the user:\n%s", n, text)
		}
	}
}

// A title may say that it waits on somebody. Only a question without an answer makes it so.
func TestWordsDoNotMakeATaskWait(t *testing.T) {
	t.Parallel()
	k := job("A-1", "In Progress", "It waits on you: decide?", 0, 1)
	f, rows, x, y := onHome(t, picture(), board("shop", "x", k), 95)
	if text := strings.Join(rows, "\n"); !strings.Contains(text, "○ A-1") || f.Rows[y+3][x+2].FG == warm {
		t.Errorf("got\n%s", text)
	}
}

func TestTheBarOfTheCriteria(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 137, 288} {
		for of := 1; of <= 60; of++ {
			for _, met := range []int{0, of / 2, of} {
				f, rows, x, y := onHome(t, picture(), board("shop", "x", job("A-1", "In Progress", "One", met, of)), w)
				looks := map[Color]int{}
				pieces, gaps := 0, 0
				for i := range rows[3:] { // below the numbers
					was := ""
					for _, c := range f.Rows[y+3+i][x+4 : w-3] {
						if is := c.Text == "▄" || c.Text == "▖"; is {
							looks[c.FG]++
							if was == " " || was == "" || c.Text == "▖" {
								pieces++
							}
							was = c.Text
						} else if was == "▄" || was == "▖" {
							gaps++
							was = c.Text
						}
						if c.Text == "c" || c.Text == "n" {
							break
						}
					}
				}
				text := strings.Join(rows, "\n")
				if met == of {
					words := fmt.Sprintf("all %d checked", of)
					if of == 1 {
						words = "1 of 1 checked"
					}
					if len(looks) != 1 || looks[good] == 0 || !strings.Contains(text, words) || strings.Contains(text, "next:") {
						t.Fatalf("%d of %d at %d: %v\n%s", met, of, w, looks, text)
					}
					continue
				}
				if pieces != of || looks[calm]*of != met*(looks[calm]+looks[track]) || !strings.Contains(text, fmt.Sprintf("next: Criterion %d ", met+1)) {
					t.Fatalf("%d of %d at %d: %d pieces, %v\n%s", met, of, w, pieces, looks, text)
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

// Only the sign of a task that somebody works on moves, as that of a session does.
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
					if c.Text != "◐" {
						t.Fatalf("%q moves in row %d:\n%s", c.Text, i, f)
					}
					moved++
				}
			}
		}
		was = f.Rows
	}
	if moved == 0 {
		t.Error("the sign does not breathe")
	}
}
