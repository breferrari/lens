package core

import (
	"errors"
	"testing"
	"time"
)

var epoch = time.Unix(1000, 0)

var full = Abilities{Status: "", Send: ""}

func rec(state State, pid int) Record { return Record{ID: "1", State: state, PID: pid} }

func part(r Record) Record { r.Part = "sub"; return r }

func TestPlaceDecidesWhatIsShownAndWhetherItMayType(t *testing.T) {
	t.Parallel()
	const noStatus = "cannot tell which question is open"
	for name, c := range map[string]struct {
		file    State
		records []Record
		can     Abilities
		want    State
		typing  bool
		why     string
	}{
		"both say asking":             {Asking, []Record{rec(Asking, 7)}, full, Asking, true, ""},
		"both say at rest":            {AtRest, []Record{rec(AtRest, 7)}, full, AtRest, true, ""},
		"they disagree":               {Working, []Record{rec(Asking, 7)}, full, Asking, false, "its state just changed"},
		"no record":                   {Asking, nil, full, Asking, false, "its state is not known yet"},
		"a record of another program": {Asking, []Record{rec(AtRest, 8)}, full, Asking, false, "its state is not known yet"},
		"a state nobody knows":        {Asking, []Record{rec(Unknown, 7)}, full, Asking, false, "its state is not known yet"},
		"two records":                 {Asking, []Record{rec(Working, 7), rec(AtRest, 7)}, full, Asking, false, "its state is not known yet"},
		"one asks, one works":         {Asking, []Record{rec(Working, 7), rec(Asking, 7)}, full, Asking, true, ""},
		"one asks, another's asks":    {Asking, []Record{rec(Asking, 7), rec(Asking, 8)}, full, Asking, true, ""},
		"two ask":                     {Asking, []Record{rec(Asking, 7), rec(Asking, 7)}, full, Asking, false, "its state is not known yet"},
		"two that do not ask":         {Working, []Record{rec(Working, 7), rec(AtRest, 7)}, full, Working, false, "its state is not known yet"},
		"it works, and a part of it":  {Working, []Record{rec(Working, 7), part(rec(Working, 7))}, full, Working, true, ""},
		"done, but a part works":      {Working, []Record{rec(AtRest, 7), part(rec(Working, 7))}, full, Working, true, ""},
		"it works, and one asks":      {Working, []Record{rec(Working, 7), rec(Asking, 7)}, full, Asking, false, "its state just changed"},
		"a terminal without Status":   {Asking, nil, Abilities{Status: noStatus, Send: ""}, Asking, false, noStatus},
		"a terminal that cannot type": {Asking, []Record{rec(Asking, 7)}, Abilities{Status: "", Send: "it is read only"}, Asking, false, "it is read only"},
		"an ability nobody mentioned": {Asking, []Record{rec(Asking, 7)}, Abilities{Status: ""}, Asking, false, "this terminal does not say whether it can do that"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := Place([]Session{{ID: "a", PID: 7, State: c.file}}, []Pane{{ID: "p", PIDs: []int{1, 7}, Records: c.records}}, c.can)[0]
			if got.State != c.want || got.MayType() != c.typing || got.NoTyping != c.why {
				t.Errorf("got %q, may type %v, %q; want %q, %v, %q", got.State, got.MayType(), got.NoTyping, c.want, c.typing, c.why)
			}
		})
	}
}

// Invariant 3: without a pane that is known for certain, nothing may type.
func TestInvariant3PaneOnlyWhenCertain(t *testing.T) {
	t.Parallel()
	r := []Record{rec(Asking, 7)}
	for name, c := range map[string]struct {
		pid   int
		panes []Pane
		want  PaneID
	}{
		"one pane runs it":  {7, []Pane{{ID: "p", PIDs: []int{7}, Records: r}, {ID: "q", PIDs: []int{8}}}, "p"},
		"no pane runs it":   {7, []Pane{{ID: "q", PIDs: []int{8}}}, ""},
		"two panes name it": {7, []Pane{{ID: "p", PIDs: []int{7}, Records: r}, {ID: "q", PIDs: []int{7}, Records: r}}, ""},
		"no process number": {0, []Pane{{ID: "p", PIDs: []int{0}, Records: r}}, ""},
		"no panes at all":   {7, nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := Place([]Session{{PID: c.pid, State: Asking}}, c.panes, full)[0]
			if got.Pane != c.want {
				t.Errorf("got pane %q, want %q", got.Pane, c.want)
			}
			if c.want == "" && (got.MayType() || got.NoTyping == "") {
				t.Errorf("without a pane it may type: %v, reason %q", got.MayType(), got.NoTyping)
			}
		})
	}
	if (Session{}).MayType() {
		t.Error("a session nobody placed may type")
	}
}

func TestAPaneThatCannotBeReadAllowsNoTyping(t *testing.T) {
	t.Parallel()
	got := Place([]Session{{PID: 7, State: Asking}}, []Pane{{ID: "p", PIDs: []int{7}, Err: errors.New("stopped")}}, full)[0]
	if got.MayType() || got.Pane != "p" || !got.Waiting() || got.NoTyping != "its state could not be read" {
		t.Errorf("got %+v", got)
	}
}

func TestWaitingComesFirst(t *testing.T) {
	t.Parallel()
	got := Place([]Session{{Name: "b", State: Working}, {Name: "c", State: Asking}, {Name: "a", State: AtRest}, {Name: "d", State: AtRest, Last: "Shall I?"}}, nil, full)
	if got[0].Name != "c" || got[1].Name != "d" || got[2].Name != "a" || got[3].Name != "b" {
		t.Errorf("got %v", got)
	}
}

func TestClean(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"a\x1b[31mred\x1b[0m":  "ared",
		"\x1b]52;c;aGk=\x07ok": "ok",
		"\x1b]0;t\x1b\\ok":     "ok",
		"a\r\nb\tc":            "a\nb    c",
		"x\u202ey\u0085z\x7f":  "xyz",
		"bad \xff byte":        "bad \ufffd byte",
		"é 日本 🙂":               "é 日本 🙂",
		"\x1b[":                "",
	} {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

// Invariant 8: a source that failed keeps what it last knew, and says that it failed.
func TestInvariant8FailedSourceIsNotEmpty(t *testing.T) {
	t.Parallel()
	var s Source[[]int]
	if s.Known() {
		t.Error("a source that never answered counts as known")
	}
	s.Set([]int{1}, nil, epoch)
	s.Set(nil, errors.New("gone"), epoch.Add(1))
	if len(s.Value) != 1 || s.Err == nil || !s.At.Equal(epoch) {
		t.Errorf("after a failure: %+v", s)
	}
	s.Set(nil, nil, epoch.Add(2))
	if len(s.Value) != 0 || s.Err != nil || !s.Known() {
		t.Errorf("after an empty answer: %+v", s)
	}
}

func TestARefusedStartSaysWhereLensIs(t *testing.T) {
	t.Parallel()
	for want, e := range map[string]Elsewhere{
		"a Lens pane is already running":           {},
		"a Lens pane is already running in “Shop”": {Pane: "s/b", Label: "Shop"},
	} {
		if got := e.Error(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
