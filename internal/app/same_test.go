package app

import "testing"

// The real program puts a ticked label with a comma or a quote mark into quote marks on the last page, with a backslash
// before a quote mark inside. That is still the answer that was chosen. The first three are as the program showed them.
func TestAnAnswerInQuoteMarksIsTheSame(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct {
		mine, said string
		same       bool
	}{
		"one tick with quote marks":   {`"Store credit" é gift cards`, `"\"Store credit\" é gift cards"`, true},
		"a comma, ticked second":      {"Tea & infusions\nNotebooks [A5, dotted]", `"Notebooks [A5, dotted]", Tea & infusions`, true},
		"quote marks, over two rows":  {"Vestidos \"festa\"\nBolsas de couro", `"Vestidos \"festa\"", Bolsas de couro`, true},
		"plain, as before":            {"Tea\nCoffee", "Coffee, Tea", true},
		"own words keep their marks":  {`2 of them, but "later"`, `2 of them, but "later"`, true},
		"another label in the marks":  {"Tea & infusions\nNotebooks [A5, dotted]", `"Notebooks [A4, dotted]", Tea & infusions`, false},
		"marks around a plain label":  {"Tea", `"Tea"`, false},
		"one more than was chosen":    {"Tea & infusions", `"Notebooks [A5, dotted]", Tea & infusions`, false},
		"a quote mark without a mark": {`Plant pots "Terra"`, `"Plant pots "Terra""`, false},
	} {
		if got := sameAnswer(x.mine, x.said); got != x.same {
			t.Errorf("%s: %q and %q are the same: %v, want %v", name, x.mine, x.said, got, x.same)
		}
	}
}
