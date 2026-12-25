package screen

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

func gallery(n int) core.Document {
	d := core.Document{Title: "Pictures", Gallery: true}
	for i := range n {
		d.Items = append(d.Items, core.Item{Title: fmt.Sprintf("picture%d.", i+1), Image: &core.Image{W: 300, H: 200}, Open: file(fmt.Sprint(i + 1))})
	}
	return d
}

func TestAPictureKeepsItsShape(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		w, h, cellW, cellH int
		cols, rows         int
	}{
		"as wide as the pane":    {320, 200, 0, 0, 48, 15},
		"as high as there is":    {200, 400, 0, 0, 31, 31},
		"with other cells":       {320, 200, 10, 10, 48, 30},
		"a line across":          {1600, 1, 0, 0, 48, 1},
		"a line down":            {1, 1600, 0, 0, 1, 31},
		"cells that make no use": {320, 200, -1, 5, 48, 15},
	} {
		m := &core.Image{W: c.w, H: c.h}
		f := Draw(View{Doc: &core.Document{Title: "a", Image: m}, CellW: c.cellW, CellH: c.cellH}, 50, 40)
		if want := (Placed{X: 1 + (48-c.cols)/2, Y: 3, W: c.cols, H: c.rows, Image: m}); len(f.Pictures) < 1 || f.Pictures[0] != want {
			t.Errorf("%s: got %+v, want %+v", name, f.Pictures, want)
		}
	}
}

func TestAGalleryScrollsByRowsOfPictures(t *testing.T) {
	t.Parallel()
	d := gallery(21)
	f := Draw(View{Doc: &d}, 50, 40)
	has(t, f, "picture1.", "picture8.")
	if l := content(f); len(l) != 8 || l[3].Do != openFile(file("4")) || len(f.Pictures) != 8 || f.Step != 7 || f.Up || !f.Down {
		t.Errorf("step %d, up %v, down %v, %d entries, %d pictures", f.Step, f.Up, f.Down, len(l), len(f.Pictures))
	}
	seen := map[Action]bool{}
	for y := range 90 {
		f := Draw(View{Doc: &d, Scroll: y}, 50, 40)
		if len(content(f)) != len(f.Pictures) || len(f.Pictures) < 7 {
			t.Fatalf("at %d there are %d entries and %d pictures", y, len(content(f)), len(f.Pictures))
		}
		for _, a := range content(f) {
			seen[a.Do] = true
		}
	}
	if len(seen) != 21 {
		t.Errorf("%d can be reached, want 21", len(seen))
	}
	if f := Draw(View{Doc: &d, Scroll: 1000}, 50, 40); f.Down || !f.Up || !strings.Contains(f.String(), "picture21.") {
		t.Errorf("at the end, down %v:\n%s", f.Down, f)
	}
	if n := len(Draw(View{Doc: &d}, 104, 44).Pictures); n != 9 {
		t.Errorf("%d in a wide pane, want 9", n)
	}
}

func TestAPictureThatIsMissingSaysWhyInItsPlace(t *testing.T) {
	t.Parallel()
	d := gallery(2)
	d.Items[1].Image, d.Items[1].Sub = nil, "magick is not installed"
	f := Draw(View{Doc: &d}, 50, 40)
	has(t, f, "magick is not", "installed", "picture2.")
	if len(f.Pictures) != 1 || len(content(f)) != 2 {
		t.Errorf("%d pictures and %d entries", len(f.Pictures), len(content(f)))
	}
}

// Whatever the size of the pane, a picture covers no text and no button.
func TestPicturesStayInTheirPlace(t *testing.T) {
	t.Parallel()
	g, one := gallery(9), core.Document{Title: "a", Image: &core.Image{W: 100, H: 300}}
	g.Items[2].Image = &core.Image{W: 1, H: 1600}
	g.Items[4].Image, g.Items[4].Sub = nil, strings.Repeat("長い ", 40)
	for w := 2; w < 130; w += 3 {
		for h := range 50 {
			for _, d := range []*core.Document{&g, &one} {
				f := Draw(View{Doc: d, Scroll: h}, w, h)
				for i, p := range f.Pictures {
					if p.W < 1 || p.H < 1 || p.X < 1 || p.X+p.W > w-1 || p.Y < bodyTop || p.Y+p.H > h-barHeight(h)-1 {
						t.Fatalf("at %d×%d one is at %+v", w, h, p)
					}
					for y := p.Y; y < p.Y+p.H; y++ {
						for x := p.X; x < p.X+p.W; x++ {
							if f.Rows[y][x].Text != " " {
								t.Fatalf("at %d×%d there is %q under %+v", w, h, f.Rows[y][x].Text, p)
							}
						}
					}
					for _, q := range f.Pictures[:i] {
						if p.X < q.X+q.W && q.X < p.X+p.W && p.Y < q.Y+q.H && q.Y < p.Y+p.H {
							t.Fatalf("at %d×%d two lie on each other: %+v, %+v", w, h, p, q)
						}
					}
				}
				for y, r := range f.Rows {
					n := 0
					for _, c := range r {
						n += Width(c.Text)
					}
					if n != w {
						t.Fatalf("at %d×%d row %d is %d wide", w, h, y, n)
					}
				}
				if w == 50 && h >= 12 && len(f.Pictures) == 0 {
					t.Errorf("at %d×%d there is no picture:\n%s", w, h, f)
				}
			}
		}
	}
}

func TestHomeHasAButtonForThePictures(t *testing.T) {
	t.Parallel()
	open := Action{Kind: OpenRef, Ref: core.Ref{Kind: core.RefPictures}}
	button := func(v View) bool {
		for _, a := range content(Draw(v, 50, 60)) {
			if a.Do == open {
				return true
			}
		}
		return false
	}
	v := View{Picture: picture(works), Earlier: []Earlier{{Page: 7, Title: "cart.ts"}}}
	if button(v) {
		t.Error("there is one before the folder was looked into")
	}
	v.Picture.Pictures.Set(9, nil, now)
	has(t, Draw(v, 50, 60), " MORE ", "· 9 pictures ", " OPENED EARLIER ", "· cart.ts ")
	v.Picture.Pictures.Set(1, nil, now)
	if has(t, Draw(v, 50, 60), "· 1 picture "); !button(v) {
		t.Error("there is no button")
	}
	v.Picture.Pictures.Set(0, nil, now)
	if button(v) {
		t.Error("there is one for no pictures")
	}
}

// Invariant 8: a folder that could not be read is not shown as empty.
func TestInvariant8HomeSaysThatThePicturesCouldNotBeRead(t *testing.T) {
	t.Parallel()
	v := View{Picture: picture(works)}
	v.Picture.Pictures.Set(0, errors.New("permission denied"), now)
	has(t, Draw(v, 50, 60), "Pictures not read: permission denied")
	v.Picture.Pictures.Set(9, nil, now)
	v.Picture.Pictures.Set(0, errors.New("the disk does not answer"), now)
	has(t, Draw(v, 50, 60), "Pictures not read since 10:00: the disk does\n", "  not answer\n", "9 pictures")
}
