package core

import "testing"

func TestASessionAtRestThatEndsInAQuestionWaits(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		state State
		last  string
		want  string // the question
	}{
		"a question":                       {AtRest, "Shall I merge it?", "Shall I merge it?"},
		"only its last paragraph":          {AtRest, "It is done.\n\nAll of it passed.\nShall I merge it?\n", "All of it passed.\nShall I merge it?"},
		"a line of spaces between":         {AtRest, "It is done.\n  \t\nMerge?", "Merge?"},
		"emphasis and brackets after it":   {AtRest, "**Shall I (or you) merge it?** _)\"”", "**Shall I (or you) merge it?** _)\"”"},
		"a question before the end":        {AtRest, "Merge it? I would wait.", ""},
		"a question one paragraph earlier": {AtRest, "Merge it?\n\nI would wait.", ""},
		"a mark inside code":               {AtRest, "Run `a?`", ""},
		"nothing said":                     {AtRest, "", ""},
		"only spaces":                      {AtRest, " \n\n ", ""},
		"still working":                    {Working, "Shall I merge it?", ""},
		"not known":                        {Unknown, "Shall I merge it?", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := Session{State: c.state, Last: c.last}
			if got := s.Question(); got != c.want || s.Waiting() != (c.want != "") {
				t.Errorf("got the question %q, waiting %v; want %q", got, s.Waiting(), c.want)
			}
		})
	}
	if s := (Session{State: Asking, Last: "Which one?"}); !s.Waiting() || s.Question() != "" {
		t.Error("a prompt is what waits, not the message before it")
	}
}

// Being shown as waiting changes nothing about typing.
func TestAQuestionInTheLastMessageDoesNotChangeTyping(t *testing.T) {
	t.Parallel()
	for _, records := range [][]Record{nil, {rec(AtRest, 7)}, {rec(Working, 7)}, {rec(Asking, 7)}} {
		var got [2]Session
		for i, last := range []string{"Done.", "Shall I?"} {
			got[i] = Place([]Session{{ID: "a", PID: 7, State: AtRest, Last: last}}, []Pane{{ID: "p", PIDs: []int{7}, Records: records}}, full)[0]
		}
		if got[0].MayType() != got[1].MayType() || got[0].NoTyping != got[1].NoTyping {
			t.Errorf("with the records %+v: %v, %q became %v, %q", records, got[0].MayType(), got[0].NoTyping, got[1].MayType(), got[1].NoTyping)
		}
	}
}
