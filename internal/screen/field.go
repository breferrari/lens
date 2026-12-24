package screen

import (
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// Field is a text that the user writes, with the cursor between its two parts.
type Field struct{ Before, After string }

// Words is what would be sent.
func (f Field) Words() string { return strings.TrimSpace(f.Before + f.After) }

// Put writes a text at the cursor. It becomes one line, because a line end could send what is not finished.
func (f *Field) Put(text string) {
	f.Before += core.Clean(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(text))
}

// Delete takes away what is before the cursor.
func (f *Field) Delete() { f.Before, _ = split(f.Before) }

// Left moves the cursor over what a person sees as one character.
func (f *Field) Left() {
	rest, last := split(f.Before)
	f.Before, f.After = rest, last+f.After
}

// Right moves it the other way.
func (f *Field) Right() {
	for p := range parts(f.After) {
		f.Before, f.After = f.Before+p, f.After[len(p):]
		return
	}
}

// split takes the last character off a text.
func split(s string) (rest, last string) {
	for p := range parts(s) {
		last = p
	}
	return s[:len(s)-len(last)], last
}

// lay breaks the text into rows of at most w columns, at a space if there is one, and says where the cursor is.
// Nothing is left out. The cursor needs a column too.
func (f Field) lay(w int) (rows []string, y, x int) {
	w = max(2, w-1)
	text, row, wide := f.Before+f.After, "", 0
	for p, n := range parts(text) {
		if wide+n > w && (p != " " || wide > w) { // a space may take the column of the cursor, so that no row begins with it
			keep := row
			if i := strings.LastIndexByte(row, ' '); i >= 0 && p != " " {
				keep = row[:i+1]
			}
			rows, row = append(rows, keep), row[len(keep):]
			wide = Width(row)
		}
		row, wide = row+p, wide+n
	}
	rows = append(rows, row)
	at := len(f.Before)
	for y < len(rows)-1 && at >= len(rows[y]) {
		at -= len(rows[y])
		y++
	}
	return rows, y, Width(rows[y][:at])
}

// written says which rows of the field can be seen, and whether that is all of them.
func (f *Frame) written(v View) (rows []string, y, x int, all bool) {
	w, other := f.W-4, 5    // three rows stay for what the session said
	if barHeight(f.H) > 1 { // an outline, and the button that sends
		w, other = f.W-6, 13
	}
	rows, y, x = v.Writing.lay(w)
	most := max(1, f.H-bodyTop-barHeight(f.H)-other)
	if len(rows) <= most {
		return rows, y, x, true
	}
	from := min(max(0, y-most+1), len(rows)-most)
	return slices.Clone(rows[from : from+most]), y - from, x, false
}

// field draws what the user writes, above the line above the bar.
func (f *Frame) field(v View) (all bool) {
	rows, y, x, all := f.written(v)
	top := f.H - barHeight(f.H) - 1 - len(rows)
	for i, r := range rows {
		f.block(1, top+i, f.W-2, 1, tileBG, nil, false)
		f.put(2, top+i, r, Style{BG: tileBG})
	}
	if c := 2 + x; top+y >= 0 && c < f.W {
		f.Rows[top+y][c].Style = Style{BG: cursorBG, Bold: true}
	}
	if v.Writing.Before+v.Writing.After == "" {
		hint := "write to it"
		if v.Answers != nil {
			hint = "write your answer"
		}
		f.put(4, top, clip(hint, f.W-6), Style{BG: tileBG, Dim: true})
	}
	return all
}
