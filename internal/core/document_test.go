package core

import (
	"reflect"
	"testing"
)

func TestFindRefs(t *testing.T) {
	t.Parallel()
	file := func(name string, line int) Ref { return Ref{Kind: RefFile, Name: name, Line: line} }
	for in, want := range map[string][]Ref{
		"see src/search.ts, please":        {file("src/search.ts", 0)},
		"~/shelf/cart.ts:30 for the code":  {file("~/shelf/cart.ts", 30)},
		"(/tmp/a.txt)":                     {file("/tmp/a.txt", 0)},
		"[the plan](../docs/plan.md)":      {file("../docs/plan.md", 0)},
		"a.go:3:14 is wrong":               {file("a.go", 3)},
		"-rf.txt":                          {file("-rf.txt", 0)},
		"nothing at all":                   nil,
		"src/ and Makefile":                nil,
		"é/ü.md":                           nil, // as in the prototype, only plain letters
		"a.go:99999999999999999999 is far": {file("a.go", 0)},
		// Recognised, so that a tap on one never opens a file beside it. They lead nowhere yet.
		"#42":                      {{}},
		"acme/shop-api#42":         {{}},
		"https://example.com/a.md": {{}},
		"[[how long carts.md]]":    {{}},
		"#42 and a.md":             {{}, file("a.md", 0)},
	} {
		var got []Ref
		for _, f := range FindRefs(in) {
			got = append(got, f.Ref)
			if f.From < 0 || f.From >= f.To || f.To > len(in) {
				t.Errorf("%q: found at %d to %d", in, f.From, f.To)
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v, want %v", in, got, want)
		}
	}
}

// Invariant 5: what is invisible may not change what is seen, and must not swallow what follows it either.
func TestInvariant5InvisibleMarksAreTakenOut(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"a\u200eb\u200fc\u061cd":          "abcd", // direction
		"\ufeffa\u2060b\u00adc":           "abc",  // no width
		"a\u2028b\u2029c":                 "abc",  // line ends that only some programs see
		"a\U000e0041b":                    "ab",
		"👩\u200d💻 می\u200cخواهم":          "👩\u200d💻 می\u200cخواهم", // these two shape letters
		"\x1b]0;never closed\nthe rest":   "\nthe rest",
		"\x1bPnever closed\nthe rest\x07": "\nthe rest",
		"a\r\n\tb\x1b[31mc\n":             "a\n    bc\n", // and all that Clean does
	} {
		if got := Readable(in); got != want {
			t.Errorf("Readable(%q) = %q, want %q", in, got, want)
		}
	}
	// Who decides whether a question can be answered has to see them.
	if got := Clean("a\u200bb"); got != "a\u200bb" {
		t.Errorf("Clean hides an invisible character from the check for questions: %q", got)
	}
}
