package screen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// talking is the page of a session with everything that can be known about it.
func talking(state core.State) View {
	v := asking()
	now := v.Picture.Now
	list := slices.Clone(v.Picture.Sessions.Value)
	s := &list[slices.IndexFunc(list, func(s core.Session) bool { return s.ID == v.Session })]
	s.State, s.Folder, s.Model, s.Full, s.Since = state, "/work", "Opus 5.6", 62, now.Add(-4*time.Minute)
	s.Asked, s.AskedAt, s.Last = "Show the delivery date at checkout", now.Add(-22*time.Minute), "The dates are there."
	if state == core.Working {
		s.Began, s.Now = now.Add(-3*time.Minute), "Writing the help page"
	}
	v.Picture.Sessions.Value = list
	v.Picture = withBoards(v.Picture, web)
	return v
}

func wants(v View, request string, answers ...core.Answer) View {
	list := slices.Clone(v.Picture.Sessions.Value)
	for i := range list {
		if list[i].ID == v.Session {
			list[i].Want = core.WantsPermission
		}
	}
	p := core.Prompt{Request: request, Answers: answers, Seen: v.Picture.Prompts[v.Session].Seen}
	v.Picture.Sessions.Value, v.Picture.Prompts = list, map[string]core.Prompt{v.Session: p}
	return v
}

func push(v View) View {
	return wants(v, "Bash command\nOpen the pull request\n\ngit push origin dates\n\nDo you want to proceed?",
		core.Answer{Key: "1", Text: "Yes"}, core.Answer{Key: "2", Text: "Yes, and", Lasting: true, Rule: "don't ask again for git push in this project"}, core.Answer{Key: "3", Text: "No"})
}

func words(f *Frame) string { return strings.Join(strings.Fields(f.String()), " ") }

func TestThePageOfASessionSaysWhatIsKnown(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 137, 288} {
		for state, want := range map[core.State][]string{
			core.Asking:  {"waits on you 4 min", "IT ASKS", "What should the empty cart show?"},
			core.Working: {"working", "for 3 min", "NOW", "Writing the help page", "IT LAST SAID", "The dates are there.", "Write to it", "Status?", "Go to its pane"},
			core.AtRest:  {"finished", "4 min ago", "IT LAST SAID", "The dates are there.", "Write to it", "Status?", "Go to its pane"},
		} {
			f := Draw(talking(state), w, 90)
			for _, x := range append(want, "storefront", "/work", "Opus 5.6", "context", "62%", "YOU SAID", "22 min ago", "Show the delivery date at checkout", "TASK", "WEB-12") {
				if !strings.Contains(words(f), x) {
					t.Errorf("%s at %d columns: there is no %q:\n%s", state, w, x, f)
				}
			}
		}
	}
}

func TestWhatIsNotKnownIsLeftOut(t *testing.T) {
	t.Parallel()
	v := talking(core.AtRest)
	s := &v.Picture.Sessions.Value[0]
	s.Asked, s.Model, s.Full, s.Folder = "", "", 0, "/elsewhere"
	got := Draw(v, 137, 60).String()
	for _, x := range []string{"YOU SAID", "context", "PULL REQUEST", "TASK", "WORKTREE"} {
		if strings.Contains(got, x) {
			t.Errorf("there is %q:\n%s", x, got)
		}
	}
}

func TestTheBarOfTheContextHasAColour(t *testing.T) {
	t.Parallel()
	for full, want := range map[int]Color{62: quiet, 74: quiet, 75: warn, 89: warn, 90: bad, 100: bad} {
		v := talking(core.AtRest)
		v.Picture.Sessions.Value[0].Full = full
		s := &sheet{Frame: *blank(137, 0), v: v}
		if bar := s.context(v.Picture.Sessions.Value[0]); bar[1].FG != want {
			t.Errorf("%d%%: %+v, want %+v", full, bar[1].FG, want)
		}
	}
}

// All that the dialog says is there: what runs, what that does, and the question.
func TestAPermission(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 137} {
		v := push(talking(core.Asking))
		f := Draw(v, w, 70)
		for _, x := range []string{"IT WANTS TO RUN", "git push origin dates", "session folder: /work", "WHAT IT DOES Open the pull request", "IT LAST SAID The dates are there.", "Do you want to proceed?"} {
			if !strings.Contains(words(f), x) {
				t.Errorf("%d columns: there is no %q:\n%s", w, x, f)
			}
		}
		var before []Tap
		for _, b := range f.Taps {
			if b.Do.Kind == Choose {
				if before = append(before, b); !b.Bar || b.H < 3 {
					t.Errorf("%d columns: %+v is no full button", w, b)
				}
			}
			if b.Do.Kind == Confirm {
				t.Error("one tap is enough")
			}
		}
		if len(before) != 3 {
			t.Fatalf("%d columns: %d answers:\n%s", w, len(before), f)
		}
		v.Chosen = "2"
		f = Draw(v, w, 70)
		if !strings.Contains(words(f), "Choose “Yes, don't ask again for git push in this project”") && w > 46 {
			t.Errorf("it does not say what is chosen:\n%s", f)
		}
		for _, b := range before { // nothing moves under the finger
			if !slices.Contains(f.Taps, b) {
				t.Errorf("%d columns: %+v moved:\n%s", w, b, f)
			}
		}
		if !slices.ContainsFunc(f.Taps, func(b Tap) bool { return b.Do.Kind == Confirm && b.Do.Answer == "2" }) {
			t.Error("it cannot be sent")
		}
	}
	f := Draw(wants(talking(core.Asking), "Edit file\nlist.txt\n\n1  one\n2 -two\n\nDo you want to make this edit to list.txt?", core.Answer{Key: "1", Text: "Yes"}, core.Answer{Key: "3", Text: "No"}), 137, 60)
	for _, x := range []string{"IT ASKS FOR A PERMISSION", "Edit file", "list.txt", "2 -two", "Do you want to make this edit to list.txt?"} {
		if !strings.Contains(f.String(), x) {
			t.Errorf("there is no %q:\n%s", x, f)
		}
	}
}

// Whatever is long, every button says all of it, and nobody chooses what is not there whole.
func TestTheWordsOfAButtonAreNeverCut(t *testing.T) {
	t.Parallel()
	rule := "don't ask again for warehouse-of-the-north - set_the_price_of_a_product (MCP) in this project"
	for _, w := range []int{30, 46, 70, 95, 137, 288} {
		for h := 18; h < 70; h += 3 {
			for _, chosen := range []string{"", "2"} {
				v := wants(talking(core.Asking), "Tool use\nDo you want to proceed?", core.Answer{Key: "1", Text: "Yes"}, core.Answer{Key: "2", Text: "Yes, and", Lasting: true, Rule: rule}, core.Answer{Key: "3", Text: "No"})
				v.Chosen = chosen
				f := Draw(v, w, h)
				for _, b := range f.Taps {
					if b.Do.Answer != "2" {
						continue
					}
					var text strings.Builder
					for y := b.Y; y < b.Y+b.H; y++ {
						for x := b.X; x < b.X+b.W; x++ {
							text.WriteString(f.Rows[y][x].Text)
						}
					}
					squash := func(s string) string { return strings.NewReplacer(" ", "", "│", "", "┃", "").Replace(s) }
					if !strings.Contains(squash(text.String()), squash(rule)) {
						t.Errorf("%dx%d: %s says only %q", w, h, b.Do.Kind, text.String())
					}
				}
			}
		}
	}
}

// The buttons stay where they are while the page scrolls.
func TestTheButtonsOfASessionStay(t *testing.T) {
	t.Parallel()
	v := talking(core.AtRest)
	v.Picture.Sessions.Value[0].Last = strings.Repeat("One more line.\n\n", 60)
	at := func(scroll int) (out []Tap) {
		v.Scroll = scroll
		for _, b := range Draw(v, 46, 50).Taps {
			if b.Do.Kind == Write || b.Do.Kind == GoToPane || b.Do.Kind == Choose {
				out = append(out, b)
			}
		}
		return out
	}
	if a, b := at(0), at(40); len(a) != 3 || !slices.Equal(a, b) {
		t.Errorf("at first %+v, and then %+v", a, b)
	}
}

func TestASessionThatNothingCanBeSentTo(t *testing.T) {
	t.Parallel()
	v := talking(core.AtRest)
	v.Picture.Sessions.Value[0].NoTyping = "its pane is not certain"
	f := Draw(v, 137, 60)
	if !strings.Contains(f.String(), "Nothing can be sent: its pane is not certain") {
		t.Errorf("it does not say why:\n%s", f)
	}
	for _, b := range f.Taps {
		if b.Do.Kind == Write || b.Do.Kind == Choose {
			t.Errorf("it offers %+v", b.Do)
		}
	}
}

// The letters change while a session works, and stand still for whoever wants no motion.
func TestTheLettersChange(t *testing.T) {
	t.Parallel()
	v := talking(core.Working)
	if s := (&sheet{v: v}); s.letters(10) != nil {
		t.Error("they move without motion")
	}
	v.Moves = true
	seen := map[string]bool{}
	for v.Beat = 60; v.Beat < 90; v.Beat++ {
		row := (&sheet{v: v}).letters(10)
		text := ""
		for _, b := range row {
			text += b.text
		}
		if Width(text) != 10 {
			t.Fatalf("they are %d wide: %q", Width(text), text)
		}
		seen[text] = true
	}
	if len(seen) < 10 {
		t.Errorf("in a second there are only %d of them", len(seen))
	}
}

// rowWith is the first row that has these words, or -1.
func rowWith(f *Frame, words string) int {
	for y, l := range strings.Split(f.String(), "\n") {
		if strings.Contains(l, words) {
			return y
		}
	}
	return -1
}

// The page says that it waits on the user, so the answer is where it says so and not at the far end of the page.
func TestASessionThatWaitsIsAnsweredUnderWhatItSaid(t *testing.T) {
	t.Parallel()
	for _, w := range []int{46, 120} {
		v := talking(core.AtRest)
		v.Picture.Sessions.Value[0].Last = "The dates are there.\n\nShall I open the pull request?"
		f := Draw(v, w, 90)
		said, answer, tile := rowWith(f, "Shall I open"), rowWith(f, "Answer it"), rowWith(f, "TASK")
		if said < 0 || answer < said || tile < answer {
			t.Errorf("at %d columns: it said in row %d, the answer is in row %d and the task in row %d:\n%s", w, said, answer, tile, f)
		}
		if answer-said > 6 {
			t.Errorf("at %d columns: the answer is %d rows below what it said:\n%s", w, answer-said, f)
		}
		for _, x := range []string{"Yes", "No", "Go to its pane"} {
			if y := rowWith(f, x); y < said || y > tile {
				t.Errorf("at %d columns: %q is in row %d:\n%s", w, x, y, f)
			}
		}
		if strings.Contains(f.String(), "Write to it") {
			t.Errorf("at %d columns: the button that writes has two names:\n%s", w, f)
		}
		if !slices.ContainsFunc(f.Taps, func(b Tap) bool { return b.Do.Kind == Write && b.Y <= answer && answer < b.Y+b.H }) {
			t.Errorf("at %d columns: nothing writes to it", w)
		}

		// One that asks nothing keeps its buttons at the end.
		f = Draw(talking(core.AtRest), w, 90)
		if write, tile := rowWith(f, "Write to it"), rowWith(f, "TASK"); write < tile {
			t.Errorf("at %d columns: a session that asks nothing has its buttons in row %d, above the task in row %d", w, write, tile)
		}
	}
}

// A page that is too short for all of it keeps the buttons in sight, at its end.
func TestTheAnswerStaysInSightOnAShortPage(t *testing.T) {
	t.Parallel()
	v := talking(core.AtRest)
	v.Picture.Sessions.Value[0].Last = strings.Repeat("The dates are there. ", 60) + "\n\nShall I open the pull request?"
	f := Draw(v, 46, 30)
	if y := rowWith(f, "Answer it"); y < 0 {
		t.Errorf("the answer is not on the first screen:\n%s", f)
	}
}

// A page that is wider than a text is read has the cards of the session's work beside the text, and not an empty third.
func TestOnAWidePageTheCardsStandBesideWhatWasSaid(t *testing.T) {
	t.Parallel()
	for _, w := range []int{137, 200} {
		v := talking(core.AtRest)
		v.Picture.Sessions.Value[0].Last = strings.Repeat("The dates are there now. ", 30) + "\n\nShall I open the pull request?"
		f := Draw(v, w, 90)
		you, task := rowWith(f, "YOU SAID"), rowWith(f, "TASK")
		if you < 0 || task < you || task > you+1 {
			t.Errorf("at %d columns: YOU SAID is in row %d and the task in row %d:\n%s", w, you, task, f)
		}
		for y, l := range strings.Split(f.String(), "\n") {
			if r := []rune(l); len(r) > read && strings.Contains(string(r[read:]), "dates") {
				t.Errorf("at %d columns: row %d of the text is wider than it is read:\n%s", w, y, l)
			}
		}
		for _, b := range f.Taps {
			switch {
			case b.Do.Kind == OpenTask && b.X < read-1:
				t.Errorf("at %d columns: the task is at column %d, in the text", w, b.X)
			case (b.Do.Kind == Write || b.Do.Kind == Choose) && b.X+b.W > read:
				t.Errorf("at %d columns: a button under the text ends at column %d", w, b.X+b.W)
			}
		}
		if answer, said := rowWith(f, "Answer it"), rowWith(f, "Shall I open"); answer < said || answer-said > 6 {
			t.Errorf("at %d columns: it asked in row %d and the answer is in row %d:\n%s", w, said, answer, f)
		}
	}

	// A narrower one has one column, as before.
	f := Draw(talking(core.AtRest), 130, 90)
	if said, task := rowWith(f, "The dates are there."), rowWith(f, "TASK"); task <= said {
		t.Errorf("at 130 columns the task is in row %d, not below what it said in row %d:\n%s", task, said, f)
	}
}
