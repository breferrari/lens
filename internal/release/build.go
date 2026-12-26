package release

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Build is the version that Go wrote into a program. A build of a release has its tag. Any other one has the number that
// would come after the last tag, and its commit.
type Build struct {
	number []int
	made   time.Time // when its commit was, or zero for a tag
	name   string    // the tag, if nothing was changed after it
}

// ahead is what Go puts behind the number if the commit has no tag: v0.1.1-0.20260103120000-0123456789ab, or without the 0
// if there was no tag before it.
var ahead = regexp.MustCompile(`^(?:[\w.-]*\.)?(\d{14})-[0-9a-f]{12}$`)

// ReadBuild reads such a version. It cannot if Go did not know one, as with "go run".
func ReadBuild(s string) (b Build, ok bool) {
	tag, changed := strings.CutSuffix(s, "+dirty")
	v, commit, after := strings.Cut(tag, "-")
	n, err := numbers(v)
	if err != nil {
		return Build{}, false
	}
	b.number = n
	if after {
		m := ahead.FindStringSubmatch(commit)
		if m == nil {
			return Build{}, false
		}
		if b.made, err = time.Parse("20060102150405", m[1]); err != nil {
			return Build{}, false
		}
	} else if !changed {
		b.name = v
	}
	return b, true
}

// String is the release that it is, or where it comes from.
func (b Build) String() string {
	if b.name == "" {
		return "built from the source"
	}
	return b.name
}

// OlderThan says whether a release is newer, by its version and the time of its commit. One that was built from a commit
// without a tag is older only if both say so: a clone without tags does not know their numbers, and a branch can be newer
// than the release.
func (b Build) OlderThan(version string, made time.Time) (bool, error) {
	n, err := numbers(version)
	if err != nil {
		return false, err
	}
	if b.made.IsZero() {
		return slices.Compare(n, b.number) > 0, nil
	}
	return slices.Compare(n, b.number) >= 0 && made.After(b.made), nil
}

// numbers takes a version like v1.2.3 apart.
func numbers(version string) ([]int, error) {
	m := number.FindStringSubmatch(version)
	if m == nil {
		return nil, fmt.Errorf("%q is not a version like v1.2.3", version)
	}
	out := make([]int, 3)
	for i, s := range m[1:] {
		var err error
		if out[i], err = strconv.Atoi(s); err != nil {
			return nil, fmt.Errorf("read the version %s: %w", version, err)
		}
	}
	return out, nil
}
