package screen

import (
	"bytes"
	"image"
	"image/png"
	"slices"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

// Each icon is a picture exactly in the middle of its button, and the same one as long as the button looks the same.
func TestIconsAreInTheMiddle(t *testing.T) {
	t.Parallel()
	can := core.Abilities{core.Zoom: "", core.Follow: ""}
	for w := 20; w < 70; w++ {
		for _, chosen := range []string{"", "2"} {
			v := View{Picture: picture(asks, works), Can: can, Session: asks.ID, Back: true, Next: true, Chosen: chosen, CellW: 9, CellH: 19}
			f := Draw(v, w, 40)
			var middles []int
			for _, p := range f.Pictures {
				middles = append(middles, 2*p.X+p.W)
				for x := p.X; x < p.X+p.W; x++ {
					if f.Rows[p.Y][x].Text != " " {
						t.Errorf("at %d columns there is %q under an icon", w, f.Rows[p.Y][x].Text)
					}
				}
			}
			for _, b := range f.Taps {
				if b.Bar && b.Y > 35 && !slices.Contains(middles, 2*b.X+b.W) && !slices.Contains(middles, 2*b.X+b.W-1) {
					t.Errorf("at %d columns nothing is in the middle of %q: %v", w, b.Do.Kind, middles)
				}
			}
			if again := Draw(v, w, 40); len(f.Pictures) < 2 || !slices.Equal(again.Pictures, f.Pictures) {
				t.Errorf("at %d columns the icons were drawn again", w)
			}
		}
	}
	if f := Draw(View{Picture: picture(works), Can: can}, 50, 40); len(f.Pictures) != 0 {
		t.Error("a terminal that does not know its pixels gets pictures")
	}
}

func TestIconsAreWhole(t *testing.T) {
	t.Parallel()
	for i, s := range []*sign{signBack, signNext, signHome, signUp, signDown, signFull, signFollow, signIdle, signSend, signType} {
		for _, cells := range []int{2, 3} {
			m := drawn{s, calm, cells, 9, 19}.image()
			p, err := png.Decode(bytes.NewReader(m.PNG))
			if err != nil || p.Bounds() != image.Rect(0, 0, m.W, m.H) {
				t.Fatalf("icon %d: %v, %v", i, p, err)
			}
			full := 0
			for y := range m.H {
				for x := range m.W {
					_, _, _, a := p.At(x, y).RGBA()
					if a == 0xffff {
						full++
					}
					if a > 0 && (x == 0 || y == 0 || x == m.W-1 || y == m.H-1) {
						t.Fatalf("icon %d is cut off at %d, %d", i, x, y)
					}
				}
			}
			if share := float64(full) / float64(min(m.W, m.H)*min(m.W, m.H)); share < 0.08 || share > 0.6 {
				t.Errorf("icon %d fills %.2f of its square", i, share)
			}
		}
	}
}
