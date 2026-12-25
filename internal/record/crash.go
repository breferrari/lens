package record

import (
	"fmt"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

// Crash is a fault that ends Lens. As a text it is all that Go says about it, for the terminal.
type Crash struct{ text, what, at string }

func (c Crash) String() string { return c.text }

// Facts says what it was, in Go's own words, and where in Lens. What else a panic says may be from outside.
func (c Crash) Facts() []Fact { return []Fact{plain("what", c.what), plain("at", c.at)} }

const module = "github.com/breferrari/lens/"

// Fell is what a deferred function has recovered. It has to be called there, because it looks for the place itself.
func Fell(r any) Crash {
	if c, ok := r.(Crash); ok { // it was beside the loop, and the place is that
		return c
	}
	c := Crash{fmt.Sprintf("%v\n\n%s", r, debug.Stack()), "something else", "not known"}
	if err, ok := r.(runtime.Error); ok {
		c.what = strings.TrimPrefix(err.Error(), "runtime error: ")
	}
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for fell, more := false, true; more; {
		var f runtime.Frame
		f, more = frames.Next()
		if in, ok := strings.CutPrefix(f.Function, module); ok && fell { // the path of the file is that of whoever built it
			dir, name := path.Split(in)
			name, _, _ = strings.Cut(name, ".")
			c.at = fmt.Sprintf("%s%s/%s:%d", dir, name, filepath.Base(f.File), f.Line)
			break
		}
		fell = fell || f.Function == "runtime.gopanic"
	}
	return c
}
