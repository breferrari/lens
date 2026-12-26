package screen

import (
	"iter"
	"unicode"
)

const (
	joiner  = 0x200d // draws the pictures on both sides as one
	inText  = 0xfe0e // asks for the letter form of a picture
	inColor = 0xfe0f
)

// simple says whether each byte of a text is one character in one column. Most texts are like that.
func simple(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// parts gives what the user sees as one character, with its columns. It is never cut in two.
func parts(s string) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		from, w := 0, 0
		var first, last rune
		flags := 0 // letters of a flag so far: two of them are one flag
		for i, r := range s {
			if i > 0 && !joins(first, last, r, flags) {
				if !yield(s[from:i], w) {
					return
				}
				from, w, first, flags = i, 0, 0, 0
			}
			if first == 0 {
				first = r
			}
			if isFlag(r) {
				flags++
			}
			switch {
			case r == inColor && unicode.Is(pictures, last):
				w = 2
			case r == inText && last < 0x2e80 && unicode.Is(wide, last):
				w = 1
			default:
				w = min(2, w+runeWidth(r))
			}
			last = r
		}
		if from < len(s) {
			yield(s[from:], w)
		}
	}
}

// joins says whether r belongs to the character before it.
func joins(first, last, r rune, flags int) bool {
	switch {
	case (r < 0x300 || isDrawn(r)) && last != joiner: // most letters, and a long text asks about every one of them
		return false
	case runeWidth(r) == 0, unicode.Is(unicode.Mc, r):
		return true
	case last == joiner:
		return isPicture(first) && isPicture(r)
	case isTone(r):
		return isPicture(last)
	}
	return isFlag(r) && flags == 1 && isFlag(last)
}

// isDrawn says whether r is one of the lines, blocks and simple shapes that cards are made of.
func isDrawn(r rune) bool { return r >= 0x2500 && r < 0x25fd }

func isFlag(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

func isTone(r rune) bool { return r >= 0x1f3fb && r <= 0x1f3ff }

func isPicture(r rune) bool {
	if isFlag(r) || isTone(r) {
		return false
	}
	return r > '9' && unicode.Is(pictures, r) || (r < 0x2e80 || r >= 0x1f000 && r < 0x20000) && unicode.Is(wide, r)
}

// runeWidth is the columns of a character that stands alone.
func runeWidth(r rune) int {
	switch {
	case r < 0x300, isDrawn(r):
		return 1
	case unicode.In(r, unicode.Mn, unicode.Me), r >= 0x1160 && r <= 0x11ff, r >= 0xd7b0 && r <= 0xd7fb, // the later letters of a Hangul syllable
		r >= 0x200b && r <= 0x200f, r >= 0x2028 && r <= 0x202e, r >= 0x2060 && r <= 0x206f, r == 0x061c, r == 0xfeff, r >= 0xe0000 && r <= 0xe0fff,
		r == 0x3164, r == 0xffa0, r >= 0x1bca0 && r <= 0x1bca3, r >= 0x1d173 && r <= 0x1d17a: // blanks and marks that show nothing
		return 0
	case unicode.Is(wide, r):
		return 2
	}
	return 1
}

// Width is how many columns a text takes.
func Width(s string) (n int) {
	if simple(s) {
		return len(s)
	}
	for _, w := range parts(s) {
		n += w
	}
	return n
}
