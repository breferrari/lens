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
