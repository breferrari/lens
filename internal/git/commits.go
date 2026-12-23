package git

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

// Commits gives, for each of these hashes that is a commit, the folders whose repository has it. It asks each folder
// once for all of them. A folder that cannot be asked takes nothing from the others, and is the error.
func (r Repos) Commits(ctx context.Context, hashes, folders []string) (in map[string][]string, failed error) {
	hashes = slices.DeleteFunc(slices.Clone(hashes), func(h string) bool { return !hash.MatchString(h) })
	in = map[string][]string{}
	if len(hashes) == 0 {
		return in, nil
	}
	for _, dir := range folders {
		if !filepath.IsAbs(dir) {
			continue
		}
		asks := strings.NewReader(strings.Join(hashes, "^{commit}\n") + "^{commit}\n")
		said, err := r.feed(ctx, asks, dir, "cat-file", "--batch-check=%(objecttype)")
		switch e, ok := errors.AsType[*failure](err); {
		case ctx.Err() != nil:
			return in, ctx.Err()
		case ok && e.noRepository(), errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			failed = cmp.Or(failed, err)
			continue
		}
		lines := strings.Split(strings.TrimSuffix(said, "\n"), "\n")
		if len(lines) != len(hashes) {
			failed = cmp.Or(failed, errors.New("git's answer could not be read"))
			continue
		}
		for i, l := range lines { // in the order of the questions
			if l == "commit" {
				in[hashes[i]] = append(in[hashes[i]], dir)
			}
		}
	}
	return in, failed
}
