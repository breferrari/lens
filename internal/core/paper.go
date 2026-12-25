package core

import (
	"cmp"
	"slices"
	"time"
)

// Paper is what the page of a pull request shows beside its text.
type Paper struct {
	State        string // OPEN, DRAFT, CLOSED or MERGED
	Repo         string // with its owner
	Number       int
	Title        string
	Author       string
	Labels       []string
	Made         time.Time
	Branch, Base string
	URL          string
	Behind       bool // its base branch, as far as GitHub says so

	Text           []Paragraph // what it says itself, and the comments
	Checks         []Run       // the one to look at first is the first
	Files          []File
	AllFiles       int // how many there are, which can be more than GitHub names
	Added, Removed int // lines
}

// Run is one check of a pull request.
type Run struct {
	Name         string
	How          Going
	Began, Ended time.Time // zero if GitHub does not say
}

// Going is how a check stands. They are in the order in which a page names them.
type Going int

const (
	Broken Going = iota + 1
	GivenUp
	Runs
	Passed
)

// File is one that a pull request changes.
type File struct {
	Path           string
	Added, Removed int // lines
}

// Took is how long a check ran, or runs already.
func (c Run) Took(now time.Time) time.Duration {
	end := c.Ended
	if c.How == Runs {
		end = now
	}
	if c.Began.IsZero() || end.Before(c.Began) {
		return 0
	}
	return end.Sub(c.Began)
}

// InOrder puts what failed first, then what runs, and in each group the slowest first.
func InOrder(list []Run, now time.Time) []Run {
	return slices.SortedStableFunc(slices.Values(list), func(a, b Run) int {
		return cmp.Or(cmp.Compare(a.How, b.How), cmp.Compare(b.Took(now), a.Took(now)))
	})
}
