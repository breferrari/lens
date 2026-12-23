package screen

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The columns are the ones Rex 1.0.1 gave. The test with the real Rex in internal/rex asks for them again.
func TestWidthIsWhatRexDraws(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]int{
		"abc": 3, "é": 1, "e\u0301": 1, "a" + strings.Repeat("\u0301", 20): 1, "日本": 4, "한": 2, "\u1112\u1161\u11ab": 2, "Ａ": 2, "ｶ": 1,
		"●…⌂▲": 4, "✅": 2, "⌚": 2, "⚠": 1, "⚠\ufe0f": 2, "❤": 1, "❤\ufe0f": 2, "⌚\ufe0e": 1, "1\ufe0f\u20e3": 2, "a\ufe0f": 1,
		"👨\u200d👩\u200d👧": 2, "👩\u200d❤\ufe0f\u200d👨": 2, "👩🏽\u200d💻": 2, "🏳\ufe0f\u200d🌈": 2, "👍🏽": 2, "☝🏽": 2, "a🏽": 3, "日🏽": 4,
		"🇧🇷": 2, "🇧🇷🇧": 4, "🇧🇷🇧🇷": 4, "🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f": 2,
		"日\u200d本": 4, "a\u200bb": 2, "a\ufeffb": 2, "a\u00adb": 3, "कि": 2, "שלום": 4, "سلام": 4, "": 0,
	} {
		if got := Width(text); got != want {
			t.Errorf("Width(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestACharacterIsNeverCut(t *testing.T) {
	t.Parallel()
	const family = "👨\u200d👩\u200d👧"
	var got []string
	for p := range parts("a" + family + "e\u0301🇧🇷🇩🇪1\ufe0f\u20e3") {
		got = append(got, p)
	}
	if want := []string{"a", family, "e\u0301", "🇧🇷", "🇩🇪", "1\ufe0f\u20e3"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, c := range []struct {
		in   string
		w    int
		want string
	}{{family + family, 3, family + "…"}, {family + "ab", 4, family + "ab"}, {"🇧🇷🇩🇪", 3, "🇧🇷…"}, {"👍🏽👍🏽", 2, "…"}} {
		if got := clip(c.in, c.w); got != c.want {
			t.Errorf("clip(%q, %d) = %q, want %q", c.in, c.w, got, c.want)
		}
	}
	if got, want := wrap(family+family+" "+family, 4), []string{family + family, family}; !reflect.DeepEqual(got, want) {
		t.Errorf("wrap gave %q, want %q", got, want)
	}

	f := blank(6, 1)
	if end := f.put(0, 0, family+"e\u0301⚠\ufe0fz", Style{}); end != 6 {
		t.Errorf("the text ends at column %d, want 6", end)
	}
	for x, want := range []string{family, "", "e\u0301", "⚠\ufe0f", "", "z"} {
		if got := f.Rows[0][x].Text; got != want {
			t.Errorf("column %d has %q, want %q", x, got, want)
		}
	}
}
