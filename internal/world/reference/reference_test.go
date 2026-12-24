package reference

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// screen draws text on a terminal of its own size.
func screen(t *testing.T, cols, rows int, text string) Screen {
	t.Helper()
	term := NewTerminal(cols, rows)
	if _, err := term.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	return term.Screen()
}

func TestDiffNamesTheFirstCell(t *testing.T) {
	t.Parallel()
	want := screen(t, 4, 2, "\x1b[1;1Habcd\x1b[2;1H\x1b[1;36mefgh")
	for _, c := range []struct{ name, got, says string }{
		{"the same", "\x1b[1;1Habcd\x1b[2;1H\x1b[1;36mefgh", ""},
		{"another letter", "\x1b[1;1Habcd\x1b[2;1H\x1b[1;36mexyh", "row 2, column 2: got \"x\" fg=cyan bold, want \"f\" fg=cyan bold (2 cells differ)"},
		{"another colour", "\x1b[1;1Habcd\x1b[2;1H\x1b[1;36mefg\x1b[33mh", "row 2, column 4: got \"h\" fg=yellow bold, want \"h\" fg=cyan bold (1 cell differs)"},
		{"no style", "\x1b[1;1Habcd\x1b[2;1Hefgh", "row 2, column 1: got \"e\" plain, want"},
	} {
		got := Diff(screen(t, 4, 2, c.got), want)
		if c.says == "" && got != "" || !strings.Contains(got, c.says) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.says)
		}
	}
	if got := Diff(screen(t, 5, 2, ""), want); !strings.Contains(got, "got 5 columns and 2 rows, want 4 columns and 2 rows") {
		t.Errorf("another size: got %q", got)
	}
}

// Nobody can see the colour of the letter that is not there, so it is no difference. Its background is.
func TestDiffIgnoresWhatCannotBeSeen(t *testing.T) {
	t.Parallel()
	want := screen(t, 2, 1, "\x1b[1;2;36m  ")
	if got := Diff(Screen{Cells: [][]Cell{{{}, {Text: " "}}}}, want); got != "" {
		t.Errorf("got %q, want no difference", got)
	}
	if got := Diff(screen(t, 2, 1, "\x1b[41m  "), want); !strings.Contains(got, "row 1, column 1") {
		t.Errorf("another background: got %q", got)
	}
	if got := Diff(screen(t, 2, 1, "\x1b[4m  "), want); !strings.Contains(got, "row 1, column 1") {
		t.Errorf("an underlined blank: got %q", got)
	}
}

func TestDiffLeavesOutAreas(t *testing.T) {
	t.Parallel()
	got, want := screen(t, 3, 3, "\x1b[1;1Habc\x1b[2;1Hdef\x1b[3;1Hghi"), screen(t, 3, 3, "\x1b[1;1Habc\x1b[2;1HdEf\x1b[3;1HgHi")
	if d := Diff(got, want, Area{Row: 2, Col: 1, Rows: 1, Cols: 3}); !strings.Contains(d, "row 3, column 2") {
		t.Errorf("got %q, want the difference outside the area", d)
	}
	if d := Diff(got, want, Area{Row: 2, Col: 2, Rows: 2, Cols: 1}); d != "" {
		t.Errorf("got %q, want no difference", d)
	}
}

func TestDiffComparesPictures(t *testing.T) {
	t.Parallel()
	blank, pic := screen(t, 4, 2, ""), screen(t, 4, 2, "")
	pic.Pictures = []Picture{{Row: 1, Col: 2, Rows: 1, Cols: 3, Width: 30, Height: 20}}
	if got := Diff(blank, pic); !strings.Contains(got, "row 1, column 2: got no picture, want a picture") {
		t.Errorf("a missing picture: got %q", got)
	}
	if got := Diff(pic, blank); !strings.Contains(got, "want no picture") {
		t.Errorf("a picture too many: got %q", got)
	}
	moved := pic
	moved.Pictures = []Picture{{Row: 2, Col: 2, Rows: 1, Cols: 3, Width: 30, Height: 20}}
	if got := Diff(moved, pic); !strings.Contains(got, "row 2, column 2") {
		t.Errorf("a moved picture: got %q", got)
	}
	if got := Diff(pic, blank, Area{Row: 1, Col: 1, Rows: 1, Cols: 4}); got != "" {
		t.Errorf("a picture in an area left out: got %q", got)
	}
}

func TestSavedFormGivesTheSameScreenBack(t *testing.T) {
	t.Parallel()
	want := screen(t, 6, 2, "\x1b[1;1H\x1b[1;38;2;1;2;255;48;5;17m|a. \x1b[0m`b\x1b[2;1H\x1b[2;3;4;7;91m\"c\\")
	want.Pictures = []Picture{{Row: 1, Col: 2, Rows: 1, Cols: 3, Width: 30, Height: 20}}
	text, err := Format(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(text)
	if err != nil {
		t.Fatalf("%v in:\n%s", err, text)
	}
	if d := Diff(got, want); d != "" {
		t.Errorf("%s in:\n%s", d, text)
	}
	for _, bad := range []string{"", "x", strings.Replace(text, "  2 |", "  3 |", 1), text[:len(text)/2]} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("a broken file was read without an error:\n%s", bad)
		}
	}
}

func TestTerminal(t *testing.T) {
	t.Parallel()
	term := NewTerminal(4, 2)
	png := "iVBORw0KGgoAAAANSUhEUgAAAUAAAADICAYAAACZ" // the start of a picture of 320 by 200
	for _, part := range []string{"\x1b[?2026h\x1b[1;1Hab", "\x1b[3", "1mc\xe2", "\x97\x8f\x1b[2;2H", "\x1b_Ga=T,f=100,q=2,C=1,c=3,r=1,m=1;" + png + "\x1b", "\\\x1b_Gm=0;AAAA\x1b\\"} {
		if _, err := term.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}
	got := term.Screen()
	if c := got.Cells[0][3]; c.Text != "●" || c.FG != "red" {
		t.Errorf("a letter cut in two: got %+v", c)
	}
	if want := (Picture{Row: 2, Col: 2, Rows: 1, Cols: 3, Width: 320, Height: 200}); len(got.Pictures) != 1 || got.Pictures[0] != want {
		t.Errorf("got pictures %+v, want %+v", got.Pictures, want)
	}
	term.Resize(2, 1)
	if _, err := term.Write([]byte("\x1b_Ga=d,d=A,q=2\x1b\\\x1b[2J\x1b[1;1Hxy")); err != nil {
		t.Fatal(err)
	}
	if got := term.Screen(); len(got.Pictures) != 0 || len(got.Cells) != 1 || len(got.Cells[0]) != 2 {
		t.Errorf("after a new size: got %+v", got)
	}
}

// Bubble Tea goes to the next or last tab stop, or scrolls back by a row, when that is shorter.
func TestTerminalFollowsTheCursor(t *testing.T) {
	t.Parallel()
	for codes, want := range map[string]string{
		"\x1b[1;20H\x1b[Zx":     "                x",
		"\x1b[1;17H\x1b[Zx":     "        x",
		"\x1b[1;20H\x1b[9Zx":    "x",
		"\x1b[1;1H\x1b[2Ix":     "                x",
		"\x1b[1;1Hx\x1bM\x1bMy": " y",
	} {
		if got := strings.TrimRight(screen(t, 30, 2, codes).Lines()[0], " "); got != want {
			t.Errorf("%q: got %q, want %q", codes, got, want)
		}
	}
}

// The Go version prints a frame row by row, with a line end after the last one too.
func TestTerminalTakesPrintedRows(t *testing.T) {
	t.Parallel()
	want := screen(t, 2, 2, "\x1b[1;1Hab\x1b[2;1H\x1b[36mcd")
	if d := Diff(screen(t, 2, 2, "ab\x1b[0m\r\n\x1b[0;38;5;6mcd\x1b[0m\r\n"), want); d != "" {
		t.Error(d)
	}
}

// Claude Code puts one into what it says about an answered question, and Lens shows that as it is.
func TestTerminalDrawsASpaceThatDoesNotBreak(t *testing.T) {
	t.Parallel()
	term := NewTerminal(5, 1)
	if _, err := term.Write([]byte("a\u00a0b")); err != nil || !strings.HasPrefix(term.Screen().Lines()[0], "a b") {
		t.Errorf("got %q, %v", term.Screen().Lines(), err)
	}
}

// What the terminal does not know must not be dropped in silence, or a saved screen would be wrong.
func TestTerminalRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"\x1b[3b", "\x1b[5m", "\x1b[1;1Habc", "\x1b[9;1Ha", "\x1b[1;1H漢", "\x1b[1;1He\u0301", "a\r\nb", "\x1b]0;x\x07"} {
		if _, err := NewTerminal(2, 1).Write([]byte(text)); err == nil {
			t.Errorf("%q was taken without an error", text)
		}
	}
}

func TestEveryScreenIsSaved(t *testing.T) {
	t.Parallel()
	want := map[string]bool{}
	for _, l := range Screens {
		for _, cols := range Widths {
			want[fmt.Sprintf("%s-%d.txt", l.Name, cols)] = true
			s, err := Load(l.Name, cols)
			if err != nil {
				t.Error(err)
				continue
			}
			if len(s.Cells) != l.Rows(cols) || len(s.Cells[0]) != cols {
				t.Errorf("%s at %d columns is %dx%d, listed with %d rows", l.Name, cols, len(s.Cells[0]), len(s.Cells), l.Rows(cols))
			}
		}
	}
	files, err := fs.Glob(saved, "testdata/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !want[filepath.Base(f)] {
			t.Errorf("%s is not in the list", f)
		}
	}
}

// The files are public, and nothing in them may name the machine they were made on.
func TestSavedScreensNameNoRealPlace(t *testing.T) {
	t.Parallel()
	user := regexp.MustCompile(`(?i)/(Users|private|var|tmp|home)/|lens-world|\b` + regexp.QuoteMeta(filepath.Base(os.Getenv("HOME"))) + `\b`)
	for _, l := range Screens {
		for _, cols := range Widths {
			b, err := saved.ReadFile(file(l.Name, cols))
			if err != nil {
				t.Error(err)
			} else if m := user.Find(b); m != nil {
				t.Errorf("%s at %d columns holds %q", l.Name, cols, m)
			}
		}
	}
}

type failures struct {
	testing.TB
	said []string
}

func (f *failures) Helper()                   {}
func (f *failures) Errorf(s string, a ...any) { f.said = append(f.said, fmt.Sprintf(s, a...)) }

func TestSaysUsesTheReferenceOfThatWidth(t *testing.T) {
	t.Parallel()
	for _, cols := range Widths {
		s, err := Load("home", cols)
		if err != nil {
			t.Fatal(err)
		}
		Says(t, "home", s)
		for y := range s.Cells {
			for x := range s.Cells[y] {
				if s.Cells[y][x].Text == "S" { // of SESSIONS
					s.Cells[y][x].Text = "X"
				}
			}
		}
		f := &failures{TB: t}
		Says(f, "home", s)
		if len(f.said) != 1 || !strings.Contains(f.said[0], fmt.Sprintf("home at %d columns: ", cols)) || !strings.Contains(f.said[0], "SESSIONS") {
			t.Errorf("got %q", f.said)
		}
	}
	f := &failures{TB: t}
	Says(f, "no such screen", Screen{Cells: [][]Cell{make([]Cell, 50)}})
	Says(f, "home", Screen{})
	if len(f.said) != 2 {
		t.Errorf("an unknown screen and an empty one: got %q", f.said)
	}
}

func TestLostWordsAreFound(t *testing.T) {
	want := screen(t, 24, 2, "the cart is saved\r\na very long na…")
	if l := Lost(screen(t, 24, 3, "a very long name\r\nthe  cart\r\nis saved"), want); len(l) != 0 {
		t.Errorf("%q is there", l)
	}
	if l := Lost(screen(t, 24, 1, "a very long name cart is"), want); len(l) != 2 || l[0] != "the" || l[1] != "saved" {
		t.Errorf("got %q", l)
	}
	if l := Lost(screen(t, 24, 1, "a very long name"), want, Area{Row: 1, Col: 1, Rows: 1, Cols: 24}); len(l) != 0 {
		t.Errorf("%q was left out", l)
	}
}
