// Package reference holds the screens of the prototype, saved cell by cell, and compares a screen with them.
// It is for tests only.
//
//	term := reference.NewTerminal(50, 40)
//	err := tty.Print(term, frame)
//	reference.Says(t, "issue", term.Screen())
//
// The width of got decides which reference is used: every screen in Screens is saved at 50 and at 104 columns.
// To see or make the screens again, run internal/world/reference/save.
package reference

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// Style is how a cell looks. A colour is "" for the terminal's own, a name such as "cyan" or "bright-red", a
// number from "16" to "255", or "#rrggbb".
type Style struct {
	FG, BG                                string
	Bold, Dim, Italic, Underline, Inverse bool
}

// Cell is one place on the screen. No text means a blank.
type Cell struct {
	Text string
	Style
}

// Picture says where a picture is, counted in cells from 1, and how large it was in pixels when it was sent.
type Picture struct{ Row, Col, Rows, Cols, Width, Height int }

// Screen is everything that can be seen.
type Screen struct {
	Cells    [][]Cell
	Pictures []Picture
}

// Area is a part of the screen, counted from 1.
type Area struct{ Row, Col, Rows, Cols int }

func (a Area) holds(row, col int) bool {
	return row >= a.Row && row < a.Row+a.Rows && col >= a.Col && col < a.Col+a.Cols
}

//go:embed testdata/*.txt
var saved embed.FS

func file(name string, cols int) string { return fmt.Sprintf("testdata/%s-%d.txt", name, cols) }

// Load reads the reference for a screen at one of the Widths.
func Load(name string, cols int) (Screen, error) {
	b, err := saved.ReadFile(file(name, cols))
	if err != nil {
		return Screen{}, fmt.Errorf("no reference for %q at %d columns: %w", name, cols, err)
	}
	s, err := Parse(string(b))
	if err != nil {
		return Screen{}, fmt.Errorf("read the reference for %q at %d columns: %w", name, cols, err)
	}
	return s, nil
}

// Says reports each word of a saved screen that is not on got. The pages have a look of their own now, but nothing that
// the first prototype says may be lost. How high got is does not matter, so that a page can be drawn whole.
func Says(t testing.TB, name string, got Screen, leaveOut ...Area) {
	t.Helper()
	if len(got.Cells) == 0 {
		t.Errorf("%s: got a screen without rows", name)
		return
	}
	cols := len(got.Cells[0])
	want, err := Load(name, cols)
	if err != nil {
		t.Errorf("%v", err)
		return
	}
	if lost := Lost(got, want, leaveOut...); len(lost) > 0 {
		t.Errorf("%s at %d columns: %q is not said any more:\n%s", name, cols, lost, strings.Join(got.Lines(), "\n"))
	}
}

// Lost is the words of want that got does not have. Of a word that was cut, only the start counts.
func Lost(got, want Screen, leaveOut ...Area) (lost []string) {
	var all strings.Builder
	for _, row := range got.Cells {
		all.WriteString(" " + text(row))
	}
	for y, row := range want.Cells {
		word := ""
		for x := range len(row) + 1 {
			c, end := " ", x == len(row)
			if !end && !slices.ContainsFunc(leaveOut, func(a Area) bool { return a.holds(y+1, x+1) }) {
				c = cmp.Or(row[x].Text, " ")
			}
			if c != " " && c != "…" {
				word += c
				continue
			}
			if (end || row[x].Text == "…") && len(word) > 3 { // it may have been cut a little later
				word = word[:len(word)-3]
			}
			if strings.ContainsFunc(word, unicode.IsLetter) && !strings.Contains(all.String(), word) {
				lost = append(lost, word)
			}
			word = ""
		}
	}
	return lost
}

// Diff says where two screens first differ, or "" if they look the same.
func Diff(got, want Screen, leaveOut ...Area) string {
	out := func(row, col int) bool {
		return slices.ContainsFunc(leaveOut, func(a Area) bool { return a.holds(row, col) })
	}
	if len(got.Cells) != len(want.Cells) {
		return "got " + size(got) + ", want " + size(want)
	}
	for i := range want.Cells {
		if len(got.Cells[i]) != len(want.Cells[i]) {
			return fmt.Sprintf("row %d: got %s, want %s", i+1, size(got), size(want))
		}
	}
	first, n := "", 0
	for y, row := range want.Cells {
		for x := range row {
			g, w := seen(got.Cells[y][x]), seen(row[x])
			if g == w || out(y+1, x+1) {
				continue
			}
			if n++; n == 1 {
				first = fmt.Sprintf("row %d, column %d: got %q %s, want %q %s", y+1, x+1, g.Text, g.Style, w.Text, w.Style)
				first += fmt.Sprintf(" (%%s)\n got: %s\nwant: %s", text(got.Cells[y]), text(row))
			}
		}
	}
	if n > 0 {
		count := "1 cell differs"
		if n > 1 {
			count = fmt.Sprintf("%d cells differ", n)
		}
		return strings.Replace(first, "(%s)", "("+count+")", 1)
	}
	for _, p := range sorted(got.Pictures) {
		if !out(p.Row, p.Col) && !slices.Contains(want.Pictures, p) {
			return fmt.Sprintf("row %d, column %d: got %s, want %s", p.Row, p.Col, p, at(want, p))
		}
	}
	for _, p := range sorted(want.Pictures) {
		if !out(p.Row, p.Col) && !slices.Contains(got.Pictures, p) {
			return fmt.Sprintf("row %d, column %d: got no picture, want %s", p.Row, p.Col, p)
		}
	}
	return ""
}

func sorted(list []Picture) []Picture {
	return slices.SortedFunc(slices.Values(list), func(a, b Picture) int {
		return cmp.Or(cmp.Compare(a.Row, b.Row), cmp.Compare(a.Col, b.Col))
	})
}

func at(s Screen, p Picture) string {
	for _, q := range s.Pictures {
		if q.Row == p.Row && q.Col == p.Col {
			return q.String()
		}
	}
	return "no picture there"
}

func (p Picture) String() string {
	return fmt.Sprintf("a picture of %d columns and %d rows, from %dx%d pixels", p.Cols, p.Rows, p.Width, p.Height)
}

// seen is a cell without what nobody can see: the letter colour of a blank.
func seen(c Cell) Cell {
	if c.Text == "" {
		c.Text = " "
	}
	if c.Text == " " && !c.Underline && !c.Inverse {
		c.Style = Style{BG: c.BG}
	}
	return c
}

func size(s Screen) string {
	cols := 0
	if len(s.Cells) > 0 {
		cols = len(s.Cells[0])
	}
	return fmt.Sprintf("%d columns and %d rows", cols, len(s.Cells))
}

func text(row []Cell) string {
	var b strings.Builder
	for _, c := range row {
		b.WriteString(seen(c).Text)
	}
	return b.String()
}

func (s Style) String() string {
	var w []string
	if s.FG != "" {
		w = append(w, "fg="+s.FG)
	}
	if s.BG != "" {
		w = append(w, "bg="+s.BG)
	}
	for _, f := range s.flags() {
		if *f.on {
			w = append(w, f.name)
		}
	}
	if w == nil {
		return "plain"
	}
	return strings.Join(w, " ")
}

type flag struct {
	name string
	on   *bool
}

func (s *Style) flags() []flag {
	return []flag{{"bold", &s.Bold}, {"dim", &s.Dim}, {"italic", &s.Italic}, {"underline", &s.Underline}, {"inverse", &s.Inverse}}
}

func parseStyle(text string) (Style, error) {
	var s Style
words:
	for w := range strings.FieldsSeq(text) {
		if v, ok := strings.CutPrefix(w, "fg="); ok {
			s.FG = v
			continue
		}
		if v, ok := strings.CutPrefix(w, "bg="); ok {
			s.BG = v
			continue
		}
		for _, f := range s.flags() {
			if f.name == w {
				*f.on = true
				continue words
			}
		}
		return s, fmt.Errorf("unknown style %q", w)
	}
	return s, nil
}

// ----- the saved form -----
//
// Each row is two lines: its text, and under every cell a letter for its style. The letters are explained at
// the end. A point is a cell without a style.

const (
	letters    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	sizeLine   = "%d columns, %d rows"
	pictLine   = "picture at row %d, column %d: %d columns, %d rows, from %dx%d pixels"
	styleLines = "styles"
)

// Format writes a screen in the saved form.
func Format(s Screen) (string, error) {
	if len(s.Cells) == 0 {
		return "", errors.New("a screen without rows")
	}
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	line(sizeLine, len(s.Cells[0]), len(s.Cells))
	for _, p := range sorted(s.Pictures) {
		line(pictLine, p.Row, p.Col, p.Cols, p.Rows, p.Width, p.Height)
	}
	line("")
	var styles []Style
	for y, row := range s.Cells {
		marks := make([]byte, len(row))
		for x, c := range row {
			c = seen(c)
			if len([]rune(c.Text)) != 1 {
				return "", fmt.Errorf("row %d, column %d: %q is not one letter", y+1, x+1, c.Text)
			}
			marks[x] = '.'
			if c.Style == (Style{}) {
				continue
			}
			i := slices.Index(styles, c.Style)
			if i < 0 {
				if i = len(styles); i == len(letters) {
					return "", fmt.Errorf("more than %d styles on one screen", len(letters))
				}
				styles = append(styles, c.Style)
			}
			marks[x] = letters[i]
		}
		line("%3d |%s|", y+1, text(row))
		line("    |%s|", marks)
	}
	line("\n" + styleLines)
	for i, st := range styles {
		line("%c %s", letters[i], st)
	}
	return b.String(), nil
}

// Parse reads what Format wrote.
func Parse(saved string) (Screen, error) {
	var s Screen
	lines := strings.Split(strings.TrimSuffix(saved, "\n"), "\n")
	var cols, rows int
	if _, err := fmt.Sscanf(lines[0], sizeLine, &cols, &rows); err != nil {
		return s, fmt.Errorf("read the size: %w", err)
	}
	lines = lines[1:]
	for len(lines) > 0 && lines[0] != "" {
		var p Picture
		if _, err := fmt.Sscanf(lines[0], pictLine, &p.Row, &p.Col, &p.Cols, &p.Rows, &p.Width, &p.Height); err != nil {
			return s, fmt.Errorf("read a picture: %w", err)
		}
		s.Pictures, lines = append(s.Pictures, p), lines[1:]
	}
	end := 1 + 2*rows // an empty line, the rows, an empty line, the heading of the styles
	if rows < 1 || cols < 1 || len(lines) < end+2 || lines[end] != "" || lines[end+1] != styleLines {
		return s, fmt.Errorf("not %d rows followed by the styles", rows)
	}
	styles := map[rune]Style{'.': {}}
	for _, l := range lines[end+2:] {
		letter, words, _ := strings.Cut(l, " ")
		st, err := parseStyle(words)
		if err != nil {
			return s, err
		}
		if len(letter) != 1 {
			return s, fmt.Errorf("%q is not a style", l)
		}
		styles[rune(letter[0])] = st
	}
	for y := range rows {
		chars, err := inside(lines[1+2*y], fmt.Sprintf("%3d |", y+1), cols)
		if err != nil {
			return s, err
		}
		marks, err := inside(lines[2+2*y], "    |", cols)
		if err != nil {
			return s, err
		}
		row := make([]Cell, cols)
		for x := range row {
			st, ok := styles[marks[x]]
			if !ok {
				return s, fmt.Errorf("row %d, column %d: style %q is not explained", y+1, x+1, marks[x])
			}
			row[x] = Cell{string(chars[x]), st}
		}
		s.Cells = append(s.Cells, row)
	}
	return s, nil
}

func inside(line, before string, cols int) ([]rune, error) {
	l, ok := strings.CutPrefix(line, before)
	l, closed := strings.CutSuffix(l, "|")
	r := []rune(l)
	if !ok || !closed || len(r) != cols {
		return nil, fmt.Errorf("%q is not %q and %d columns", line, before, cols)
	}
	return r, nil
}

// Lines is the text of each row, without styles.
func (s Screen) Lines() []string {
	var out []string
	for _, row := range s.Cells {
		out = append(out, text(row))
	}
	return out
}
