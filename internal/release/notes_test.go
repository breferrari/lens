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
