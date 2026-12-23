package core

import (
	"reflect"
	"testing"
)

func TestFindRefs(t *testing.T) {
	t.Parallel()
	file := func(name string, line int) Ref { return Ref{Kind: RefFile, Name: name, Line: line} }
	issue := func(name string) Ref { return Ref{Kind: RefIssue, Name: name} }
	note := func(name string) Ref { return Ref{Kind: RefNote, Name: name} }
	search := func(text string) Ref { return Ref{Kind: RefSearch, Name: text} }
	commit := func(name string) Ref { return Ref{Kind: RefCommit, Name: name} }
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
		"#42":                              {issue("#42")},
		"Closes #39.":                      {issue("#39")},
		"acme/shop-api#42":                 {issue("acme/shop-api#42")},
		"#42 and a.md":                     {issue("#42"), file("a.md", 0)},
		"#1234567":                         {search("#1234567")}, // no repository has so many
		"#3a3c54":                          {{}},                 // a colour
		"see https://github.com/acme/shop-api/issues/39.":                {issue("acme/shop-api#39")},
		"(https://github.com/acme/shop-api/pull/42/files#diff-1)":        {issue("acme/shop-api#42")},
		"https://github.com/acme/shop-api/issues/39#issuecomment-7":      {issue("acme/shop-api#39")},
		"https://github.com/acme/shop-api":                               {search("https://github.com/acme/shop-api")},
		"https://example.com/?github.com/acme/shop-api/issues/39":        {search("https://example.com/?github.com/acme/shop-api/issues/39")},
		"https://github.com.example.com/acme/shop-api/issues/39":         {search("https://github.com.example.com/acme/shop-api/issues/39")},
		"Committed 8844baeb.":                                            {commit("8844baeb")},
		"8844baeb0123456789012345678901234567abcd: Start":                {commit("8844baeb0123456789012345678901234567abcd")},
		"8844baeb01234567890123456789012345678901234567890123456789abcd": nil, // too long
		"20261223 and effaced, 8844bae0-1234 or lib/8844baeb, 88b":       nil, // a date, a word, and parts of names
		"8844baeb.txt":                     {file("8844baeb.txt", 0)},
		"https://example.com/a.md":         {search("https://example.com/a.md")}, // not the file beside it
		"see [[how long carts are kept]].": {note("how long carts are kept")},
		"[[ Guest carts | the guests ]]":   {note("Guest carts")},
		"[[shop/Guest carts#Signing in]]":  {note("shop/Guest carts")},
		"[[a.md]] and [[#42]]":             {note("a.md"), issue("#42")},
		"[[#Signing in]]":                  {{}}, // in the same text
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
