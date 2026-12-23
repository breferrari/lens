package world

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type check struct {
	Name         string `json:"name"`
	WorkflowName string `json:"workflowName"`
	Conclusion   string `json:"conclusion"`
	StartedAt    string `json:"startedAt"`
}
type login struct {
	Login string `json:"login"`
}
type pull struct {
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	Merge     string   `json:"mergeStateStatus"`
	Head      string   `json:"headRefName"`
	Checks    []check  `json:"statusCheckRollup"`
	Additions int      `json:"additions"`
	Deletions int      `json:"deletions"`
	Body      string   `json:"body"`
	Draft     bool     `json:"isDraft"`
	State     string   `json:"state"`
	URL       string   `json:"url"`
	Labels    []string `json:"labels"`
	Comments  []string `json:"comments"`
	Author    login    `json:"author"`
}

func ck(name, conclusion string) check {
	return check{name, "ci", conclusion, Now.Add(-time.Hour).UTC().Format(time.RFC3339)}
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

// gh answers "pr list" and "pr view NUMBER" for the project it runs in, and refuses the rest.
func gh(args []string) int {
	fail := func(text string) int { fmt.Fprintln(os.Stderr, text); return 1 }
	o, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return fail("not a git repository")
	}
	repo := filepath.Base(filepath.Dir(strings.TrimSpace(string(o))))
	list := []pull{}
	for _, q := range pulls[repo] {
		q.State, q.URL, q.Author = "OPEN", fmt.Sprintf("https://github.com/acme/%s/pull/%d", repo, q.Number), login{"ada"}
		q.Labels, q.Comments = []string{}, []string{}
		list = append(list, q)
	}
	say := func(v any) int {
		if err := json.NewEncoder(os.Stdout).Encode(v); err != nil {
			return fail("write the answer: " + err.Error())
		}
		return 0
	}
	if len(args) >= 2 && args[0] == "pr" && args[1] == "list" {
		return say(list)
	}
	if len(args) >= 3 && args[0] == "pr" && args[1] == "view" {
		for _, q := range list {
			if strconv.Itoa(q.Number) == args[2] {
				return say(q)
			}
		}
		return fail("no pull request " + args[2])
	}
	return fail("the stand-in does not know: gh " + strings.Join(args, " "))
}
