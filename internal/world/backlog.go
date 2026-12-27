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

// backlog does "task edit ID" with --check-ac N and its three sisters, --append-notes=TEXT and --status=NAME, and "task
// answer -- ID N TEXT" for the project in its folder, as version 2.0.6 does, and refuses the rest. It writes down what it was asked for.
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
	case len(args) > 3 && args[0] == "task" && args[1] == "edit":
		name, rows, err := file(args[2])
		if err != nil {
			return fail(err.Error())
		}
		if rows, err = edited(rows, args[3:]); err != nil {
			return fail(err.Error())
		}
		fmt.Println("Updated task " + args[2])
		return write(name, rows)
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

// edited does what the options of "task edit" say, all of it or nothing: a mark in a list, a note, and then a status.
func edited(rows, options []string) ([]string, error) {
	for len(options) > 0 {
		name, value, joined := strings.Cut(options[0], "=")
		if options = options[1:]; !joined && len(options) > 0 {
			value, options = options[0], options[1:]
		}
		what, box := strings.CutPrefix(name, "--check-")
		if !box {
			what = strings.TrimPrefix(name, "--uncheck-")
		}
		list, known := marks[what]
		var err error
		switch {
		case known:
			err = tick(rows, list.begin, list.end, list.name, value, box)
		case name == "--append-notes":
			const begin, end = "<!-- SECTION:NOTES:BEGIN -->", "<!-- SECTION:NOTES:END -->"
			if at := slices.Index(rows, end); at >= 0 {
				rows = slices.Insert(rows, at, "", value)
				break
			}
			if slices.Contains(rows, "## Implementation Notes") { // without its marks, the words go to the end of the file
				rows = append(rows, value, "")
				break
			}
			rows = append(rows, "## Implementation Notes", "", begin, value, end, "")
		case name == "--status":
			rows, err = moved(rows, value)
		default:
			err = errors.New("error: unknown option '" + name + "'")
		}
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func tick(rows []string, begin, end, name, number string, box bool) error {
	n, err := strconv.Atoi(number)
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}
	for i := slices.Index(rows, begin) + 1; i < slices.Index(rows, end); i++ {
		if !line.MatchString(rows[i]) {
			continue
		}
		if n--; n == 0 {
			if rows[i] = "- [ ]" + rows[i][5:]; box {
				rows[i] = "- [x]" + rows[i][5:]
			}
			return nil
		}
	}
	return errors.New(name + " #" + number + " not found.\nNo changes were applied.")
}

// moved gives a task another status of the project. The last one needs all criteria.
func moved(rows []string, status string) ([]string, error) {
	text, err := os.ReadFile("backlog/config.yml")
	if err != nil {
		return nil, err
	}
	_, names, _ := strings.Cut(string(text), "statuses: [")
	names, _, _ = strings.Cut(names, "]")
	all := strings.Split(names, ", ")
	at := slices.IndexFunc(all, func(s string) bool { return strings.EqualFold(strings.Trim(s, `"`), status) })
	if at < 0 {
		return nil, errors.New("Invalid status: " + status)
	}
	if at == len(all)-1 {
		for i := slices.Index(rows, marks["ac"].begin) + 1; i < slices.Index(rows, marks["ac"].end); i++ {
			if strings.HasPrefix(rows[i], "- [ ] ") {
				return nil, errors.New("not all acceptance criteria are checked")
			}
		}
	}
	for i, r := range rows {
		switch {
		case strings.HasPrefix(r, "status: "):
			rows[i] = "status: " + strings.Trim(all[at], `"`)
		case strings.HasPrefix(r, "  status: "): // since when it has that
			rows[i] = "  status: '" + Now.UTC().Format(time.RFC3339) + "'"
			return rows, nil
		}
	}
	return rows, nil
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
