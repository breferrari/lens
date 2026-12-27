package backlog

import (
	"cmp"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/whole"
)

// Command is an installed Backlog.md. It makes the changes, so that the files stay as it wants them: Lens writes none.
type Command struct {
	Name string   // "" means backlog, wherever the PATH has it
	Env  []string // nil means the environment of Lens
}

// There says whether it is installed.
func (c Command) There() bool {
	_, err := c.find()
	return err == nil
}

func (c Command) find() (string, error) { return exec.LookPath(cmp.Or(c.Name, "backlog")) }

const changed = "this task changed, look again"

// Edit makes a change in the folder that has the text which the user read. It reads the file again just before, and runs
// nothing if other words stand there, because Backlog.md is told only a place in a list. It reads it once more after
// that: only what is in the file is done. The error is a core.Unmade.
func (c Command) Edit(ctx context.Context, e core.Edit) error {
	now := func(ctx context.Context) (there, made, known bool) {
		t, err := core.Within(ctx, func() (core.Task, error) {
			text, err := read(e.Path)
			if err != nil {
				return core.Task{}, err
			}
			return ParseTask(text)
		})
		if err != nil || t.ID != e.Task {
			return false, false, false
		}
		there, made = e.Of(t)
		return there, made, true
	}
	list := args(e)
	switch there, made, _ := now(ctx); {
	case !there || list == nil:
		return core.Unmade{How: core.NotTried, Why: changed}
	case made:
		return nil
	}
	name, err := c.find()
	if err != nil {
		return core.Unmade{How: core.NotTried, Why: "Backlog.md is not installed"}
	}
	said, err := c.run(ctx, name, above(filepath.Dir(e.Path)), list)
	if err != nil && ctx.Err() == nil {
		return core.Unmade{How: core.Refused, Why: "Backlog.md refused: " + cmp.Or(said, line(err.Error()))}
	}
	last, end := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer end()
	there, made, known := now(last)
	if e.Kind == core.AnswerQuestion {
		made = known && !there // one with an answer is not open any more
	}
	switch {
	case made:
		return nil
	case err != nil:
		return core.Unmade{How: core.Uncertain, Why: "Backlog.md took too long, and the file does not have it yet"}
	}
	return core.Unmade{How: core.Uncertain, Why: "Backlog.md says that it is done, but the file does not have it"}
}

// args are all that Lens ever asks Backlog.md for. Nothing of what the user wrote, and no name of a status, can be taken
// for an option.
func args(e core.Edit) []string {
	box := "--check-"
	if e.Clear {
		box = "--uncheck-"
	}
	at, edit, status := strconv.Itoa(e.At), []string{"task", "edit", e.Task}, "--status="+e.To
	switch {
	case e.Kind == core.TickCriterion && e.To != "":
		return append(edit, box+"ac", at, status)
	case e.Kind == core.TickCriterion:
		return append(edit, box+"ac", at)
	case e.Kind == core.TickFinishing:
		return append(edit, box+"dod", at)
	case e.Kind == core.AnswerQuestion && e.Words != "":
		return []string{"task", "answer", "--", e.Task, at, e.Words}
	case e.Kind == core.FinishTask && e.To != "":
		return append(edit, status)
	case e.Kind == core.FailedTry && e.Words != "" && e.To != "":
		return append(edit, "--append-notes="+e.Words, status)
	}
	return nil
}

// run gives the first words that it says, on one line.
func (c Command) run(ctx context.Context, name, dir string, args []string) (string, error) {
	x := exec.CommandContext(ctx, name, args...)
	x.Dir = dir
	env := c.Env
	if env == nil {
		env = os.Environ()
	}
	// The folder decides which project is meant, not a setting.
	env = slices.DeleteFunc(slices.Clone(env), func(s string) bool { return strings.HasPrefix(s, "BACKLOG_CWD=") })
	x.Env = append(env, "NO_COLOR=1")
	x.Cancel = func() error { return x.Process.Signal(syscall.SIGTERM) } // it may be writing
	x.WaitDelay = time.Second                                            // after that it is killed
	out, errs, err := whole.Output(x, 0, 0)
	text, _, _ := strings.Cut(strings.TrimSpace(cmp.Or(strings.TrimSpace(string(errs)), string(out))), "\n\n")
	return line(text), err
}
