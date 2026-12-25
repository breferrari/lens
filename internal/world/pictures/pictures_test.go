package main

import (
	"encoding/xml"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/breferrari/lens/internal/world"
)

func TestMain(m *testing.M) {
	world.StandIn()
	os.Exit(m.Run())
}

func TestEveryFileOfStepsCanBeRead(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../../" + steps + "/*.steps")
	if err != nil || len(files) == 0 {
		t.Fatalf("there are %d files, %v", len(files), err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s, err := read(string(b))
		if err != nil {
			t.Errorf("%s: %v", f, err)
		}
		for _, p := range s.panes {
			if len(p) == 0 || p[0].do != "size" {
				t.Errorf("%s: a pane does not begin with its size", f)
			}
		}
	}
	if _, err := read("size 46 46\n# a remark\njump high"); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("a step that is none: %v", err)
	}
}

func TestTheFingerIsThereBeforeTheTapAndGoesAfterIt(t *testing.T) {
	t.Parallel()
	f := film{touches: []touch{{spot: spot{5, 7}, comes: time.Second, down: time.Second + aim}}}
	seen := func(at time.Duration) float64 { _, s, _ := f.finger(at); return s }
	if before, there, after := seen(time.Second-1), seen(time.Second+aim), seen(time.Second+aim+2*lift); before != 0 || there != 1 || after != 0 {
		t.Errorf("seen %v before, %v at the tap, %v after", before, there, after)
	}
	if at, _, down := f.finger(time.Second + aim); at != (spot{5, 7}) || down != 1 {
		t.Errorf("at %v, down %v", at, down)
	}
}

func TestATapFindsTheSecondOfTwo(t *testing.T) {
	t.Parallel()
	rows := []string{"", "│ npm run  go › │ │ 3 answers  go › │"}
	for text, want := range map[string]spot{"go ›": {13, 1.5}, "3 answers … go ›": {33, 1.5}} {
		if at, there := place(rows, text); !there || at != want {
			t.Errorf("%s is at %v, want %v", text, at, want)
		}
	}
	for _, text := range []string{"4 answers … go ›", "3 answers … npm"} {
		if at, there := place(rows, text); there {
			t.Errorf("%s is at %v", text, at)
		}
	}
}

// Leaving out what did not change must not change a picture.
func TestASmallerAnimationShowsTheSame(t *testing.T) {
	t.Parallel()
	colours := color.Palette{color.RGBA{}, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}}
	in := &gif.GIF{Config: image.Config{ColorModel: colours, Width: 4, Height: 3}}
	for _, pix := range [][]uint8{{0, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 0, 1, 2, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 0, 1, 2, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 0, 1, 1, 1, 2, 1, 1, 1, 1}} {
		f := image.NewPaletted(image.Rect(0, 0, 4, 3), colours)
		copy(f.Pix, pix)
		in.Image, in.Delay, in.Disposal = append(in.Image, f), append(in.Delay, 4), append(in.Disposal, gif.DisposalNone)
	}
	from, to := filepath.Join(t.TempDir(), "a.gif"), filepath.Join(t.TempDir(), "b.gif")
	w, err := os.Create(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(gif.EncodeAll(w, in), w.Close(), shrink(from, to)); err != nil {
		t.Fatal(err)
	}
	r, err := os.Open(to)
	if err != nil {
		t.Fatal(err)
	}
	out, err := gif.DecodeAll(r)
	if err := errors.Join(err, r.Close()); err != nil {
		t.Fatal(err)
	}
	shown, i := image.NewRGBA(image.Rect(0, 0, 4, 3)), 0
	if len(out.Image) != 3 || out.Delay[1] != 8 {
		t.Fatalf("%d frames, with %v", len(out.Image), out.Delay)
	}
	for k, f := range out.Image {
		for y := f.Rect.Min.Y; y < f.Rect.Max.Y; y++ {
			for x := f.Rect.Min.X; x < f.Rect.Max.X; x++ {
				if c := f.At(x, y); c != (color.RGBA{}) {
					shown.Set(x, y, c)
				}
			}
		}
		for y := range 3 {
			for x := range 4 {
				if got, want := shown.At(x, y), in.Image[i].At(x, y); got != want {
					t.Errorf("frame %d at %d, %d: got %v, want %v", k, x, y, got, want)
				}
			}
		}
		i += out.Delay[k] / 4
	}
}

func TestTheLogoIsOneFileThatCanStandStill(t *testing.T) {
	t.Parallel()
	text := logo()
	for d := xml.NewDecoder(strings.NewReader(text)); ; {
		if _, err := d.Token(); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
	stops := strings.Split(text, "stop-color=")
	if first, last := stops[1][:9], stops[len(stops)-1][:9]; first != last {
		t.Errorf("the colours begin with %s and end with %s, so there is a jump", first, last)
	}
	for _, want := range []string{"prefers-reduced-motion", `width="400" height="180"`} {
		if !strings.Contains(text, want) {
			t.Errorf("there is no %s", want)
		}
	}
	if strings.Contains(text, "<script") || strings.Count(text, "http") != 1 {
		t.Error("it has a script, or loads something")
	}
}
