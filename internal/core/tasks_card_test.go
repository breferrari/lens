package core

import (
	"testing"
	"time"
)

func TestThePullRequestOfATask(t *testing.T) {
	t.Parallel()
	b := Board{Dir: "/shop", Trees: []Site{{Folder: "/shop", Newest: []string{"A-1"}}, {Folder: "/shop.cart", Named: []string{"A-2"}}, {Folder: "/shop.gone", Named: []string{"A-3"}}}}
	r := Repo{Dir: "/shop"}
	r.Trees.Set([]Tree{{Folder: "/shop", Branch: "main", Main: true}, {Folder: "/shop.cart", Branch: "a-2-cart"}}, nil, time.Time{})
	r.Pulls.Set([]Pull{{Number: 7, Branch: "a-2-cart"}, {Number: 8, Branch: "a-3-gone"}}, nil, time.Time{})
	p := Picture{Repos: []Repo{{Dir: "/other"}, r}}
	for key, want := range map[string]int{"A-1": 0, "A-2": 7, "A-3": 0, "A-4": 0} {
		if q, _ := p.PullFor(b, Task{Key: key}); q.Number != want {
			t.Errorf("%s has #%d, want #%d", key, q.Number, want)
		}
	}
}

func TestWhatWasDoneToday(t *testing.T) {
	t.Parallel()
	east := time.FixedZone("east", 3*3600)
	now := time.Date(2026, 1, 2, 10, 0, 0, 0, east)
	at := func(ago time.Duration) time.Time { return now.Add(-ago).UTC() }
	b := Board{Statuses: []string{"To Do", "Doing", "Done"}, Tasks: []Task{
		{ID: "early", Status: "Done", Moved: at(9 * time.Hour)}, {ID: "late", Status: "Done", Moved: at(time.Hour)},
		{ID: "yesterday", Status: "Done", Moved: at(11 * time.Hour)}, {ID: "open", Status: "Doing", Moved: at(time.Hour)}, {ID: "never", Status: "Done"},
	}}
	var got string
	for _, x := range b.DoneOn(now) {
		got += x.ID + " "
	}
	if got != "late early " { // 1 o'clock here is still the day before in UTC
		t.Errorf("got %s", got)
	}
}
