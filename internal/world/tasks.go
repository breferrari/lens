package world

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Task is one of Backlog.md, as a file of it has it.
type Task struct {
	ID, Title, Status string
	Moved             time.Time // when its status changed last
	Needs, Priority   string
	Text              string // below the head of the file
}

// planned is the tasks of two projects. docs-site has none.
var planned = map[string][]Task{
	"shop-api": {
		{ID: "SHOP-3", Title: "Answer a search in less than a second", Status: "To Do"},
		{ID: "SHOP-4", Title: "Say why an order was refused", Status: "To Do"},
		{ID: "SHOP-7", Title: "Keep a cart for a month", Status: "In Progress", Text: about("People come back after a week and their cart is gone.") + criteria("x A cart is there after four weeks", "  One that is older goes by itself")},
		{ID: "SHOP-5", Title: "Count a search once", Status: "Done"},
	},
	"storefront": {
		{ID: "WEB-9", Title: "Print a receipt", Status: "To Do", Priority: "low"},
		{ID: "WEB-16", Title: "Tell people when a parcel is late", Status: "To Do"},
		{ID: "WEB-12", Title: "Keep the basket when somebody signs in on another device", Status: "In Progress", Priority: "high",
			Text: about("The basket is empty after signing in on a phone, and people think that their things are gone.") +
				criteria("x What was in both baskets is there after signing in", "x The same thing twice is counted once", "  Nothing is lost when the connection breaks") +
				"\n## Implementation Plan\n\n1. Read both baskets\n2. Join them in `src/search.ts`\n3. Save the result before the old one goes\n" +
				"\n## Implementation Notes\n\nThe phone sends its basket late, so the join waits for it. See #87.\n"},
		{ID: "WEB-15", Title: "Show the search page on a slow connection", Status: "In Progress", Needs: "WEB-12",
			Text: about("On a train the page stays white.") + criteria("  Words are there before pictures", "  It says that it still loads") + question("May the page leave out the pictures on a train?")},
		{ID: "WEB-4", Title: "Show delivery dates", Status: "Done"},
		{ID: "WEB-8", Title: "Say that a basket is empty", Status: "Done"},
	},
}

func about(text string) string { return "\n## Description\n\n" + text + "\n" }

// asked stands where a question says when it was asked. PutTask puts the time there, which is some minutes before the
// time of the world: the list of tasks is made before the command invent sets that.
const asked = "Asked a while ago"

// question is one that nobody answered yet, as Backlog.md writes it.
func question(text string) string {
	return "\n## Questions & answers\n\n<!-- SECTION:QUESTIONS:BEGIN -->\n### Q1\n\n" + asked + "\n\n> " + text + "\n<!-- SECTION:QUESTIONS:END -->\n"
}

// criteria makes a list with boxes. Each one begins with what is in its box.
func criteria(list ...string) string {
	var b strings.Builder
	b.WriteString("\n## Acceptance Criteria\n<!-- AC:BEGIN -->\n")
	for i, c := range list {
		fmt.Fprintf(&b, "- [%s] #%d %s\n", c[:1], i+1, c[2:])
	}
	b.WriteString("<!-- AC:END -->\n")
	return b.String()
}

// plan writes the tasks into every worktree of a project. In the others than the main one, WEB-12 and SHOP-7 have not
// begun, so these belong to the session in the main one, and WEB-15 to nobody. Git does not see the files, or every
// worktree would have changes and the first commit another name.
func (w *World) plan(p project) error {
	list := planned[p.name]
	if list == nil {
		return nil
	}
	dir := filepath.Join(w.Home, "dev", p.name)
	if err := put(filepath.Join(dir, ".git/info/exclude"), "/backlog/\n"); err != nil {
		return err
	}
	at := []string{dir}
	for branch := range p.trees {
		at = append(at, dir+"."+branch)
	}
	for i, d := range at {
		if err := put(filepath.Join(d, "backlog/config.yml"), "project_name: \""+p.name+"\"\nstatuses: [\"To Do\", \"In Progress\", \"Done\"]\n"); err != nil {
			return err
		}
		for n, t := range list {
			t.Moved = Now.Add(-48*time.Hour + time.Duration(n)*time.Minute)
			if begun := t.ID == "WEB-12" || t.ID == "SHOP-7"; begun && i > 0 {
				t.Status = "To Do"
			} else if begun || t.ID == "WEB-4" { // done today
				t.Moved = Now.Add(-time.Hour)
			}
			if err := PutTask(d, t); err != nil {
				return err
			}
		}
	}
	return nil
}

// PutTask writes the file of a task into a project, and gives it the time of the change, as if somebody just did it.
func PutTask(dir string, t Task) error {
	at := t.Moved.UTC().Format("2006-01-02T15:04:05Z")
	t.Text = strings.ReplaceAll(t.Text, asked, "Asked "+Now.Add(-6*time.Minute).UTC().Format(time.RFC3339))
	head := fmt.Sprintf("---\nid: %s\ntitle: %s\nstatus: %s\nassignee: []\ncreated_date: '%s'\nfield_updated_at:\n  status: '%s'\n  content: '%s'\nlabels: []\ndependencies: [%s]\n", t.ID, t.Title, t.Status, Now.Add(-72*time.Hour).UTC().Format("2006-01-02T15:04:05Z"), at, at, t.Needs)
	if t.Priority != "" {
		head += "priority: " + t.Priority + "\n"
	}
	return put(TaskFile(dir, t), head+"---\n"+t.Text)
}

// TaskFile is where a task is in a project.
func TaskFile(dir string, t Task) string {
	return filepath.Join(dir, "backlog/tasks", strings.ToLower(t.ID)+" - "+strings.ReplaceAll(t.Title, " ", "-")+".md")
}

// Planned is one of the tasks of the world, to write it again with a change.
func Planned(id string) Task {
	for _, list := range planned {
		for _, t := range list {
			if t.ID == id {
				return t
			}
		}
	}
	panic("no task " + id)
}
