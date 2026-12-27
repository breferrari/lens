package core

import (
	"context"
	"strings"
	"unicode"
)

// Document is something to read or to choose from, as data: it holds no codes for the terminal and no widths, so any
// part can make one and only the screen decides how it is drawn.
type Document struct {
	Ref   Ref // what it is, in full, so that it can be opened again
	Title string
	Sub   string // the line below the title: where it is
	Pull  *Pull  // if it is an open pull request
	Paper *Paper // if it is a pull request, open or not
	Text  []Paragraph
	Items []Item // a list to choose from, in place of Text
	Image *Image // a picture, in place of Text
	Board *Board // if it is the board of a project
	Task  *Task  // if it is one of its tasks
	Brief *Brief // and what that says, in the pieces of its page. Text has all of it for a pane of a few rows
	Mark  int    // the line to point at, from 1; 0 is none
	Start int    // the line to open at, from 0
	Note  string // something to say once, when it opens

	Column  int  // of the board, from 0
	Gallery bool // Items are pictures: one without an Image says in its Sub why
}

// Brief is what a task says.
type Brief struct {
	Criteria, Finishing []Paragraph // one for each line of these lists of the task, without its box
	Text                []Paragraph // all the rest
}

// Paragraph is one line of a text, however many rows it takes on the screen.
type Paragraph struct {
	Spans  []Span
	Indent int    // columns that every row but the first is moved in
	Open   Ref    // what all of it stands for, if that is not a name in it
	Cut    bool   // stays on one row, and what does not fit is not shown: for code
	Table  *Table // in place of Spans. Then Indent is for every row
}

// Table is a table in a text. Each row has a cell for every column.
type Table struct {
	Head    [][]Span // nil if nothing stands in it
	Rows    [][][]Span
	Columns []Align
}

// Align is where the text of a column stands in it.
type Align int

const (
	AlignLeft Align = iota
	AlignMiddle
	AlignRight
)

// Span is a piece of a line that looks the same all along. Its text is safe to show.
type Span struct {
	Text string
	Style
}

// Item is one entry of a list.
type Item struct {
	Title, Sub string
	Open       Ref
	Image      *Image // in a gallery
}

// Image is a picture as data. It is never changed, so the same pointer means the same picture.
type Image struct {
	PNG  []byte
	W, H int // in pixels
}

// Opener turns what a Ref names into a document. A name that is not complete is looked for in the folders, in their
// order. If there is nothing by that name, the error is fs.ErrNotExist.
type Opener interface {
	Open(ctx context.Context, r Ref, folders []string) (Document, error)
}

// Within ends when the context does, also if the disk does not answer: nothing can interrupt a read of a server that is
// gone. What was left behind ends when the disk answers or gives up, and then nobody listens.
func Within[T any](ctx context.Context, work func() (T, error)) (T, error) {
	type result struct {
		got T
		err error
	}
	done := make(chan result, 1)
	go func() {
		got, err := work()
		done <- result{got, err}
	}()
	select {
	case r := <-done:
		return r.got, r.err
	case <-ctx.Done():
		var none T
		return none, ctx.Err()
	}
}

// Color is a colour of the terminal's palette, or an exact one. The zero value is the terminal's own.
type Color struct {
	Kind    ColorKind
	R, G, B uint8 // for Palette, only R: the number of the colour
}

// ColorKind says how to read a Color.
type ColorKind uint8

const (
	Default ColorKind = iota
	Palette
	Exact
)

// Style is how a letter looks.
type Style struct {
	FG, BG                       Color
	Bold, Dim, Italic, Underline bool
}

// Readable is Clean for a text that is only read. It also takes out what is invisible and could reorder or hide what
// stands beside it, and a code without an end hides no more than its own line. Do not use it on a question that can be
// answered: there an invisible character is a reason to refuse, so it has to stay where it can be found.
func Readable(s string) string {
	if isPlain(s) {
		return s
	}
	var b strings.Builder
	for i, l := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(strings.Map(func(r rune) rune {
			if invisible(r) {
				return -1
			}
			return r
		}, Clean(l)))
	}
	return b.String()
}

func invisible(r rune) bool {
	switch r {
	case 0x200c, 0x200d: // shape the letters beside them, in Persian and in emoji
		return false
	case 0x2028, 0x2029: // line ends that only some programs see
		return true
	}
	return unicode.Is(unicode.Cf, r) && !unicode.Is(unicode.Prepended_Concatenation_Mark, r) // which can be seen
}
