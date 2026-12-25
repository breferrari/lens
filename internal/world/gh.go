package world

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type check struct {
	Name         string `json:"name"`
	WorkflowName string `json:"workflowName"`
	Conclusion   string `json:"conclusion"`
	StartedAt    string `json:"startedAt"`
	CompletedAt  string `json:"completedAt"`
}
type login struct {
	Login string `json:"login"`
}
type pull struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Merge     string    `json:"mergeStateStatus"`
	Head      string    `json:"headRefName"`
	Checks    []check   `json:"statusCheckRollup"`
	Additions int       `json:"additions"`
	Deletions int       `json:"deletions"`
	Body      string    `json:"body"`
	Draft     bool      `json:"isDraft"`
	State     string    `json:"state"`
	URL       string    `json:"url"`
	Labels    []label   `json:"labels"`
	Comments  []comment `json:"comments"`
	Author    login     `json:"author"`
	Base      string    `json:"baseRefName"`
	CreatedAt string    `json:"createdAt"`
	Files     []file    `json:"files"`
	Changed   int       `json:"changedFiles"`
}
type file struct {
	Path      string `json:"path"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}
type label struct {
	Name string `json:"name"`
}
type comment struct {
	Author login  `json:"author"`
	At     string `json:"createdAt"`
	Body   string `json:"body"`
}
type issue struct {
	Number   int       `json:"number"`
	Title    string    `json:"title"`
	State    string    `json:"state"`
	Body     string    `json:"body"`
	URL      string    `json:"url"`
	Labels   []label   `json:"labels"`
	Comments []comment `json:"comments"`
	Author   login     `json:"author"`
}

func ck(name, conclusion string) check {
	ago := time.Hour
	if conclusion == "" {
		ago = 4 * time.Minute
	}
	c := check{Name: name, WorkflowName: "ci", Conclusion: conclusion, StartedAt: Now.Add(-ago).UTC().Format(time.RFC3339)}
	if conclusion != "" { // each takes another time, by its name
		c.CompletedAt = Now.Add(-ago + time.Duration(len(name))*30*time.Second).UTC().Format(time.RFC3339)
	}
	return c
}

var pulls = map[string][]pull{
	"shop-api": {
		{Number: 42, Title: "fix: keep the cart after signing in", Merge: "CLEAN", Head: "keep-cart", Checks: []check{ck("test", "SUCCESS"), ck("lint", "SUCCESS")}, Additions: 128, Deletions: 31,
			Body: "## Summary\n\nSigning in used to empty the cart. The guest cart is now merged into the account's cart, and the newer quantity wins.\n\nCloses #39\n\n## Checked\n\n- Guest cart with three items, then sign in: all three are there\n- The same item in both carts: counted once\n- Sign out and back in: nothing is doubled"},
	},
	"storefront": {
		{Number: 87, Title: "feat: show delivery dates at checkout", Merge: "BLOCKED", Head: "delivery-dates", Checks: []check{ck("test", ""), ck("e2e", ""), ck("lint", "SUCCESS")}, Additions: 210, Deletions: 12},
		{Number: 81, Title: "chore: update the icon set", Merge: "BLOCKED", Head: "icons", Checks: []check{ck("test", "FAILURE"), ck("lint", "SUCCESS")}, Additions: 9, Deletions: 9},
	},
}

// changed is the files of each pull request. Their lines add up to what it says itself.
var changed = map[int][]file{
	42: {{"src/cart.ts", 84, 27}, {"src/cart_test.ts", 44, 4}},
	87: {{"checkout/dates.ts", 96, 4}, {"checkout/dates_test.ts", 71, 0}, {"carrier/client.ts", 22, 6}, {"checkout/page.ts", 14, 2}, {"docs/checkout.md", 7, 0}},
	81: {{"icons/set.svg", 9, 9}},
}

// theIssue is in every project, so that a number can be in several.
var theIssue = issue{
	Number: 39, Title: "The cart is empty after signing in", State: "OPEN",
	Body:   "I put three things in the cart. Then I signed in, and the cart was empty.\n\n1. Add something\n2. Sign in\n3. Look at the cart",
	Labels: []label{{"bug"}, {"cart"}}, Author: login{"grace"},
	Comments: []comment{{login{"ada"}, "2025-12-30T09:00:00Z", "I can see it too. It happens only with a guest cart."}},
}

// gh answers "pr list", "pr view NUMBER", "pr diff NUMBER" and "issue view NUMBER" for the project it runs in or that --repo names, and
// refuses the rest. It fails with the words of the real one.
func gh(args []string) int {
	fail := func(text string) int { fmt.Fprintln(os.Stderr, text); return 1 }
	say := func(v any) int {
		if err := json.NewEncoder(os.Stdout).Encode(v); err != nil {
			return fail("write the answer: " + err.Error())
		}
		return 0
	}
	repo := ""
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--repo="); ok {
			repo = v
		} else if a == "-R" && i+1 < len(args) {
			repo = args[i+1]
		}
	}
	if repo == "" {
		o, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
		if err != nil {
			return fail("failed to run git: fatal: not a git repository (or any of the parent directories): .git")
		}
		repo = "acme/" + filepath.Base(filepath.Dir(strings.TrimSpace(string(o))))
	}
	owner, name, _ := strings.Cut(repo, "/")
	if owner != "acme" || !slices.Contains(names, name) {
		return fail("GraphQL: Could not resolve to a Repository with the name '" + repo + "'. (repository)")
	}
	list := []pull{}
	for _, q := range pulls[name] {
		q.State, q.URL, q.Author = "OPEN", fmt.Sprintf("https://github.com/%s/pull/%d", repo, q.Number), login{"ada"}
		q.Labels, q.Comments = []label{}, []comment{}
		q.Base, q.CreatedAt = "main", Now.Add(-2*time.Hour).UTC().Format(time.RFC3339)
		q.Files, q.Changed = changed[q.Number], len(changed[q.Number])
		list = append(list, q)
	}
	if len(args) >= 2 && args[0] == "pr" && args[1] == "list" {
		return say(list)
	}
	if len(args) >= 3 && args[0] == "pr" && args[1] == "diff" {
		n, err := strconv.Atoi(args[2])
		if err != nil {
			return fail("invalid argument: " + args[2])
		}
		for _, f := range changed[n] {
			fmt.Printf("diff --git a/%[1]s b/%[1]s\n--- a/%[1]s\n+++ b/%[1]s\n@@ -1,2 +1,2 @@\n // %[1]s\n-// before\n+// after\n", f.Path)
		}
		return 0
	}
	if len(args) < 3 || args[0] != "pr" && args[0] != "issue" || args[1] != "view" {
		return fail("the stand-in does not know: gh " + strings.Join(args, " "))
	}
	for _, q := range list {
		if strconv.Itoa(q.Number) == args[2] {
			return say(q)
		}
	}
	if args[0] == "pr" {
		return fail("GraphQL: Could not resolve to a PullRequest with the number of " + args[2] + ". (repository.pullRequest)")
	}
	if args[2] == strconv.Itoa(theIssue.Number) {
		i := theIssue
		i.URL = fmt.Sprintf("https://github.com/%s/issues/%d", repo, i.Number)
		return say(i)
	}
	return fail("GraphQL: Could not resolve to an issue or pull request with the number of " + args[2] + ". (repository.issue)")
}
