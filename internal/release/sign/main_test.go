package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/release"
)

func TestTheChecksumsAreSigned(t *testing.T) {
	private, public, err := release.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	keys, dir := []release.Key{{Name: "release", Public: public}}, t.TempDir()
	if err := sign(keys, private, "v1.2.3", dir); err == nil {
		t.Error("an empty folder was signed")
	}
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(release.Notes)
	if err := sign(keys, private, "v1.2.3", dir); err == nil {
		t.Error("a folder without a build was signed")
	}
	write("lens-darwin-arm64")
	write("lens-darwin-x86_64")
	if err := sign(nil, private, "v1.2.3", dir); err == nil {
		t.Error("signed with a key that Lens does not trust")
	}
	if _, err := os.Stat(filepath.Join(dir, release.Signature)); err == nil {
		t.Error("a signature that Lens does not accept was left there")
	}
	if err := sign(keys, private, "v1.2.3", dir); err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join(dir, release.Sums))
	if err != nil {
		t.Fatal(err)
	}
	signature, err := os.ReadFile(filepath.Join(dir, release.Signature))
	if err != nil {
		t.Fatal(err)
	}
	if err := release.Verify(keys, "v1.2.3", sums, signature); err != nil {
		t.Error(err)
	}
	if !strings.Contains(string(sums), release.Sum(release.Notes, []byte(release.Notes))) {
		t.Errorf("the notes are not in the list:\n%s", sums)
	}
	c := exec.Command("shasum", "-a", "256", "-c", release.Sums) // what the README tells a person to run
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, out)
	}
	if err := os.Remove(filepath.Join(dir, release.Notes)); err != nil {
		t.Fatal(err)
	}
	if err := sign(keys, private, "v1.2.3", dir); err == nil {
		t.Error("signed without the notes")
	}
}
