package release

import (
	"strings"
	"testing"
)

func pair(t *testing.T, name string) (string, Key) {
	t.Helper()
	private, public, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return private, Key{name, public}
}

func TestOnlyWhatATrustedKeySignedIsReal(t *testing.T) {
	first, a := pair(t, "release")
	second, b := pair(t, "release-backup")
	stranger, _ := pair(t, "stranger")
	sums := []byte(Sum("lens-darwin-arm64", []byte("a build")))
	keys := []Key{a, b}
	signed := func(private, version string) []byte {
		s, err := Sign(private, version, sums)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for name, s := range map[string][]byte{"first": signed(first, "v1.2.3"), "backup": signed(second, "v1.2.3")} {
		if err := Verify(keys, "v1.2.3", sums, s); err != nil {
			t.Errorf("%s key: %v", name, err)
		}
	}
	good := signed(first, "v1.2.3")
	changed := []byte(strings.Replace(string(sums), "arm64", "arm65", 1))
	for name, err := range map[string]error{
		"another key":        Verify(keys, "v1.2.3", sums, signed(stranger, "v1.2.3")),
		"no keys":            Verify(nil, "v1.2.3", sums, good),
		"changed checksums":  Verify(keys, "v1.2.3", changed, good),
		"another version":    Verify(keys, "v1.2.4", sums, good),
		"no signature":       Verify(keys, "v1.2.3", sums, nil),
		"half a signature":   Verify(keys, "v1.2.3", sums, good[:40]),
		"not a version":      Verify(keys, "v1.2.3\n", sums, good),
		"a broken signature": Verify(keys, "v1.2.3", sums, append([]byte("AAAA"), good[4:]...)),
	} {
		if err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestVersions(t *testing.T) {
	for s, want := range map[string]bool{
		"v0.1.0": true, "v10.20.30": true,
		"0.1.0": false, "v1.2": false, "v01.2.3": false, "v1.2.3-rc1": false, "v1.2.3+dirty": false, "v1.2.3\n": false, "": false,
	} {
		if IsVersion(s) != want {
			t.Errorf("%q: want %v", s, want)
		}
	}
}

func TestTheNextVersion(t *testing.T) {
	for _, c := range []struct{ tags, bump, want string }{
		{"", "patch", "v0.1.0"},
		{"", "major", "v0.1.0"},
		{"v0.1.0", "patch", "v0.1.1"},
		{"v0.1.9", "patch", "v0.1.10"},
		{"v0.9.0 v0.10.3 v0.2.0", "patch", "v0.10.4"}, // by number, not by letter
		{"v0.10.3", "minor", "v0.11.0"},
		{"v0.10.3", "major", "v1.0.0"},
		{"v1.2.3 v2.0.0-rc1 vault notes", "patch", "v1.2.4"}, // other tags are no releases
	} {
		if got, err := Next(strings.Fields(c.tags), c.bump); err != nil || got != c.want {
			t.Errorf("%s after %q: got %s, %v, want %s", c.bump, c.tags, got, err, c.want)
		}
	}
	for _, bump := range []string{"", "Patch", "v1.2.3"} {
		if got, err := Next([]string{"v1.2.3"}, bump); err == nil {
			t.Errorf("%q was taken, and gave %s", bump, got)
		}
	}
}

func TestAnErrorDoesNotShowTheKey(t *testing.T) {
	private, _ := pair(t, "x")
	_, err := Sign(private[:30]+"!", "v1.2.3", nil)
	if err == nil || strings.Contains(err.Error(), private[:8]) {
		t.Errorf("got %v", err)
	}
}

func TestKeysAreReadAsWritten(t *testing.T) {
	_, a := pair(t, "release")
	_, b := pair(t, "release-backup")
	got, err := ReadKeys(WriteKeys([]Key{a, b}))
	if err != nil || len(got) != 2 || got[1].Name != "release-backup" || !got[0].Public.Equal(a.Public) || !got[1].Public.Equal(b.Public) {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := ReadKeys("release c2hvcnQ=\n"); err == nil {
		t.Error("a short key was accepted")
	}
	if _, err := Keys(); err != nil {
		t.Errorf("the keys that are built in: %v", err)
	}
}
