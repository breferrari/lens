package core

import "testing"

func TestSeenBelongsToOneRecord(t *testing.T) {
	t.Parallel()
	a, b := Record{ID: "1", State: "blocked"}, Record{ID: "2", State: "blocked"}
	for name, c := range map[string]struct {
		s    Seen
		want bool
	}{
		"the same before and after": {Seen{Before: []Record{a}, After: []Record{a}}, true},
		"asked again in between":    {Seen{Before: []Record{a}, After: []Record{b}}, false},
		"gone after":                {Seen{Before: []Record{a}}, false},
		"two at once":               {Seen{Before: []Record{a, b}, After: []Record{a, b}}, false},
		"without an id":             {Seen{Before: []Record{{}}, After: []Record{{}}}, false},
		"nothing":                   {Seen{}, false},
	} {
		if _, ok := c.s.Record(); ok != c.want {
			t.Errorf("%s: got %v, want %v", name, ok, c.want)
		}
	}
}

func TestPartIsWholeOrNothing(t *testing.T) {
	t.Parallel()
	s := Seen{Lines: []Line{{Text: "a"}, {Text: "b"}, {Text: "c"}}}
	for p, want := range map[Part]int{{0, 3}: 3, {1, 2}: 1, {}: 0, {2, 1}: 0, {-1, 2}: 0, {1, 4}: 0, {3, 3}: 0} {
		if l, ok := p.Of(s); len(l) != want || ok != (want > 0) {
			t.Errorf("%+v gave %d lines and %v, want %d", p, len(l), ok, want)
		}
	}
}
