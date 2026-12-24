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
	"slices"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

const limit = 2_000_000 // bytes of a file that is read, as for every text

// Config is what the settings of a project say about its tasks.
type Config struct {
	Name     string
	Folder   string   // where the tasks are, from the project
	Statuses []string // the columns, in their order
	Projects []string // the folders of other projects, if this one is a workspace; from here, as they were written
}

// Stage is what a status means, whatever its name is.
type Stage string

const (
	NoStage Stage = "" // the settings do not name this status
	ToDo    Stage = "to do"
	Active  Stage = "active"
	Done    Stage = "done"
)

// Column is the number of a status in Statuses, or -1. Backlog.md does not care about its capitals either.
func (c Config) Column(status string) int {
	return slices.IndexFunc(c.Statuses, func(s string) bool { return strings.EqualFold(s, strings.TrimSpace(status)) })
}

// Stage follows the rule of Backlog.md: work begins after the first status and ends with the last one.
func (c Config) Stage(status string) Stage {
	switch c.Column(status) {
	case -1:
		return NoStage
	case 0:
		return ToDo
	case len(c.Statuses) - 1:
		return Done
	}
	return Active
}

// Project is what the folder holds.
type Project struct {
	Config Config
	Tasks  []Task   // on the board, in its order
	Unread []Unread // files that should be tasks
}

// Unread is a file that is not shown, and why.
type Unread struct {
	File string // its name, safe to show
	Err  error
}

// taskFile is how Backlog.md names a file, so that a README beside the tasks is not taken for a broken one.
var taskFile = regexp.MustCompile(`(?i)^[a-z]+-\d.*\.md$`)

// Load reads the project in a folder. Without settings of Backlog.md there the error is fs.ErrNotExist: a folder that
// is only called backlog may be anything.
func Load(dir string) (Project, error) {
	c, err := settings(dir)
	if err != nil {
		return Project{}, err
	}
	p := Project{Config: c}
	tasks := filepath.Join(dir, c.Folder, "tasks")
	files, err := os.ReadDir(tasks)
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return Project{}, fmt.Errorf("read the tasks: %w", err)
	}
	for _, f := range files {
		if !taskFile.MatchString(f.Name()) {
			continue
		}
		text, err := read(filepath.Join(tasks, f.Name()))
		if errors.Is(err, fs.ErrNotExist) { // it moved just now
			continue
		}
		var t Task
		if err == nil {
			t, err = ParseTask(text)
		}
		if err != nil {
			p.Unread = append(p.Unread, Unread{core.Readable(f.Name()), err})
			continue
		}
		p.Tasks = append(p.Tasks, t)
	}
	slices.SortStableFunc(p.Tasks, before)
	return p, nil
}

// settings are in one of three places. They are asked in the order in which Backlog.md asks.
func settings(dir string) (Config, error) {
	for _, at := range []struct{ file, folder string }{{"backlog.config.yml", ""}, {"backlog/config.yml", "backlog"}, {".backlog/config.yml", ".backlog"}} {
		text, err := read(filepath.Join(dir, at.file))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var c Config
		if err == nil {
			c, err = ParseConfig(text)
		}
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", at.file, err)
		}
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
