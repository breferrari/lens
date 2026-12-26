package core

import "time"

// Release is a version of Lens that everybody can get.
type Release struct {
	Version string    // or "" if there is none
	Made    time.Time // when its commit was
}

// Update is a release that is newer than this Lens, or nothing.
type Update struct {
	Version string
	Made    time.Time // when its commit was
	This    string    // what this Lens is, in words
}

// Installed says where the programs are after an update.
type Installed struct {
	Program string // the new one
	Old     string // the one to go back to, by renaming it to Program
}

// Came is the update that started this Lens, or nothing. The Lens before it says so: nobody guesses it.
type Came struct {
	Version string // what this Lens is
	From    string // the version before it, as Go wrote it into that program
	Was     string // the same in words
}

// News is what one release says about itself. It comes from a file that was signed with the release.
type News struct {
	Version  string
	Headline string // or ""
	Notes    []Note
}

// Note is one change, in a sentence for the user.
type Note struct {
	Kind string // new, better, fixed, or also for any other
	You  bool   // the user has to do something themselves
	Text string
}
