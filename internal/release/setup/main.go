// Command setup prepares a repository on GitHub for signed releases. Its administrator runs it once. Without -apply it
// only says what it would do. It can run again: what is there already stays.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/release"
)

const (
	secret  = "LENS_RELEASE_KEY"
	ruleset = "Releases"
	tags    = "v*"
)

// environments hold one key each. Lens trusts both, so a release can be signed with the second if the first is lost.
var environments = []string{"release", "release-backup"}

func main() {
	apply := flag.Bool("apply", false, "change the repository")
	replace := flag.String("replace", "", "make a new key for this `environment`, in place of the one it has")
	file := flag.String("keys", "internal/release/keys.txt", "the `file` with the public keys")
	flag.Parse()
	if flag.NArg() != 1 || !regexp.MustCompile(`^[\w.-]+/[\w.-]+$`).MatchString(flag.Arg(0)) || *replace != "" && !slices.Contains(environments, *replace) {
		fmt.Fprintln(os.Stderr, "setup [-apply] [-replace release|release-backup] OWNER/REPOSITORY")
		os.Exit(2)
	}
	s := setup{gh: gh, out: os.Stdout, repo: flag.Arg(0), keys: *file, apply: *apply, replace: *replace}
	if err := s.run(); err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		os.Exit(1)
	}
}

// gh runs the program of that name. What goes in is never part of an error: it may be a key.
func gh(in []byte, args ...string) ([]byte, error) {
	ctx, end := context.WithTimeout(context.Background(), time.Minute)
	defer end()
	c := exec.CommandContext(ctx, "gh", args...)
	c.Stdin = bytes.NewReader(in)
	out, err := c.Output()
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		err = fmt.Errorf("gh %s: %s", strings.Join(args[:2], " "), strings.TrimSpace(string(exit.Stderr)))
	}
	return out, err
}

type setup struct {
	gh      func(in []byte, args ...string) ([]byte, error)
	out     io.Writer
	repo    string
	keys    string // the file
	apply   bool
	replace string
}

// say prints a line for the person who runs this.
func (s setup) say(format string, a ...any) error {
	_, err := fmt.Fprintf(s.out, format+"\n", a...)
	return err
}

// read asks GitHub something.
func (s setup) read(to any, path string) error {
	b, err := s.gh(nil, "api", "repos/"+s.repo+path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, to)
}

// change says what it does, and does it only with -apply.
func (s setup) change(what, method, path string, body any) error {
	if err := s.say("%s\n  %s repos/%s%s", what, method, s.repo, path); err != nil {
		return err
	}
	args := []string{"api", "--method", method, "repos/" + s.repo + path}
	var in []byte
	if body != nil {
		var err error
		if in, err = json.Marshal(body); err != nil {
			return err
		}
		if err := s.say("  %s", in); err != nil {
			return err
		}
		args = append(args, "--input", "-")
	}
	if !s.apply {
		return nil
	}
	_, err := s.gh(in, args...)
	return err
}

type object = map[string]any

func (s setup) run() error {
	var about struct {
		Permissions struct{ Admin bool }
	}
	if err := s.read(&about, ""); err != nil {
		return err
	}
	if !about.Permissions.Admin {
		return fmt.Errorf("the account that gh uses is no administrator of %s", s.repo)
	}
	for _, step := range []func() error{s.immutable, s.protect, s.environments} {
		if err := step(); err != nil {
			return err
		}
	}
	if !s.apply {
		return s.say("Nothing was changed. Run it with -apply to do this.")
	}
	return s.say("Done. If %s changed, commit it: Lens trusts only the keys in it.", s.keys)
}

func (s setup) immutable() error {
	var now struct{ Enabled bool }
	if err := s.read(&now, "/immutable-releases"); err != nil && !missing(err) {
		return err
	}
	if now.Enabled {
		return s.say("ok  a published release cannot be changed")
	}
	return s.change("Make published releases impossible to change", "PUT", "/immutable-releases", nil)
}

func missing(err error) bool { return strings.Contains(err.Error(), "HTTP 404") }

const admin = 5 // GitHub's number for the role of an administrator

func (s setup) protect() error {
	var all []struct {
		ID           int
		Name, Target string
		Enforcement  string
	}
	if err := s.read(&all, "/rulesets?per_page=100"); err != nil {
		return err
	}
	for _, r := range all {
		if r.Name != ruleset || r.Target != "tag" {
			continue
		}
		if r.Enforcement != "active" {
			return fmt.Errorf("the ruleset %q is there but not active; look at it on GitHub", ruleset)
		}
		return s.loosen(r.ID)
	}
	return s.change("Let nobody but an administrator move or delete a tag "+tags, "POST", "/rulesets", object{
		"name": ruleset, "target": "tag", "enforcement": "active",
		"bypass_actors": []object{{"actor_id": admin, "actor_type": "RepositoryRole", "bypass_mode": "always"}},
		"conditions":    object{"ref_name": object{"include": []string{"refs/tags/" + tags}, "exclude": []string{}}},
		"rules":         []object{{"type": "update"}, {"type": "deletion"}},
	})
}

// loosen lets who can write make a release tag. The workflow that bumps the version does, and it is no administrator.
func (s setup) loosen(id int) error {
	at := fmt.Sprintf("/rulesets/%d", id)
	var r struct {
		Name        string            `json:"name"`
		Target      string            `json:"target"`
		Enforcement string            `json:"enforcement"`
		Bypass      []json.RawMessage `json:"bypass_actors"`
		Conditions  json.RawMessage   `json:"conditions"`
		Rules       []object          `json:"rules"`
	}
	if err := s.read(&r, at); err != nil {
		return err
	}
	all := len(r.Rules)
	r.Rules = slices.DeleteFunc(r.Rules, func(x object) bool { return x["type"] == "creation" })
	if len(r.Rules) == all {
		return s.say("ok  nobody but an administrator can move or delete a tag %s", tags)
	}
	return s.change("Let who can write to the repository make a tag "+tags+", so that a release can be made with a button", "PUT", at, r)
}

func (s setup) environments() error {
	text, err := os.ReadFile(s.keys)
	if err != nil {
		return err
	}
	keys, err := release.ReadKeys(string(text))
	if err != nil {
		return err
	}
	for _, name := range environments {
		if err := s.restrict(name); err != nil {
			return err
		}
		if keys, err = s.key(name, keys); err != nil {
			return err
		}
	}
	return nil
}

// restrict makes an environment whose secret only a run for a release tag can read.
func (s setup) restrict(name string) error {
	at := "/environments/" + name
	var now struct {
		Policy *struct {
			Custom bool `json:"custom_branch_policies"`
		} `json:"deployment_branch_policy"`
	}
	if err := s.read(&now, at); err != nil && !missing(err) {
		return err
	}
	if now.Policy == nil || !now.Policy.Custom {
		if err := s.change("Make the environment "+name+", for chosen tags only", "PUT", at, object{
			"deployment_branch_policy": object{"protected_branches": false, "custom_branch_policies": true},
		}); err != nil {
			return err
		}
	}
	var allowed struct {
		List []struct{ Name, Type string } `json:"branch_policies"`
	}
	if err := s.read(&allowed, at+"/deployment-branch-policies"); err != nil && !missing(err) {
		return err
	}
	there := false
	for _, p := range allowed.List {
		if p.Name != tags || p.Type != "tag" {
			return fmt.Errorf("the environment %s also allows the %s %q; remove that on GitHub first", name, p.Type, p.Name)
		}
		there = true
	}
	if there {
		return s.say("ok  only tags %s can use the environment %s", tags, name)
	}
	return s.change("Let only tags "+tags+" use "+name, "POST", at+"/deployment-branch-policies", object{"name": tags, "type": "tag"})
}

// key makes a pair of keys for an environment without one. The private half goes to GitHub and nowhere else.
func (s setup) key(name string, keys []release.Key) ([]release.Key, error) {
	var held struct {
		Secrets []struct{ Name string }
	}
	if err := s.read(&held, "/environments/"+name+"/secrets"); err != nil && !missing(err) {
		return nil, err
	}
	has := slices.ContainsFunc(held.Secrets, func(x struct{ Name string }) bool { return x.Name == secret })
	at := slices.IndexFunc(keys, func(k release.Key) bool { return k.Name == name })
	if s.replace != name && has && at >= 0 {
		return keys, s.say("ok  %s has a key", name)
	}
	if s.replace != name && (has || at >= 0) {
		return nil, fmt.Errorf("%s has only one half of a key; -replace %s makes a new pair", name, name)
	}
	if err := s.say("Make a key for %s: the private half as its secret %s, the public half in %s", name, secret, s.keys); err != nil || !s.apply {
		return keys, err
	}
	private, public, err := release.NewKey()
	if err != nil {
		return nil, err
	}
	if _, err := s.gh([]byte(private), "secret", "set", secret, "--repo", s.repo, "--env", name); err != nil {
		return nil, err
	}
	if at >= 0 {
		keys[at].Public = public
	} else {
		keys = append(keys, release.Key{Name: name, Public: public})
	}
	return keys, os.WriteFile(s.keys, []byte(release.WriteKeys(keys)), 0o644)
}
