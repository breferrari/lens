// Command sign writes the checksums of the builds and the notes in a folder, and signs them. Only the release workflow
// runs it, with the private key in LENS_RELEASE_KEY.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/breferrari/lens/internal/release"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "sign VERSION FOLDER")
		os.Exit(2)
	}
	keys, err := release.Keys()
	if err == nil {
		err = sign(keys, os.Getenv("LENS_RELEASE_KEY"), os.Args[1], os.Args[2])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sign:", err)
		os.Exit(1)
	}
}

// sign also checks the signature with the keys that Lens trusts: a release that no Lens accepts must not go out.
func sign(keys []release.Key, private, version, dir string) error {
	builds, err := filepath.Glob(filepath.Join(dir, "lens-*"))
	if err != nil {
		return err
	}
	if len(builds) == 0 {
		return errors.New("there is no build in the folder")
	}
	var list strings.Builder
	for _, p := range append(builds, filepath.Join(dir, release.Notes)) {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		list.WriteString(release.Sum(filepath.Base(p), b))
	}
	sums := []byte(list.String())
	signature, err := release.Sign(private, version, sums)
	if err != nil {
		return err
	}
	if err := release.Verify(keys, version, sums, signature); err != nil {
		return fmt.Errorf("the private key does not belong to a public key in keys.txt: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, release.Sums), sums, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, release.Signature), signature, 0o644)
}
