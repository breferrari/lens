package world

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	line  = regexp.MustCompile(`^- \[([ x])\] `)
	marks = map[string]struct{ begin, end, name string }{
		"ac": {"<!-- AC:BEGIN -->", "<!-- AC:END -->", "Acceptance criterion"}, "dod": {"<!-- DOD:BEGIN -->", "<!-- DOD:END -->", "Definition of Done item"},
	}
)

// backlog does "task edit ID --check-ac N", its three sisters, and "task answer -- ID N TEXT" for the project in its folder,
// as version 2.0.6 does, and refuses the rest. It writes down what it was asked for.
func backlog(dir string, args []string) int {
	fail := func(text string) int { fmt.Fprintln(os.Stderr, text); return 1 }
	at, err := os.Getwd()
	if err != nil {
		return fail(err.Error())
	}
	log, err := os.OpenFile(filepath.Join(dir, "backlog-ran"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fail(err.Error())
	}
	_, err = fmt.Fprintf(log, "%s %q\n", filepath.Base(at), args)
	if err = errors.Join(err, log.Close()); err != nil {
		return fail(err.Error())
	}
	if says, err := os.ReadFile(filepath.Join(dir, "backlog-says")); err == nil {
		return fail(string(says))
	}
	if _, err := os.Stat("backlog/config.yml"); err != nil {
		return fail("No Backlog.md project found. Run `backlog init` to initialize.")
	}
	file := func(id string) (string, []string, error) {
		all, err := filepath.Glob("backlog/tasks/" + strings.ToLower(id) + " - *.md")
		if err != nil || len(all) != 1 {
			return "", nil, errors.New("Task not found: " + id)
		}
		text, err := os.ReadFile(all[0])
		return all[0], strings.Split(string(text), "\n"), err
	}
	write := func(name string, rows []string) int {
		if err := os.WriteFile(name, []byte(strings.Join(rows, "\n")), 0o600); err != nil {
			return fail(err.Error())
		}
		return 0
	}
	switch {
	case len(args) == 5 && args[0] == "task" && args[1] == "edit":
		what, box := strings.CutPrefix(args[3], "--check-")
		if !box {
			what = strings.TrimPrefix(args[3], "--uncheck-")
		}
		list, known := marks[what]
		if !known {
			break
		}
		name, rows, err := file(args[2])
		if err != nil {
			return fail(err.Error())
		}
		n, err := strconv.Atoi(args[4])
		if err != nil {
			return fail("error: " + err.Error())
		}
		from, to := slices.Index(rows, list.begin), slices.Index(rows, list.end)
		for i := from + 1; i < to; i++ {
			if !line.MatchString(rows[i]) {
				continue
			}
			if n--; n == 0 {
				if rows[i] = "- [ ]" + rows[i][5:]; box {
					rows[i] = "- [x]" + rows[i][5:]
				}
				fmt.Println("Updated task " + args[2])
				return write(name, rows)
			}
		}
		return fail(list.name + " #" + args[4] + " not found.\nNo changes were applied.")
	case len(args) == 6 && args[0] == "task" && args[1] == "answer" && args[2] == "--":
		name, rows, err := file(args[3])
		if err != nil {
			return fail(err.Error())
		}
		from := slices.Index(rows, "### Q"+args[4])
		if from < 0 {
			return fail("Question Q" + args[4] + " not found on " + args[3] + ".")
		}
		to := from + 1
		for to < len(rows) && !strings.HasPrefix(rows[to], "### Q") && !strings.HasPrefix(rows[to], "<!-- ") {
			if strings.HasPrefix(rows[to], "Answered ") {
				return fail("Question Q" + args[4] + " already has an answer.")
			}
			to++
		}
		fmt.Printf("Answered Q%s on %s.\n", args[4], args[3])
		return write(name, slices.Insert(rows, to, "", "Answered "+Now.UTC().Format(time.RFC3339), "", "> "+args[5]))
	case len(args) > 2 && strings.HasPrefix(args[2], "-"):
		return fail("error: unknown option '" + args[2] + "'")
	}
	return fail("this is not the real backlog: it does not know " + strings.Join(args, " "))
}

// Refuses makes Backlog.md refuse everything with these words, or do its work again without any.
func (w *World) Refuses(why string) error {
	at := filepath.Join(filepath.Dir(w.Bin), "backlog-says")
	if why == "" {
		if err := os.Remove(at); !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return put(at, why)
}

// Changed is what Backlog.md was asked for, one line for each time: the folder it ran in, and its arguments.
func (w *World) Changed() []string {
	text, err := os.ReadFile(filepath.Join(filepath.Dir(w.Bin), "backlog-ran"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(err) // or it would look like "nothing was asked"
	}
	return strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")[:strings.Count(string(text), "\n")]
}
