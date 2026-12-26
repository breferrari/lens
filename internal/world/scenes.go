package world

import (
	_ "embed" // for the captures
	"encoding/json"
	"fmt"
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
	then            string // what its conversation has after the last words
	status, waiting string
	ago             time.Duration
	record          rextest.Record
	keys            []string      // what answers it
	asks            []rextest.Ask // for a dialog that draws itself
	tokens          int           // in its context, or 0 for some
	runs            time.Duration // how long a command of it runs already
}

//go:embed testdata/claude-code-2.1.357/question.txt
var realQuestion string

//go:embed testdata/claude-code-2.1.357/message-box/rested.json
var realRest []byte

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
		record: rextest.Record{State: "blocked", Kind: "permission", Msg: "Bash: npm run migrate"}, tokens: 312_000,
		keys: []string{"1", "2", "3"},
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
	RealSeveral: {
		said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question"},
		asks: []rextest.Ask{
			{Title: "Pages", Text: "Which page should be ready first?", Rows: [][2]string{{"Search", "Build the product search page first."}, {"Cart", "Build the shopping cart page first."}, {"Checkout", "Build the checkout page first."}}},
			{Title: "Colour", Text: "Which colour?", Rows: [][2]string{{"Blue", "A cool, calm blue theme."}, {"Green", "A fresh, natural green theme."}}},
			{Title: "Name", Text: "What should the shop be called?", Rows: [][2]string{{"Garden", `Name the shop "Garden".`}, {"Little shop", `Name the shop "Little shop".`}}},
		},
	},
	RealTicks: {
		said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question"},
		asks: []rextest.Ask{
			{Title: "Pages", Text: "Which pages should be ready first?", Many: true, Rows: [][2]string{{"Search", "The product search page"}, {"Cart", "The shopping cart page"}, {"Checkout", "The checkout and payment page"}}},
			{Title: "Colour", Text: "Which colour?", Rows: [][2]string{{"Blue", "Blue colour scheme"}, {"Green", "Green colour scheme"}}},
		},
	},
	RealAlone: {
		said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question"},
		asks: []rextest.Ask{
			{Title: "Pages", Text: "Which pages should be ready first?", Many: true, Rows: [][2]string{{"Search", "The product search page"}, {"Cart", "The shopping cart page"}, {"Checkout", "The payment and order page"}}},
		},
	},
	RealReplaced: {
		said: "Working on it.", status: "waiting", waiting: "input needed", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "question"},
		asks: []rextest.Ask{
			{Title: "Weekend", Text: "Which day do you want the shop to be open on weekends?", Rows: [][2]string{{"Saturday", "Open Saturdays only"}, {"Sunday", "Open Sundays only"}, {"Both", "Open both weekend days"}}},
			{Title: "Signature", Text: "Which flower is the shop's signature bloom?", Rows: [][2]string{{"Peonies", "Lush, full blooms"}, {"Tulips", "Bright spring cups"}, {"Roses", "Classic red and pink"}}},
			{Title: "Delivery", Text: "How should the shop handle same-day delivery?", Rows: [][2]string{{"Free locally", "No charge within town"}, {"Flat fee", "Small fixed charge"}, {"Pickup only", "No delivery offered"}}},
		},
	},
	RealRest: {
		screen: restScreen(), said: "The cart page is done.\n\nShould I open a pull request?", status: "idle", ago: 6 * time.Minute,
		record: rextest.Record{State: "idle"},
	},
	RealPermission: {
		screen: realPermission, said: "Working on it.", status: "waiting", waiting: "permission prompt", ago: 2 * time.Minute,
		record: rextest.Record{State: "blocked", Kind: "permission", Msg: "approve shop - set_price (MCP)"},
		keys:   []string{"1", "2", "3"},
	},
	RealWork: {
		screen: restScreen(), said: "The cart page is next. I look at each size of it first.", then: pictures(), status: "busy", ago: 47 * time.Minute,
		record: rextest.Record{State: "working", Msg: "Bash"},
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
	JustDone: {
		screen: "The empty cart shows the last order.\n\n" + rule + "\n❯ \n" + rule,
		said:   "The empty cart shows the last order now, with one tap to buy it again.", status: "idle",
		record: rextest.Record{State: "idle"},
	},
	Busy: {
		screen: "Working on src/search.ts, see #42\n\n" + rule + "\n❯ \n" + rule,
		said:   "The search page now loads in half the time. Checking it on a slow connection next.",
		status: "busy", ago: 4 * time.Minute,
		record: rextest.Record{State: "working", Msg: "Checking the search page"}, tokens: 164_000,
	},
	Full: {
		screen: "Working on src/basket.ts\n\n" + rule + "\n❯ \n" + rule,
		said:   "Both baskets are read. Joining them next.",
		status: "busy", ago: 26 * time.Minute,
		record: rextest.Record{State: "working", Msg: "Joining the two baskets"}, tokens: 368_000,
	},
	Slow: {
		screen: "Running npm run e2e\n\n" + rule + "\n❯ \n" + rule,
		said:   "The help page is written. Trying all its links in a browser.",
		status: "busy", ago: 9 * time.Minute, runs: 4 * time.Minute,
		record: rextest.Record{State: "working", Msg: "Trying all links"}, tokens: 120_000,
	},
}

// doing is what a session is at while it works, where that is not what the scene says: two that work do not say the same.
var doing = map[string]struct{ now, said string }{
	"storefront": {"Building the empty cart", "The last order comes from the account. Now the button to buy it again."},
	"shop-api":   {"Setting the new prices", "The new prices are ready. Setting them one product at a time."},
}

// pictures is what a session writes that looks at pictures and says nothing: more than Lens reads at a time.
func pictures() string {
	one := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{}}]}}` + "\n" +
		`{"type":"user","message":{"content":[{"type":"tool_result","content":[{"type":"image","source":{"data":"` + strings.Repeat("A", 1<<19) + `"}}]}]}}` + "\n"
	return one + one
}

// restScreen is the capture of an empty message box, with the cursor where the real program puts it.
func restScreen() string {
	var seen struct{ Lines []struct{ Text, Raw string } }
	if err := json.Unmarshal(realRest, &seen); err != nil {
		panic(err) // the capture is part of this program
	}
	var b strings.Builder
	row := 0
	for i, l := range seen.Lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(l.Raw)
		if strings.TrimSpace(strings.ReplaceAll(l.Text, "\u00a0", " ")) == "❯" {
			row = i + 1
		}
	}
	return b.String() + fmt.Sprintf("\x1b[%d;3H", row)
}
