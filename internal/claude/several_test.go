package claude

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func (c capture) page() (page, string) {
	var msg string
	if len(c.seen.Before) > 0 {
		msg = c.seen.Before[0].Msg
	}
	return several(c.seen.Lines, msg)
}

func TestAPageOfSeveralQuestions(t *testing.T) {
	t.Parallel()
	pages := []pick{
		{key: "1", lines: []string{"Search", "Find products by keyword or filter"}, cursor: true},
		{key: "2", lines: []string{"Cart", "Review items and quantities before buying"}},
		{key: "3", lines: []string{"Checkout", "Enter payment and shipping details to place the order"}},
	}
	first := page{
		questions: []tab{{title: "Pages"}, {title: "Colour"}}, open: 1, many: true,
		ask: "Which pages should be ready first?", picks: pages, own: "4",
	}
	ticked := first
	ticked.questions = []tab{{title: "Pages", answered: true}, {title: "Colour"}}
	ticked.picks = slices.Clone(pages)
	ticked.picks[0].ticked = true
	want := map[string]page{
		"multi":            first,
		"multi-one-picked": ticked,
		"multi-tab2": { // the record names the first question, and only the colours of the titles could say which one this is
			questions: ticked.questions, ask: "Which colour?", own: "3",
			picks: []pick{{key: "1", lines: []string{"Blue", "Blue colour scheme"}, cursor: true}, {key: "2", lines: []string{"Green", "Green colour scheme"}}},
		},
	}
	for name, c := range load(t) {
		got, why := c.page()
		if w, ok := want[name]; !ok {
			if why == "" || !reflect.DeepEqual(got, page{}) {
				t.Errorf("%s: it is no such page, but got %+v, %q", name, got, why)
			}
		} else if got.part.To <= got.part.From {
			t.Errorf("%s: no lines to compare", name)
		} else if got.part = (core.Part{}); why != "" || !reflect.DeepEqual(got, w) {
			t.Errorf("%s:\n got %+v, %q\nwant %+v", name, got, why, w)
		}
	}
}

// Reading such a page changes nothing yet: Lens still offers no answer.
func TestSeveralQuestionsAreStillRefused(t *testing.T) {
	t.Parallel()
	all := load(t)
	refused(t, all["multi"].read(), pickMany)
	refused(t, all["multi-one-picked"].read(), pickMany)
	refused(t, all["multi-tab2"].read(), manyQuestions)
}

func TestWhatNoCaptureShowsIsNotRead(t *testing.T) {
	t.Parallel()
	all := load(t)
	for name, x := range map[string]struct{ of, old, new string }{
		"no title":                {"multi", "Ask  Pages   Colour   Submit", "Ask"},
		"one question":            {"multi", "Pages   Colour   Submit", "Pages   Submit"},
		"no last page":            {"multi", "   Submit", ""},
		"five questions":          {"multi", "Colour   Submit", "B   C   D   E   Submit"},
		"another mark":            {"multi", "Pages   Colour", "Pages ✗   Colour"},
		"titles in two rows":      {"multi", "   Submit\n", "\n   Submit\n"},
		"no empty line":           {"multi", "Submit\n\n", "Submit\n"},
		"no question":             {"multi", "  Which pages should be ready first?\n", ""},
		"another tick":            {"multi", "1. [ ]", "1. [x]"},
		"one row without a box":   {"multi", "2. [ ] Cart", "2. Cart"},
		"a row is gone":           {"multi", "    2. [ ] Cart\n", ""},
		"no Next":                 {"multi", "       Next\n", ""},
		"cursor on Next":          {"multi", "       Next\n", "  ❯    Next\n"},
		"no row for own words":    {"multi-tab2", "    3. Type something else\n", ""},
		"own words are there":     {"multi-tab2", "3. Type something else", "3. Red"},
		"other keys":              {"multi-tab2", "enter to select", "enter to submit"},
		"keys of the other sort":  {"multi-tab2", "enter to select", "space to toggle"},
		"no line above":           {"multi-tab2", strings.Repeat("─", 100), ""},
		"boxes, but takes one":    {"multi", "space to toggle", "enter to select"},
		"cursor on the free row":  {"multi-tab2", "    3. Type", "  ❯ 3. Type"},
		"a sign that nobody sees": {"multi-tab2", "Which colour?", "Which\u200b colour?"},
		"something is hidden":     {"multi-tab2", "       Blue colour scheme", "       ↓ 4 more lines"},
	} {
		c := all[x.of]
		text := texts(c.seen.Lines)
		at := strings.LastIndex(text, x.old)
		if at < 0 {
			t.Fatalf("%s: %q is not there", name, x.old)
		}
		c = c.with(text[:at] + x.new + text[at+len(x.old):])
		if got, why := c.page(); why == "" || !reflect.DeepEqual(got, page{}) {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

// Invariant 1: the first question is known by the record only. When that names something else, Lens cannot tell which one is open.
func TestInvariant1WhichQuestionIsOpenIsNeverGuessed(t *testing.T) {
	t.Parallel()
	c := load(t)["multi"]
	for _, msg := range []string{"", "answer: Which colour? (Blue · Green)", "answer: Which pages should be ready first? (Search · Cart)", "answer: Which pages should be ready last? (Search · Cart · Checkout)"} {
		if got, why := several(c.seen.Lines, msg); why != "" || got.open != 0 {
			t.Errorf("%q: got question %d, %q", msg, got.open, why)
		}
	}
}
