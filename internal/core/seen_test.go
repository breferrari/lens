package core

import "testing"

// Invariant 1: what is open is certain only if one record held during the whole look.
func TestInvariant1SeenBelongsToOneRecord(t *testing.T) {
	t.Parallel()
	a, b := Record{ID: "1", State: Asking}, Record{ID: "2", State: Asking}
	w, x, r := Record{ID: "3", State: Working}, Record{ID: "4", State: Working}, Record{ID: "5", State: AtRest}
	sub := Record{ID: "6", State: Working, Part: "sub"}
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

		// While a subagent asks, the session reports beside it that it works.
		"one asks, one works":                {Seen{Before: []Record{w, a}, After: []Record{a, w}}, true},
		"one asks, the other changed":        {Seen{Before: []Record{w, a}, After: []Record{x, a}}, true},
		"one asks, the other came":           {Seen{Before: []Record{a}, After: []Record{a, w}}, true},
		"one asks, the other works, another": {Seen{Before: []Record{w, a}, After: []Record{w, b}}, false},
		"a second one asks after":            {Seen{Before: []Record{a}, After: []Record{a, b}}, false},
		"it asks only before":                {Seen{Before: []Record{w, a}, After: []Record{w}}, false},
		"it asks only after":                 {Seen{Before: []Record{w}, After: []Record{w, a}}, false},
		"one at rest":                        {Seen{Before: []Record{r}, After: []Record{r}}, true},
		"two that do not ask":                {Seen{Before: []Record{w, r}, After: []Record{w, r}}, false},
		"only a part of it":                  {Seen{Before: []Record{sub}, After: []Record{sub}}, false},
	} {
		got, ok := c.s.Record()
		if ok != c.want {
			t.Errorf("%s: got %v, want %v", name, ok, c.want)
		}
		if ok && len(c.s.Before) > 1 && got != a {
			t.Errorf("%s: got %+v, want the one that asks", name, got)
		}
	}
}

// A subagent or a command in the background has a record of its own. The session works as long as one of them does.
func TestInvariant1WhatRunsBesideASession(t *testing.T) {
	t.Parallel()
	at := func(id string, s State, part string) Record { return Record{ID: id, State: s, Part: part, PID: 7} }
	w, r, a := at("1", Working, ""), at("2", AtRest, ""), at("3", Asking, "")
	for name, c := range map[string]struct {
		before, after []Record
		want          State // Unknown: not certain
		quiet         bool
	}{
		"it works, and a part of it":   {[]Record{w, at("4", Working, "x")}, nil, Working, true},
		"it is done, a part works":     {[]Record{r, at("4", Working, "x")}, nil, Working, true},
		"both are done":                {[]Record{r, at("4", AtRest, "x")}, nil, AtRest, true},
		"a part of it asks":            {[]Record{w, at("4", Asking, "x")}, nil, Asking, false},
		"it asks, and a part works":    {[]Record{a, at("4", Working, "x")}, nil, Asking, false},
		"it took a step in between":    {[]Record{w}, []Record{at("9", Working, "")}, Unknown, true},
		"it finished in between":       {[]Record{w}, []Record{r}, Unknown, true},
		"it asked in between":          {[]Record{w}, []Record{a}, Unknown, false},
		"its state has no word":        {[]Record{at("5", Unknown, "")}, nil, Unknown, false},
		"another program in between":   {[]Record{w}, []Record{{ID: "1", State: Working, PID: 8}}, Unknown, false},
		"it has two, and none is part": {[]Record{w, r}, nil, Unknown, false},
	} {
		if c.after == nil {
			c.after = c.before
		}
		s := Seen{Before: c.before, After: c.after}
		got, _ := s.Record()
		if _, quiet := s.Quiet(); got.State != c.want || quiet != c.quiet {
			t.Errorf("%s: got %q and quiet %v, want %q and %v", name, got.State, quiet, c.want, c.quiet)
		}
	}
	if r.State != AtRest {
		t.Error("the look itself was changed")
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
