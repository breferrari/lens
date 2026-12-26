package world

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const bars = "bars" // a file that tells the stand-in for gh that the checks go on. It is as old as they are

// Bars changes the world so that Home has every bar that moves. From now on some checks end in each minute, because Home
// asks once in a minute: those of one pull request until all have passed, in another one fails, a third has more checks
// than there are columns, and a fourth has nothing to count. When all have ended they begin again.
func (w *World) Bars() error { return put(filepath.Join(filepath.Dir(w.Bin), bars), "") }

const slow = "slow" // the same for a stand-in that takes long

// Slow lets GitHub take three seconds for each answer, so that Lens can be seen while it waits.
func (w *World) Slow() error { return put(filepath.Join(filepath.Dir(w.Bin), slow), "") }

// Tick writes a task of the world with so many of its criteria met.
func (w *World) Tick(met int) error {
	k := Planned("WEB-12")
	k.Moved, k.Text = Now, strings.ReplaceAll(k.Text, "- [x]", "- [ ]")
	k.Text = strings.Replace(k.Text, "- [ ]", "- [x]", met)
	return PutTask(filepath.Join(w.Home, "dev", names[1]), k)
}

// minute is how long the checks go on already, if they do.
func minute() (int, bool) {
	f, err := os.Stat(filepath.Join(os.Getenv(stateVar), bars))
	if err != nil {
		return 0, false
	}
	return int(time.Since(f.ModTime()) / time.Minute), true
}

// going is the pull requests of a project after so many minutes of Bars.
func going(name string, list []pull, minute int) []pull {
	list = slices.Clone(list)
	for i, q := range list {
		switch q.Number {
		case 87:
			list[i].Checks = some(minute%5, 4, 2, "lint", "types", "unit", "docs", "build", "e2e", "size", "visual", "deploy")
			list[i].Checks[3] = done(ck("docs", "SKIPPED"))
		case 81:
			list[i].Checks = some(minute%5, 2, 1, "lint", "test", "icons", "e2e", "size")
			if c := &list[i].Checks[2]; c.Conclusion != "" {
				c.Conclusion = "FAILURE"
			}
		case 42:
			many := make([]string, 70)
			for n := range many {
				many[n] = fmt.Sprintf("test %d of 70", n+1)
			}
			list[i].Checks = some(minute%5, 20, 13, many...)
			if minute%5 < 4 { // GitHub lets nobody merge it before they have passed
				list[i].Merge = "BLOCKED"
			}
		}
	}
	if name == names[2] {
		list = append(list, pull{Number: 12, Title: "docs: say how a parcel is weighed", Merge: "UNKNOWN", Head: "weigh", Checks: []check{}, Additions: 14, Deletions: 2})
	}
	return list
}

// some is checks of which so many have passed at first, and more after each minute. The next three run, the others wait.
func some(minute, first, more int, names ...string) (out []check) {
	for i, name := range names {
		switch passed := first + more*minute; {
		case i < passed:
			out = append(out, done(ck(name, "SUCCESS")))
		case i < passed+3:
			c := ck(name, "")
			c.Status = "IN_PROGRESS"
			out = append(out, c)
		default:
			out = append(out, check{Name: name, WorkflowName: "ci", Status: "QUEUED"})
		}
	}
	return out
}

func done(c check) check { c.Status = "COMPLETED"; return c }
