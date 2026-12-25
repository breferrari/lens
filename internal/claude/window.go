package claude

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/breferrari/lens/internal/core"
)

const (
	million = 1_000_000
	tuned   = 400_000 // where Claude Code compacts by itself on a model with a window of a million
)

var (
	versioned = regexp.MustCompile(`^claude-(opus|sonnet|haiku|fable)-(\d+)(?:-(\d{1,2}))?(?:-\d{8})?$`)
	// The first version of each family with a window of a million, from the documentation of Claude Code on 2026-12-25.
	widest = map[string][2]int{"opus": {4, 7}, "sonnet": {5, 0}, "haiku": {5, 5}, "fable": {0, 0}}
)

// wide says whether a model is known to have a window of a million.
func wide(model string) bool {
	m := versioned.FindStringSubmatch(model)
	if m == nil {
		return false
	}
	major, _ := strconv.Atoi(m[2]) // only digits get here
	minor, _ := strconv.Atoi(m[3])
	from := widest[m[1]]
	return major > from[0] || major == from[0] && minor >= from[1]
}

// settings is what a file with settings says about compacting.
type settings struct {
	Window  *int  `json:"autoCompactWindow"`
	Enabled *bool `json:"autoCompactEnabled"`
	Models  map[string]struct {
		Window *int `json:"autoCompactWindow"`
	} `json:"modelSettings"`
	Env map[string]any
}

// window is what Claude Code measures the context of a session against, or 0 if it cannot be told: how many tokens it
// holds when it compacts. A session that was started with a window of its own does not say so anywhere.
func (a Agent) window(f file, model string) int {
	if !wide(model) || !since(f.Version, 2, 1, 336) { // before that it was measured against all that the model takes
		return 0
	}
	size, compacts := tuned, true
	for _, name := range []string{ // the later ones count more
		filepath.Join(a.Dir, "settings.json"),
		filepath.Join(f.CWD, ".claude", "settings.json"),
		filepath.Join(f.CWD, ".claude", "settings.local.json"),
	} {
		b, err := os.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var s settings
		if err != nil || json.Unmarshal(b, &s) != nil {
			return 0
		}
		for k := range s.Env {
			if strings.Contains(k, "COMPACT") || strings.Contains(k, "1M_CONTEXT") {
				return 0
			}
		}
		if s.Enabled != nil {
			compacts = *s.Enabled
		}
		if own := s.Models[model].Window; own != nil {
			size = *own
		} else if s.Window != nil {
			size = *s.Window
		}
	}
	if !compacts {
		return million
	}
	return min(size, million)
}

// full is how full a context is, in percent, or 0 if that cannot be told.
func (a Agent) full(f file, t talk) int {
	if t.tokens == 0 {
		return 0
	}
	size := a.window(f, t.model)
	if size <= 0 || t.tokens > size { // then it has another window than it seems
		return 0
	}
	return max(1, t.tokens*100/size)
}

// since says whether a version is this one or a later one.
func since(version string, want ...int) bool {
	parts := strings.Split(version, ".")
	for i, w := range want {
		if i >= len(parts) {
			return false
		}
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < w {
			return false
		}
		if n > w {
			return true
		}
	}
	return true
}

// modelName is what Claude Code calls a model, such as "Opus 5.6" for claude-opus-5-6. A name of another kind stays.
func modelName(id string) string {
	m := versioned.FindStringSubmatch(id)
	if m == nil {
		return core.Clean(id)
	}
	name := strings.ToUpper(m[1][:1]) + m[1][1:] + " " + m[2]
	if m[3] != "" {
		name += "." + m[3]
	}
	return name
}
