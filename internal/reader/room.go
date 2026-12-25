package reader

import (
	"context"
	"io/fs"
	"path/filepath"
	"syscall"
)

// Room measures what a folder takes on the disk. A copy that macOS made without writing it again counts too, so deleting
// the folder can free less.
func Room(ctx context.Context, dir string) (bytes int64, err error) {
	seen := map[uint64]bool{} // files with several names
	err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		is, err := d.Info()
		if err != nil {
			return err
		}
		if s, ok := is.Sys().(*syscall.Stat_t); ok && !seen[s.Ino] {
			bytes += s.Blocks * 512
			if s.Nlink > 1 && !d.IsDir() {
				seen[s.Ino] = true
			}
		}
		return nil
	})
	if err != nil {
		return 0, err // a part of it would look like all
	}
	return bytes, nil
}
