package reference

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
)

// Every picture has a size of its own, so that a saved screen says which one it shows. None is larger than 480
// pixels, or the prototype would make it smaller.
var pictures = []struct {
	name   string
	w, h   int
	colour color.RGBA
}{
	{"01 Morning", 320, 200, color.RGBA{250, 179, 135, 255}}, {"02 Noon", 300, 200, color.RGBA{249, 226, 175, 255}},
	{"03 Evening", 200, 300, color.RGBA{203, 166, 247, 255}}, {"04 Night", 240, 240, color.RGBA{30, 30, 80, 255}},
	{"05 Sea", 400, 150, color.RGBA{116, 199, 236, 255}}, {"06 Forest", 310, 210, color.RGBA{166, 227, 161, 255}},
	{"07 Desert", 330, 220, color.RGBA{230, 200, 140, 255}}, {"08 Snow", 340, 230, color.RGBA{240, 240, 250, 255}},
	{"09 Rain", 350, 240, color.RGBA{100, 110, 130, 255}},
}

// Album is the folder of invented pictures in the saved screens: each PNG, by its name.
func Album() map[string]string {
	out := map[string]string{}
	for _, p := range pictures {
		m := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
		draw.Draw(m, m.Bounds(), image.NewUniform(p.colour), image.Point{}, draw.Src)
		var b strings.Builder
		if err := png.Encode(&b, m); err != nil {
			panic(err) // nothing outside this program decides it
		}
		out[p.name+".png"] = b.String()
	}
	return out
}
