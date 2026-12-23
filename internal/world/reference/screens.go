package reference

// Listed is one screen of the prototype: its name, what it shows, and how many rows it has at 50 and at 104
// columns.
type Listed struct {
	Name, Shows  string
	Narrow, Wide int
}

// The heights. The prototype changes its layout below 40, 36 and 18 rows, so some screens are saved low or short.
const (
	narrowRows = 40
	wideRows   = 44
	lowRows    = 30 // no large logo, one row of mentions
	shortRows  = 16 // a bar of one row, and answers side by side
)

// Widths are the widths every screen is saved at.
var Widths = []int{50, 104}

// Rows is the height at one of the Widths.
func (l Listed) Rows(cols int) int {
	if cols == Widths[0] {
		return l.Narrow
	}
	return l.Wide
}

func usual(name, shows string) Listed { return Listed{name, shows, narrowRows, wideRows} }

// Screens are all the screens that were saved.
var Screens = []Listed{
	usual("home", "Home as it opens: one question, one permission prompt, one session at work"),
	usual("home-scrolled", "Home, one page down"),
	usual("home-end", "the end of Home, with a gallery and things opened earlier"),
	{"home-low", "Home in a low pane", lowRows, lowRows},
	{"home-short", "Home in a short pane", shortRows, shortRows},
	usual("home-nobody", "Home with nobody waiting"),
	usual("home-github-failed", "Home when gh does not answer for one of the projects"),
	usual("home-follow-off", "Home after a tap on Follow"),
	usual("home-not-found", "Home after a copy elsewhere that means nothing to Lens"),
	usual("home-heard", "Home later, with the last copy named in the line above the bar"),
	usual("home-answered", "Home after an answer was sent"),

	usual("session-question", "world.Question"),
	usual("session-permission", "world.Permission"),
	usual("session-multi-select", "world.MultiSelect"),
	usual("session-free-text", "world.FreeText"),
	usual("session-draft", "world.Draft"),
	usual("session-finished", "world.Finished"),
	usual("session-busy", "world.Busy"),
	usual("session-asked", "a session at rest whose long last message ends with a question"),
	usual("session-unreadable", "a session that waits, with no question on its screen"),
	usual("session-no-pane", "a session that runs outside Rex"),
	{"session-short", "a question in a short pane", shortRows, shortRows},
	usual("question-chosen", "a question with its second answer chosen"),
	usual("question-changed", "another question took its place before the answer was sent"),

	usual("pull-request", "a pull request that can be merged"),
	usual("pull-request-chosen", "the same, with Merge it chosen"),
	usual("pull-request-blocked", "a pull request that cannot be merged yet"),
	usual("pull-request-no-session", "a pull request of a project without a session"),
	usual("issue", "an issue with labels and comments"),
	usual("several-repositories", "a number that exists in several repositories"),
	usual("worktrees", "the worktrees of a project"),
	usual("changes", "a worktree with a changed file and new files"),
	usual("changes-untracked", "a worktree with only a new file"),
	usual("changes-none", "a worktree without changes"),
	usual("commit", "a commit named in another pane"),

	usual("folder", "a folder"),
	usual("markdown", "a markdown file"),
	usual("markdown-scrolled", "the same, one page down"),
	usual("code", "a code file, coloured by bat"),
	usual("code-line", "the same, opened at a line"),
	usual("code-plain", "the same on a machine without bat"),
	usual("too-big", "a file too big to draw"),
	usual("binary", "a file that is not text"),
	usual("picture", "a picture"),
	usual("gallery", "a folder of pictures"),
	usual("notes-found", "notes that match a name no note has"),

	usual("show-titled", "lens show with a title of its own"),
	usual("ask-text", "lens ask with text"),
	usual("ask-text-chosen", "the same, with an answer chosen"),
	usual("ask-text-sent", "the same, after Send it"),
	usual("ask-pictures", "lens ask with pictures"),
	usual("ask-pictures-chosen", "the same, with an answer chosen"),
}
