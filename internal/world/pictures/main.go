// Pictures makes the pictures of the README again: it runs Lens in an invented world, goes through the steps of a file
// for each picture, and draws what Lens wrote, as it came. Run it by hand, from the root of the repository. It needs the
// font Menlo, rsvg-convert, and ffmpeg for the animations.
//
//	tools/pictures              make all of them
//	tools/pictures answer.gif   make only those with these names
//
// The steps are in docs/pictures. What moves is recorded while it moves, so two recordings differ a little.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/breferrari/lens/internal/world"
	"github.com/breferrari/lens/internal/world/reference"
)

const (
	steps = "docs/pictures"
	rate  = 25 // frames in a second. A GIF counts in hundredths, so 30 would not be even
	sharp = 1980.0
)

func main() {
	world.StandIn()
	to := flag.String("to", "docs", "the folder for the pictures")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *to, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "pictures:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, to string, names []string) (err error) {
	for _, n := range []string{"rsvg-convert", "ffmpeg"} {
		if _, err := exec.LookPath(n); err != nil {
			return err
		}
	}
	found, err := filepath.Glob(filepath.Join(steps, "*.steps"))
	if err != nil {
		return err
	}
	all := []string{"logo.svg"}
	for _, f := range found {
		all = append(all, strings.TrimSuffix(filepath.Base(f), ".steps"))
	}
	if len(names) == 0 {
		names = all
	}
	dir, err := os.MkdirTemp("", "lens-pictures-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	lens := filepath.Join(dir, "lens")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", lens, ".").CombinedOutput(); err != nil {
		return fmt.Errorf("build Lens: %w: %s", err, out)
	}
	world.Now = time.Now().UTC() // so that Lens says "2 min ago", as it does outside
	for _, n := range names {
		if !slices.Contains(all, n) {
			return fmt.Errorf("no picture is called %q. There are %s", n, strings.Join(all, ", "))
		}
		if n == "logo.svg" {
			err = os.WriteFile(filepath.Join(to, n), []byte(logo()), 0o600)
		} else {
			err = one(ctx, lens, dir, n, filepath.Join(to, n))
		}
		if err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
		fmt.Println(filepath.Join(to, n))
	}
	return nil
}

func one(ctx context.Context, lens, dir, name, to string) error {
	text, err := os.ReadFile(filepath.Join(steps, name+".steps"))
	if err != nil {
		return err
	}
	s, err := read(string(text))
	if err != nil {
		return err
	}
	films := make([]film, len(s.panes))
	var all sync.WaitGroup
	errs := make([]error, len(s.panes))
	for i, p := range s.panes {
		all.Go(func() { films[i], errs[i] = play(ctx, lens, p) })
	}
	all.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	work := filepath.Join(dir, name)
	if err := os.Mkdir(work, 0o700); err != nil {
		return err
	}
	if filepath.Ext(name) == ".gif" {
		if len(films) != 1 {
			return errors.New("an animation has one pane")
		}
		return animate(ctx, s.frame, films[0], work, to)
	}
	var at []moment
	for _, f := range films {
		m, err := f.moments(f.to, f.to)
		if err != nil {
			return err
		}
		at = append(at, m[0])
	}
	svg, w := picture(s.frame, films, at)
	return paint(ctx, svg, max(1, sharp/w), to)
}

// moment is a frame: what is on the screen, and the finger over it.
type moment struct {
	screen     reference.Screen
	sent       map[string][]byte
	finger     spot
	seen, down float64
}

// moments gives the frames from one time to another. Lens writes a frame between two marks, and half of one is not shown.
func (f film) moments(from, to time.Duration) (out []moment, err error) {
	t := reference.NewTerminal(f.cols, f.rows)
	t.Keep = true
	whole, tail, n := t.Screen(), "", 0
	for at := from; at <= to; at += time.Second / rate {
		for ; n < len(f.pieces) && f.pieces[n].at <= at; n++ {
			if _, err := io.WriteString(t, f.pieces[n].text); err != nil {
				return nil, err
			}
			tail += f.pieces[n].text
			if begins, ends := strings.LastIndex(tail, "\x1b[?2026h"), strings.LastIndex(tail, "\x1b[?2026l"); ends > begins {
				whole = t.Screen()
			}
			tail = tail[max(0, len(tail)-1<<16):]
		}
		m := moment{screen: whole, sent: map[string][]byte{}}
		for id, png := range t.Sent {
			if n, err := strconv.Atoi(id); err == nil {
				m.sent[strconv.Itoa(n&0xffffff)] = png
			}
		}
		m.finger, m.seen, m.down = f.finger(at)
		out = append(out, m)
	}
	return out, nil
}

func paint(ctx context.Context, svg string, zoom float64, to string) error {
	c := exec.CommandContext(ctx, "rsvg-convert", "--unlimited", "-z", fmt.Sprint(zoom), "-o", to)
	c.Stdin = strings.NewReader(svg)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("rsvg-convert: %w: %s", err, out)
	}
	return nil
}

// animate draws each frame that is not like the one before, and puts them together.
func animate(ctx context.Context, frame string, f film, dir, to string) error {
	list, err := f.moments(f.from, f.to)
	if err != nil {
		return err
	}
	var (
		all    sync.WaitGroup
		mu     sync.Mutex // guards errs
		errs   []error
		order  strings.Builder
		places = make(chan struct{}, max(2, runtime.NumCPU()/2))
		drawn  = map[string]string{}
	)
	for i, m := range list {
		svg, w := picture(frame, []film{f}, []moment{m})
		file := drawn[svg]
		if file == "" {
			file = fmt.Sprintf("%05d.png", i)
			drawn[svg] = file
			all.Go(func() {
				places <- struct{}{}
				defer func() { <-places }()
				if err := paint(ctx, svg, max(720, 9*float64(f.cols))/w, filepath.Join(dir, file)); err != nil {
					mu.Lock()
					defer mu.Unlock()
					errs = append(errs, err)
				}
			})
		}
		fmt.Fprintf(&order, "file '%s'\nduration %g\n", file, 1.0/rate)
	}
	all.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "order.txt"), []byte(order.String()), 0o600); err != nil {
		return err
	}
	whole := filepath.Join(dir, "whole.gif")
	c := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-y", "-f", "concat", "-i", filepath.Join(dir, "order.txt"), "-vf",
		fmt.Sprintf("fps=%d,split[a][b];[a]palettegen=stats_mode=full[p];[b][p]paletteuse=dither=none", rate), whole)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return shrink(whole, to)
}

// shrink leaves out of each frame what the one before has already. ffmpeg does not, when the corners are transparent.
func shrink(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		return err
	}
	all := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	palette := g.Image[0].Palette
	none := uint8(slices.IndexFunc(palette, func(c color.Color) bool { _, _, _, a := c.RGBA(); return a == 0 }))
	shown := slices.Repeat([]uint8{none}, all.Dx()*all.Dy())
	out := gif.GIF{Config: g.Config}
	for i, f := range g.Image {
		if len(f.Palette) != len(palette) {
			return errors.New("the frames have colours of their own")
		}
		next, box := image.NewPaletted(all, palette), image.Rectangle{}
		for y := range all.Dy() {
			for x := range all.Dx() {
				at := y*all.Dx() + x
				next.Pix[at] = none
				if !(image.Point{X: x, Y: y}).In(f.Rect) {
					continue
				}
				if c := f.ColorIndexAt(x, y); c != none && c != shown[at] {
					next.Pix[at], shown[at] = c, c
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if last := len(out.Delay) - 1; box.Empty() && last >= 0 {
			out.Delay[last] += g.Delay[i]
			continue
		}
		out.Image = append(out.Image, next.SubImage(box).(*image.Paletted))
		out.Delay, out.Disposal = append(out.Delay, g.Delay[i]), append(out.Disposal, gif.DisposalNone)
	}
	var small bytes.Buffer
	if err := gif.EncodeAll(&small, &out); err != nil {
		return err
	}
	return os.WriteFile(to, small.Bytes(), 0o600)
}
