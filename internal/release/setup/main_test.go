package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/release"
)

// hub stands in for GitHub. It keeps what it is told, and answers like the real one.
type hub struct {
	admin     bool
	immutable bool
	rules     []map[string]any
	allowed   map[string][]map[string]any // by environment
	secrets   map[string]string           // by environment
	changes   int
}

func (h *hub) gh(in []byte, args ...string) ([]byte, error) {
	none := errors.New("gh api: Not Found (HTTP 404)")
	if args[0] == "secret" {
		h.changes++
		h.secrets[args[len(args)-1]] = string(in)
		return nil, nil
	}
	method, path := "GET", args[1]
	if args[1] == "--method" {
		method, path = args[2], args[3]
		h.changes++
	}
	path = strings.TrimPrefix(path, "repos/o/r")
	var body map[string]any
	if len(in) > 0 {
		if err := json.Unmarshal(in, &body); err != nil {
			return nil, err
		}
	}
	part := strings.Split(strings.TrimPrefix(path, "/environments/"), "/")
	env, known := part[0], h.allowed[part[0]] != nil
	switch {
	case path == "":
		return fmt.Appendf(nil, `{"permissions":{"admin":%v}}`, h.admin), nil
	case path == "/immutable-releases" && method == "PUT":
		h.immutable = true
		return nil, nil
	case path == "/immutable-releases":
		return fmt.Appendf(nil, `{"enabled":%v}`, h.immutable), nil
	case path == "/rulesets":
		body["id"] = 7
		h.rules = append(h.rules, body)
		return nil, nil
	case path == "/rulesets/7" && method == "PUT":
		body["id"] = 7
		h.rules[0] = body
		return nil, nil
	case path == "/rulesets/7":
		return json.Marshal(h.rules[0])
	case strings.HasPrefix(path, "/rulesets?"):
		short := []map[string]any{} // the list says nothing of what a ruleset forbids
		for _, r := range h.rules {
			short = append(short, map[string]any{"id": r["id"], "name": r["name"], "target": r["target"], "enforcement": r["enforcement"]})
		}
		return json.Marshal(short)
	case method == "PUT":
		h.allowed[env] = []map[string]any{}
		return nil, nil
	case !known:
		return nil, none
	case len(part) == 1:
		return []byte(`{"deployment_branch_policy":{"protected_branches":false,"custom_branch_policies":true}}`), nil
	case part[1] == "secrets" && h.secrets[env] == "":
		return []byte(`{"secrets":[]}`), nil
	case part[1] == "secrets":
		return []byte(`{"secrets":[{"name":"LENS_RELEASE_KEY"}]}`), nil
	case method == "POST":
		h.allowed[env] = append(h.allowed[env], body)
		return nil, nil
	}
	return json.Marshal(map[string]any{"branch_policies": h.allowed[env]})
}

func empty() *hub {
	return &hub{admin: true, allowed: map[string][]map[string]any{}, secrets: map[string]string{}}
}

func (h *hub) forbids() string {
	var out []string
	for _, r := range h.rules[0]["rules"].([]any) {
		out = append(out, r.(map[string]any)["type"].(string))
	}
	return strings.Join(out, " ")
}

// A repository that was set up before there was a button lets only an administrator make a tag.
func TestAnOlderRulesetLetsTheButtonMakeATag(t *testing.T) {
	t.Parallel()
	h, file := empty(), filepath.Join(t.TempDir(), "keys.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := `{"id":7,"name":"Releases","target":"tag","enforcement":"active","bypass_actors":[{"actor_id":5}],"conditions":{"ref_name":{"include":["refs/tags/v*"]}},"rules":[{"type":"creation"},{"type":"update"},{"type":"deletion"}]}`
	h.rules = []map[string]any{{}}
	if err := json.Unmarshal([]byte(old), &h.rules[0]); err != nil {
		t.Fatal(err)
	}
	run := func(apply bool) string {
		var said strings.Builder
		if err := (setup{gh: h.gh, out: &said, repo: "o/r", keys: file, apply: apply}).run(); err != nil {
			t.Fatal(err)
		}
		return said.String()
	}
	if said := run(false); h.forbids() != "creation update deletion" || !strings.Contains(said, "PUT repos/o/r/rulesets/7") {
		t.Errorf("without -apply: %s, said %s", h.forbids(), said)
	}
	run(true)
	if h.forbids() != "update deletion" || h.rules[0]["bypass_actors"] == nil || h.rules[0]["conditions"] == nil || h.rules[0]["enforcement"] != "active" {
		t.Errorf("after -apply: %v", h.rules[0])
	}
	h.changes = 0
	if run(true); h.changes != 0 {
		t.Errorf("the second time: %d changes", h.changes)
	}
}

func TestSetup(t *testing.T) {
	t.Parallel()
	h, file := empty(), filepath.Join(t.TempDir(), "keys.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(apply bool, replace string) (string, error) {
		var said strings.Builder
		err := setup{gh: h.gh, out: &said, repo: "o/r", keys: file, apply: apply, replace: replace}.run()
		for _, k := range h.secrets {
			if strings.Contains(said.String(), k) || err != nil && strings.Contains(err.Error(), k) {
				t.Error("it printed a private key")
			}
		}
		return said.String(), err
	}
	keys := func() []release.Key {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		k, err := release.ReadKeys(string(b))
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	signs := func(env string) bool {
		s, err := release.Sign(h.secrets[env], "v1.0.0", []byte("sums"))
		return err == nil && release.Verify(keys(), "v1.0.0", []byte("sums"), s) == nil
	}

	if said, err := run(false, ""); err != nil || h.changes != 0 || len(keys()) != 0 || !strings.Contains(said, "Nothing was changed") {
		t.Fatalf("without -apply: %v, %d changes, said %s", err, h.changes, said)
	}
	if _, err := run(true, ""); err != nil {
		t.Fatal(err)
	}
	if !h.immutable || len(h.rules) != 1 || len(h.allowed) != 2 || len(keys()) != 2 || !signs("release") || !signs("release-backup") || h.forbids() != "update deletion" {
		t.Errorf("after -apply: %+v", h.rules)
	}
	if h.secrets["release"] == h.secrets["release-backup"] {
		t.Error("both environments have the same key")
	}
	h.changes = 0
	if _, err := run(true, ""); err != nil || h.changes != 0 {
		t.Errorf("the second time: %v, %d changes", err, h.changes)
	}
	was, other := h.secrets["release"], h.secrets["release-backup"]
	if _, err := run(true, "release"); err != nil || h.secrets["release"] == was || h.secrets["release-backup"] != other || len(keys()) != 2 || !signs("release") || !signs("release-backup") {
		t.Errorf("after -replace: %v", err)
	}

	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(true, ""); err == nil {
		t.Error("a secret whose public half is lost was taken as fine")
	}
	h.allowed["release"] = append(h.allowed["release"], map[string]any{"name": "main", "type": "branch"})
	if _, err := run(true, ""); err == nil || !strings.Contains(err.Error(), "main") {
		t.Errorf("a branch may use the key, and it said %v", err)
	}
	h.admin, h.changes = false, 0
	if _, err := run(true, ""); err == nil || h.changes != 0 {
		t.Error("it went on without the rights for it")
	}
}
