package world

import (
	_ "embed" // for the captures
	"strings"
	"time"

	"github.com/breferrari/lens/internal/rex/rextest"
)

// scene is one state of a Claude Code session: its screen, its session file and its status record.
//
// The screens are placeholders, written by hand. They show Lens something to draw, except in the two real ones. They say nothing about how
// the real program draws a question, so no test of reading a question may rest on them (LENS-4 captures real ones).
type scene struct {
	screen, said    string
	status, waiting string
	ago             time.Duration
	record          rextest.Record
	keys            []string // what answers it
}

//go:embed testdata/claude-code-2.1.357/question.txt
var realQuestion string

//go:embed testdata/claude-code-2.1.357/mcp-50.txt
var realPermission string

var rule = strings.Repeat("─", 78)

const (
	thin  = "╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌"
	faint = "\x1b[2m"
	plain = "\x1b[0m"
	help  = "\n  ↑/↓ to navigate · enter to select · esc to cancel"
)

var scenes = map[Kind]scene{
	Question: {
		screen: rule + "\n  Ask · Empty cart\n  What should the empty cart show?\n" +
			"  ❯ 1. Products they might like\n       Based on what they looked at last.\n" +
			"    2. Their last order\n       One tap to buy it again.\n" +
			"    3. Just a friendly message\n       Quickest to build.\n    4. Type something\n" + help,
		said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question", Msg: "What should the empty cart show?"},
		keys:   []string{"1", "2", "3"},
	},
	Permission: {
		screen: rule + "\n Bash command\n Apply the new orders table\n" + thin + "\n npm run migrate\n" + thin +
			"\n Do you want to proceed?\n ❯ 1. Yes\n   2. Yes, and don't ask again for npm run\n   3. No\n\n esc to cancel",
		said: "Working on it.", status: "waiting", waiting: "permission prompt", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "permission", Msg: "Bash: npm run migrate"},
		keys:   []string{"1", "2", "3"},
	},
	MultiSelect: {
		screen: rule + "\n  Ask · First pages\n  Which pages should be ready first?\n" +
			"  ❯ 1. [ ] Search\n    2. [ ] Cart\n    3. [ ] Checkout\n    4. [ ] Type something\n" + help,
		said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question", Msg: "Which pages should be ready first?"},
	},
	FreeText: {
		screen: rule + "\n  Ask · Shop name\n  What should the sign say?\n    1. Open\n    2. Welcome\n  ❯ 3. Type something\n" + help,
		said:   "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question", Msg: "What should the sign say?"},
		keys:   []string{"1", "2"},
	},
	RealQuestion: {
		screen: realQuestion, said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question", Msg: "answer: What should the empty cart show? (Products they might like · Their last order · A friendly message)"},
		keys:   []string{"1", "2", "3"},
	},
	RealPermission: {
		screen: realPermission, said: "Working on it.", status: "waiting", waiting: "permission prompt", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "permission", Msg: "approve shop - set_price (MCP)"},
		keys:   []string{"1", "2", "3"},
	},
	Draft: {
		screen: "The cart page is done.\n\n" + rule + "\n❯ also check the empty\n" + rule,
		said:   "The cart page is done.", status: "idle", ago: 6 * time.Minute,
		record: rextest.Record{State: "idle"},
	},
	Finished: {
		screen: "The cart page is done.\n\n" + rule + "\n❯ " + faint + "Try \"add a test for the cart\"" + plain + "\n" + rule,
		said:   "The cart page is done.", status: "idle", ago: 6 * time.Minute,
		record: rextest.Record{State: "idle"},
	},
	Busy: {
		screen: "Working on src/search.ts, see #42\n\n" + rule + "\n❯ \n" + rule,
		said:   "The search page now loads in half the time. Checking it on a slow connection next.",
		status: "busy", ago: 4 * time.Minute,
		record: rextest.Record{State: "working", Msg: "Checking the search page"},
	},
}
