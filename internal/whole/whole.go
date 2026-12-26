// Package whole runs a program and gives all that it wrote, also on a busy machine.
package whole

import (
	"cmp"
	"io"
	"os"
	"os/exec"
	"time"
)

const look = 100 * time.Millisecond // how often Lens looks whether an output has become too long

// Output runs a program and gives all that it wrote, and its errors. The program writes into files and not to Lens: so
// nothing has to be read while it runs, and when it has ended, what it wrote is whole. Read through a pipe, an answer was
// cut when Lens did not get its turn in time on a busy machine, and a child that kept the output open held Lens up.
// What the program is given to read is in a file for the same reason: it could have ended well, and only the pipe to it
// was not closed in time. The files have no name any more when something is written into them, so nothing of it stays,
// however Lens ends.
//
// A program that writes without end is stopped when it has written more than most, or more errors than mostErrs, in bytes.
// Then Output gives one byte more than that. 0 is no limit.
func Output(x *exec.Cmd, most, mostErrs int64) (out, errs []byte, err error) {
	limits := [2]int64{most, mostErrs}
	var files [2]*os.File
	for i := range files {
		f, err := nameless()
		if err != nil {
			return nil, nil, err
		}
		defer func() { _ = f.Close() }() // it was only read
		files[i] = f
	}
	x.Stdout, x.Stderr = files[0], files[1]
	if _, file := x.Stdin.(*os.File); x.Stdin != nil && !file {
		f, err := nameless()
		if err != nil {
			return nil, nil, err
		}
		defer func() { _ = f.Close() }() // the program has one of its own
		if _, err := io.Copy(f, x.Stdin); err != nil {
			return nil, nil, err
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, nil, err
		}
		x.Stdin = f
	}
	if err := x.Start(); err != nil {
		return nil, nil, err
	}
	ended := make(chan struct{})
	go func() {
		for {
			select {
			case <-ended:
				return
			case <-time.After(look):
				for i, f := range files {
					if at, err := f.Stat(); err == nil && limits[i] > 0 && at.Size() > limits[i] {
						_ = x.Process.Kill() // it may have ended just now
						return
					}
				}
			}
		}
	}()
	err = x.Wait()
	close(ended)
	read := func(i int) []byte {
		end := limits[i] + 1
		if limits[i] == 0 {
			end = 1<<63 - 1
		}
		b, failed := io.ReadAll(io.NewSectionReader(files[i], 0, end))
		err = cmp.Or(err, failed)
		return b
	}
	return read(0), read(1), err
}

// nameless is a new file that only this process and what it starts can reach.
func nameless() (*os.File, error) {
	f, err := os.CreateTemp("", "lens-") // for this user only
	if err != nil {
		return nil, err
	}
	if err := os.Remove(f.Name()); err != nil {
		_ = f.Close() // the first error says more
		return nil, err
	}
	return f, nil
}
