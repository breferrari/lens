package screen

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"github.com/breferrari/lens/internal/core"
)

// sign is the icon over a name in a narrow pane. One column cannot stand in the middle of a name with an even number of
// letters, so it is a small picture as wide as it needs to be. Where the terminal draws none it is two characters, or three
// for a name with an odd number of letters.
type sign struct {
	pair  string
	shape func(x, y float64) float64 // how far a point is from it, or below 0 inside. It fills a square from 8 to 56
}

var (
	signBack    = &sign{"◄─", stroke(7, 40, 14, 22, 32, 40, 50)}
	signNext    = &sign{"─►", stroke(7, 24, 14, 42, 32, 24, 50)}
	signHome    = &sign{"▟▙", either(stroke(5.6, 12, 31.5, 32, 12.5, 52, 31.5), stroke(6, 17, 28, 17, 52, 47, 52, 47, 28))}
	signZoom    = &sign{"◤◢", either(stroke(6, 36, 12, 52, 12, 52, 28), stroke(6, 52, 12, 36, 28), stroke(6, 28, 52, 12, 52, 12, 36), stroke(6, 12, 52, 28, 36))}
	signRestore = &sign{"◢ ◤", either(stroke(6, 36, 12, 36, 28, 52, 28), stroke(6, 52, 12, 36, 28), stroke(6, 28, 52, 28, 36, 12, 36), stroke(6, 12, 52, 28, 36))}
	signFollow  = &sign{"◖◗", func(x, y float64) float64 { return math.Hypot(x-32, y-32) - 14.5 }}
	signIdle    = &sign{"()", func(x, y float64) float64 { return math.Abs(math.Hypot(x-32, y-32)-15) - 3 }}
	signSend    = &sign{"─➤", filled(13, 12, 54, 32, 13, 52, 23, 32)}
	signType    = &sign{"✎_", either(stroke(10, 20, 38, 44, 14), stroke(5, 12, 52.5, 52, 52.5))}
)

type drawn struct {
	of          *sign
	colour      Color
	cells, w, h int // columns it fills, and the size of one cell in pixels
}

// signs keeps what was drawn: the terminal knows a picture again only if it is the same one.
var signs = struct {
	sync.Mutex
	list map[drawn]*core.Image
}{list: map[drawn]*core.Image{}}

func (d drawn) image() *core.Image {
	signs.Lock()
	defer signs.Unlock()
	m := signs.list[d]
	if m == nil {
		if len(signs.list) > 200 { // the size of a cell changed many times
			clear(signs.list)
		}
		m = d.draw()
		signs.list[d] = m
	}
	return m
}

func (d drawn) draw() *core.Image {
	const fine = 4 // a terminal may count in points, of which a sharp screen has several pixels
	w, h := d.cells*min(d.w, 64)*fine, min(d.h, 128)*fine
	c := d.colour
	pixels, unit := image.NewNRGBA(image.Rect(0, 0, w, h)), 48/float64(min(w, h))
	for y := range h {
		for x := range w {
			far := d.of.shape(32+(float64(x)+0.5-float64(w)/2)*unit, 32+(float64(y)+0.5-float64(h)/2)*unit)
			pixels.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, uint8(255 * max(0, min(1, 0.5-far/unit)))})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, pixels); err != nil {
		return &core.Image{} // it cannot fail in memory
	}
	return &core.Image{PNG: b.Bytes(), W: w, H: h}
}

// stroke is a line of some width through the points.
func stroke(width float64, at ...float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		far := math.Inf(1)
		for i := 0; i+3 < len(at); i += 2 {
			far = min(far, beside(x, y, at[i], at[i+1], at[i+2], at[i+3]))
		}
		return far - width/2
	}
}

// filled is the area between the points.
func filled(at ...float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		far, inside := math.Inf(1), false
		for i, j := 0, len(at)-2; i < len(at); i, j = i+2, i {
			ax, ay, bx, by := at[i], at[i+1], at[j], at[j+1]
			far = min(far, beside(x, y, ax, ay, bx, by))
			if (ay > y) != (by > y) && x < (bx-ax)*(y-ay)/(by-ay)+ax {
				inside = !inside
			}
		}
		if inside {
			return -far
		}
		return far
	}
}

func either(all ...func(x, y float64) float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		far := math.Inf(1)
		for _, one := range all {
			far = min(far, one(x, y))
		}
		return far
	}
}

// beside is how far a point is from the line between a and b.
func beside(x, y, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := max(0, min(1, ((x-ax)*dx+(y-ay)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(x-ax-t*dx, y-ay-t*dy)
}
