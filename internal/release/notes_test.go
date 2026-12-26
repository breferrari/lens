package release

import (
	"slices"
	"testing"
)

const file = `{"versions":[
	{"version":"v1.2.3","headline":"Read\u001b[2J this","notes":[
		{"kind":"better","you":true,"text":"Set it\u202e again.\nNow."},
		{"kind":"later","text":"A kind this Lens does not know."}]},
	{"version":"v1.2.0","notes":[{"kind":"new","text":"Older."}]}]}`

func TestNotesAreReadOnlyIfTheyAreSigned(t *testing.T) {
	private, key := pair(t, "release")
	stranger, _ := pair(t, "stranger")
	sums := Sum("lens-darwin-arm64", []byte("a build")) + Sum(Notes, []byte(file))
	read := func(private, version, content, sums string) ([]Version, error) {
		signature, err := Sign(private, "v1.2.3", []byte(sums))
		if err != nil {
			t.Fatal(err)
		}
		return ReadNotes([]Key{key}, version, []byte(content), []byte(sums), signature)
	}
	for name, c := range map[string]struct{ private, version, content, sums string }{
		"a changed file":    {private, "v1.2.3", file + " ", sums},
		"a file not listed": {private, "v1.2.3", file, Sum("lens-darwin-arm64", []byte("a build"))},
		"another name":      {private, "v1.2.3", file, Sum("old-"+Notes, []byte(file))},
		"another version":   {private, "v1.2.4", file, sums},
		"a stranger's key":  {stranger, "v1.2.3", file, sums},
		"no JSON":           {private, "v1.2.3", "New: x", Sum(Notes, []byte("New: x"))},
	} {
		if got, err := read(c.private, c.version, c.content, c.sums); err == nil || got != nil {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
	got, err := read(private, "v1.2.3", file, sums)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
	want := []Note{{Better, true, "Set it again. Now."}, {Also, false, "A kind this Lens does not know."}}
	if got[0].Headline != "Read this" || !slices.Equal(got[0].Notes, want) || got[1].Notes[0].Text != "Older." {
		t.Errorf("got %+v", got)
	}
}

// What an update brings is every release after the Lens that runs, up to the one that is installed.
func TestWhatIsNewSinceALens(t *testing.T) {
	t.Parallel()
	all := []Version{{Version: "v1.10.0"}, {Version: "v1.9.0"}, {Version: "later"}, {Version: "v1.2.1"}, {Version: "v1.2.0"}, {Version: "v1.1.0"}}
	for _, c := range []struct {
		from, to string
		want     []string
	}{
		{"v1.2.0", "v1.10.0", []string{"v1.10.0", "v1.9.0", "v1.2.1"}},
		{"v1.2.0", "v1.9.0", []string{"v1.9.0", "v1.2.1"}},
		{"v1.9.0", "v1.10.0", []string{"v1.10.0"}},
		{"v1.0.0", "v1.9.5", []string{"v1.9.0", "v1.2.1", "v1.2.0", "v1.1.0"}},
		{"v1.2.1-0.20260101100000-0123456789ab", "v1.10.0", []string{"v1.10.0"}}, // it knows no release of its own
		{"v1.2.0+dirty", "v1.10.0", []string{"v1.10.0"}},
		{"v0.0.0-20260101100000-0123456789ab", "v1.9.5", nil}, // and that one says nothing
		{"v1.2.0", "latest", nil},
	} {
		from, ok := ReadBuild(c.from)
		if !ok {
			t.Fatal(c.from)
		}
		var got []string
		for _, v := range Since(all, from, c.to) {
			got = append(got, v.Version)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("from %s to %s: got %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

func TestANoteWithoutATextIsLeftOut(t *testing.T) {
	t.Parallel()
	private, key := pair(t, "release")
	file := []byte(`{"versions":[{"version":"v1.2.3","notes":[{"kind":"new","text":" \u001b[2J "},{"kind":"new","text":"Something."}]}]}`)
	sums := []byte(Sum(Notes, file))
	signature, err := Sign(private, "v1.2.3", sums)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadNotes([]Key{key}, "v1.2.3", file, sums, signature)
	if err != nil || len(got) != 1 || !slices.Equal(got[0].Notes, []Note{{New, false, "Something."}}) {
		t.Errorf("got %+v, %v", got, err)
	}
}
