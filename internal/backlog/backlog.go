// Package backlog reads the folder in which Backlog.md keeps the tasks of a project. It only reads, and it needs no
// other program.
package backlog

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const limit = 2_000_000 // bytes of a file that is read, as for every text

// Config is what the settings of a project say about its tasks.
type Config struct {
	Name     string
	Named    bool     // the settings say where the folder is
	Folder   string   // where the tasks are, from the project
	Statuses []string // the columns, in their order
	Projects []string // the folders of other projects, if this one is a workspace; from here, as they were written
}

// taskFile is how Backlog.md names a file, so that a README beside the tasks is not taken for a broken one.
var taskFile = regexp.MustCompile(`(?i)^[a-z]+-\d.*\.md$`)

// places are those of the settings, in the order in which Backlog.md asks, and the folder that each stands for.
var places = []struct{ file, folder string }{{"backlog.config.yml", ""}, {"backlog/config.yml", "backlog"}, {".backlog/config.yml", ".backlog"}}

func (r *Reader) settings(dir string) (Config, error) {
	for _, at := range places {
		file := filepath.Join(dir, at.file)
		err := within(dir, file)
		var c Config
		if err == nil {
			c, err = once(r, dir, file, ParseConfig)
		}
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", at.file, err)
		}
		c.Named = at.folder == "" && c.Folder != ""
		c.Folder = cmp.Or(at.folder, c.Folder, "backlog")
		if !filepath.IsLocal(c.Folder) {
			return Config{}, fmt.Errorf("%s: its folder is outside the project", at.file)
		}
		return c, nil
	}
	return Config{}, fmt.Errorf("a project of Backlog.md: %w", fs.ErrNotExist)
}

// read gives a file, if it is one: a named pipe would never end.
func read(path string) (_ []byte, err error) {
	switch s, err := os.Stat(path); {
	case err != nil:
		return nil, err
	case !s.Mode().IsRegular():
		return nil, errors.New("it is no file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && len(b) > limit {
		return nil, errors.New("it is larger than 2 MB")
	}
	return b, err
}

// ParseConfig reads the settings. Without statuses it gives those that Backlog.md begins with.
func ParseConfig(text []byte) (Config, error) {
	h, err := fields(rows(text), 1)
	if err != nil {
		return Config{}, err
	}
	c := Config{Name: h.text("project_name"), Folder: h.raw("backlog_directory"), Statuses: h.list("statuses"), Projects: h.list("projects")}
	if len(c.Statuses) == 0 {
		c.Statuses = []string{"To Do", "In Progress", "Done"}
	}
	return c, h.failed
}

func rows(text []byte) []string {
	return strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(text), "\ufeff"), "\r", ""), "\n")
}
