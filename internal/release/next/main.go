// Command next prints the version after the newest release tag of this repository: next patch, next minor or next major.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/breferrari/lens/internal/release"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "next:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("say one of patch, minor and major")
	}
	tags, err := exec.Command("git", "tag", "--list", "v*").Output()
	if err != nil {
		return fmt.Errorf("list the tags: %w", err)
	}
	version, err := release.Next(strings.Fields(string(tags)), args[0])
	if err != nil {
		return err
	}
	fmt.Println(version)
	return nil
}
