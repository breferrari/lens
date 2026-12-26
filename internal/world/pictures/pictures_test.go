package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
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

// Leaving out what did not change must not change a picture, in either kind of file.
func TestASmallerAnimationShowsTheSame(t *testing.T) {
	t.Parallel()
	colours := color.Palette{color.RGBA{}, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}}
	in := &gif.GIF{Config: image.Config{ColorModel: colours, Width: 4, Height: 3}}
	for _, pix := range [][]uint8{{0, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 0, 1, 2, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 0, 1, 2, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 0, 1, 1, 1, 2, 1, 1, 1, 1}} {
		f := image.NewPaletted(image.Rect(0, 0, 4, 3), colours)
		copy(f.Pix, pix)
		in.Image, in.Delay, in.Disposal = append(in.Image, f), append(in.Delay, 4), append(in.Disposal, gif.DisposalNone)
	}
	from := filepath.Join(t.TempDir(), "a.gif")
	w, err := os.Create(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(gif.EncodeAll(w, in), w.Close()); err != nil {
		t.Fatal(err)
	}
	for name, read := range map[string]func(*testing.T, []byte) ([]*image.Paletted, []int){"b.gif": readGIF, "b.png": readPNG} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			to := filepath.Join(t.TempDir(), name)
			if err := shrink(from, to); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(to)
			if err != nil {
				t.Fatal(err)
			}
			frames, delay := read(t, b)
			if len(frames) != 3 || delay[1] != 8 {
				t.Fatalf("%d frames, with %v", len(frames), delay)
			}
			shown, i := image.NewRGBA(image.Rect(0, 0, 4, 3)), 0
			for k, f := range frames {
				for y := f.Rect.Min.Y; y < f.Rect.Max.Y; y++ {
					for x := f.Rect.Min.X; x < f.Rect.Max.X; x++ {
						if c := color.RGBAModel.Convert(f.At(x, y)); c != (color.RGBA{}) {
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
				i += delay[k] / 4
			}
		})
	}
}

func readGIF(t *testing.T, b []byte) ([]*image.Paletted, []int) {
	t.Helper()
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return g.Image, g.Delay
}

// readPNG reads a PNG that moves as a browser does: the first frame is the picture itself and fills it, each frame
// says where it lies and how long it stays, and the pieces are numbered in their order. Go reads only the first.
func readPNG(t *testing.T, b []byte) (frames []*image.Paletted, delay []int) {
	t.Helper()
	const mark = "\x89PNG\r\n\x1a\n"
	if !bytes.HasPrefix(b, []byte(mark)) {
		t.Fatal("this is no PNG")
	}
	var (
		head, colours []byte
		data          [][]byte
		at            []image.Rectangle
		said, next    uint32
	)
	for b = b[len(mark):]; len(b) >= 12; {
		n := binary.BigEndian.Uint32(b)
		kind, d := string(b[4:8]), b[8:8+n]
		piece := b[:12+n]
		b = b[12+n:]
		numbered := func() {
			if got := binary.BigEndian.Uint32(d); got != next {
				t.Errorf("a piece has the number %d, and %d comes next", got, next)
			}
			next++
		}
		switch kind {
		case "IHDR":
			head = d
		case "PLTE", "tRNS":
			colours = append(colours, piece...)
		case "acTL":
			if said = binary.BigEndian.Uint32(d); len(data) > 0 {
				t.Error("it says how many frames there are after the first of them")
			}
		case "fcTL":
			numbered()
			w, h, x, y := int(binary.BigEndian.Uint32(d[4:])), int(binary.BigEndian.Uint32(d[8:])), int(binary.BigEndian.Uint32(d[12:])), int(binary.BigEndian.Uint32(d[16:]))
			if d[24] != 0 || d[25] != 1 {
				t.Errorf("frame %d is cleared by %d and laid by %d, want kept and laid over", len(at), d[24], d[25])
			}
			at, data = append(at, image.Rect(x, y, x+w, y+h)), append(data, nil)
			delay = append(delay, int(binary.BigEndian.Uint16(d[20:]))*100/int(binary.BigEndian.Uint16(d[22:])))
		case "IDAT":
			if len(data) != 1 {
				t.Fatal("the picture itself is not the first frame")
			}
			data[0] = append(data[0], d...)
		case "fdAT":
			numbered()
			data[len(data)-1] = append(data[len(data)-1], d[4:]...)
		}
	}
	if whole := image.Rect(0, 0, int(binary.BigEndian.Uint32(head)), int(binary.BigEndian.Uint32(head[4:]))); len(at) == 0 || at[0] != whole {
		t.Fatalf("the first frame lies at %v, and the picture is %v", at, whole)
	}
	if int(said) != len(at) {
		t.Errorf("it says %d frames and has %d", said, len(at))
	}
	for i, r := range at {
		own := slices.Clone(head)
		binary.BigEndian.PutUint32(own, uint32(r.Dx()))
		binary.BigEndian.PutUint32(own[4:], uint32(r.Dy()))
		one := slices.Concat([]byte(mark), chunk("IHDR", own), colours, chunk("IDAT", data[i]), chunk("IEND", nil))
		img, err := png.Decode(bytes.NewReader(one))
		if err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		p := img.(*image.Paletted)
		p.Rect = p.Rect.Add(r.Min)
		frames = append(frames, p)
	}
	return frames, delay
}

// Apple's reader shows nothing of a GIF with more than this in all its frames, each counted at the size of the picture.
// So Safari showed a broken picture for a recording of 502 frames at 1233 by 921. A PNG that moves has no such end.
func TestSafariShowsEveryRecording(t *testing.T) {
	t.Parallel()
	const most = 250_000_000
	files, err := filepath.Glob("../../../docs/*.gif")
	if err != nil || len(files) == 0 {
		t.Fatalf("there are %d recordings, %v", len(files), err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		g, err := gif.DecodeAll(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if all := len(g.Image) * g.Config.Width * g.Config.Height; all > most {
			t.Errorf("%s has %d frames of %d by %d, which is %d pixels and more than %d. Name it .png", filepath.Base(f), len(g.Image), g.Config.Width, g.Config.Height, all, most)
		}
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
