package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

// Notes is the name of the file in a release that says what changed, in it and in every release before it. So whoever
// skipped some needs only the newest one.
const Notes = "notes.json"

// NotesFile is what is in that file, the newest version first.
type NotesFile struct {
	Versions []Version `json:"versions"`
}

// Version is what a release says about itself. A release without a headline and without notes is not in the file.
type Version struct {
	Version  string `json:"version"`
	Headline string `json:"headline,omitempty"`
	Notes    []Note `json:"notes,omitempty"` // first those with You, then by kind
}

// Note is one change, in a sentence for whoever uses Lens.
type Note struct {
	Kind Kind   `json:"kind"`
	You  bool   `json:"you,omitempty"` // the user has to do something themselves
	Text string `json:"text"`
}

// Kind is what a change is to the user.
type Kind string

const (
	New    Kind = "new"
	Better Kind = "better"
	Fixed  Kind = "fixed"
	Also   Kind = "also" // nobody said which, or this Lens does not know it
)

// ReadNotes reads the file of notes of a release. It gives nothing unless a key signed the checksums for this version
// and the file is the one in them. The texts are safe to draw, each on one line. A note without a text is left out.
func ReadNotes(keys []Key, version string, file, sums, signature []byte) ([]Version, error) {
	if err := Verify(keys, version, sums, signature); err != nil {
		return nil, err
	}
	if !slices.Contains(slices.Collect(strings.Lines(string(sums))), Sum(Notes, file)) {
		return nil, errors.New("the notes are not the ones that were signed")
	}
	var f NotesFile
	if err := json.Unmarshal(file, &f); err != nil {
		return nil, fmt.Errorf("read the notes: %w", err)
	}
	for i := range f.Versions {
		v := &f.Versions[i]
		v.Version, v.Headline = OneLine(v.Version), OneLine(v.Headline)
		for j := range v.Notes {
			n := &v.Notes[j]
			n.Text = OneLine(n.Text)
			if !slices.Contains([]Kind{New, Better, Fixed}, n.Kind) {
				n.Kind = Also
			}
		}
		v.Notes = slices.DeleteFunc(v.Notes, func(n Note) bool { return n.Text == "" })
	}
	return f.Versions, nil
}

// OneLine makes a text from outside safe to draw, and puts it on one line.
func OneLine(s string) string { return strings.Join(strings.Fields(core.Readable(s)), " ") }

// Since gives the releases that are newer than a build, up to a version, in the order of the file. A build from the source
// knows no release of its own, so it gets only that version.
func Since(all []Version, from Build, to string) (out []Version) {
	last, err := numbers(to)
	if err != nil {
		return nil
	}
	for _, v := range all {
		n, err := numbers(v.Version)
		if err != nil || slices.Compare(n, last) > 0 {
			continue
		}
		if from.name == "" && v.Version == to || from.name != "" && slices.Compare(n, from.number) > 0 {
			out = append(out, v)
		}
	}
	return out
}
