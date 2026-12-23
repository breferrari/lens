package core

import (
	"fmt"
	"regexp"
	"strconv"
)

// Ref names something that can be opened. It is data that == can compare, so it can sit in what a tap does.
type Ref struct {
	Kind RefKind
	Name string // as it was written, or in full; not cleaned, so make it Readable before showing it
	Line int    // from 1; 0 is none
}

// RefKind says what a Ref names, and so who can open it.
type RefKind string

const (
	NoRef   RefKind = "" // names something that Lens cannot open
	RefFile RefKind = "file"
)

func (r Ref) String() string {
	if r.Line > 0 {
		return fmt.Sprintf("%s:%d", r.Name, r.Line)
	}
	return r.Name
}

// Found is a Ref and the bytes of the text it stands in.
type Found struct {
	Ref
	From, To int
}

// The prototype's rule: a note, an address, a number of an issue, a file.
var refs = regexp.MustCompile(`\[\[[^\]]+\]\]|https?://[^\s)]+|(?:[\w.-]+/[\w.-]+)?#\d+|([\w.~/-]+\.\w+)(?::(\d+))?`)

// FindRefs finds what a text names. What Lens cannot open yet is found too, with NoRef: a tap on it must not open
// something else that stands near.
func FindRefs(text string) (out []Found) {
	for _, m := range refs.FindAllStringSubmatchIndex(text, -1) {
		f := Found{From: m[0], To: m[1]}
		if m[2] >= 0 {
			f.Ref = Ref{Kind: RefFile, Name: text[m[2]:m[3]]}
			if m[4] >= 0 {
				if n, err := strconv.Atoi(text[m[4]:m[5]]); err == nil { // a number too large is no line
					f.Line = n
				}
			}
		}
		out = append(out, f)
	}
	return out
}
