package core

import "testing"

func TestAnEditIsForWhatTheUserRead(t *testing.T) {
	t.Parallel()
	k := Task{
		Criteria:  []Check{{Number: 7, Place: 1, Text: "one"}, {Number: 1, Text: "moved in"}, {Number: 2, Place: 2, Text: "two", Checked: true}},
		Finishing: []Check{{Place: 1, Text: "merged"}},
		Asks:      []Question{{Number: 2, Text: "Which?"}, {Text: "No number"}},
	}
	for name, c := range map[string]struct {
		Edit
		there, made bool
	}{
		"open":                          {Edit{Kind: TickCriterion, At: 1, Text: "one"}, true, false},
		"already ticked":                {Edit{Kind: TickCriterion, At: 2, Text: "two"}, true, true},
		"take it away":                  {Edit{Kind: TickCriterion, At: 2, Text: "two", Clear: true}, true, false},
		"already taken away":            {Edit{Kind: TickCriterion, At: 1, Text: "one", Clear: true}, true, true},
		"other words":                   {Edit{Kind: TickCriterion, At: 1, Text: "uno"}, false, false},
		"its number, not its place":     {Edit{Kind: TickCriterion, At: 7, Text: "one"}, false, false},
		"not in the list of Backlog.md": {Edit{Kind: TickCriterion, Text: "moved in"}, false, false},
		"the other list":                {Edit{Kind: TickFinishing, At: 1, Text: "merged"}, true, false},
		"past the end":                  {Edit{Kind: TickFinishing, At: 2, Text: "merged"}, false, false},
		"a question":                    {Edit{Kind: AnswerQuestion, At: 2, Text: "Which?"}, true, false},
		"another question":              {Edit{Kind: AnswerQuestion, At: 2, Text: "What?"}, false, false},
		"one that has an answer":        {Edit{Kind: AnswerQuestion, At: 1, Text: "Which?"}, false, false},
		"nothing":                       {Edit{At: 1, Text: "one"}, false, false},
	} {
		if there, made := c.Of(k); there != c.there || made != c.made && there {
			t.Errorf("%s: %v, %v", name, there, made)
		}
	}
}
