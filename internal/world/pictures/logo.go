package main

import (
	"fmt"
	"strings"

	"github.com/breferrari/lens/internal/screen"
)

// logo is the name as Lens draws it, with its colours on their way through the letters at the same pace. It is one file
// with no script, because GitHub shows it as a picture. Who asks for less motion gets it standing still.
func logo() string {
	const size, edge = 20, 40 // of a part of a letter, and around them all
	const beats = 120         // until the colours are where they were
	var letters, colours strings.Builder
	wide := len([]rune(screen.Name[0]))
	for y, l := range screen.Name {
		for x, c := range []rune(l) {
			top, tall := y*2*size, 2*size
			switch c {
			case ' ':
				continue
			case '▀':
				tall = size
			case '▄':
				top, tall = top+size, size
			}
			fmt.Fprintf(&letters, "M%d %dh%dv%dh-%dz", edge+x*size, edge+top, size, tall, size)
		}
	}
	const steps = 24 // beats of 5 are 2 colours of the ring
	for i := range steps + 1 {
		c := screen.NameColour(0, (steps-i)*beats/steps)
		fmt.Fprintf(&colours, "\n      <stop offset=\"%.4g\" stop-color=\"#%02x%02x%02x\"/>", float64(i)/steps, c.R, c.G, c.B)
	}
	width, height, ring := 2*edge+wide*size, 2*edge+(2*len(screen.Name)-1)*size, 2*wide*size
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %[1]d %[2]d" width="%[1]d" height="%[2]d" role="img" aria-label="Lens">
  <style>
    .flow { animation: flow %[3]gs linear infinite }
    @keyframes flow { to { transform: translateX(%[4]dpx) } }
    @media (prefers-reduced-motion: reduce) { .flow { animation: none } }
  </style>
  <defs>
    <linearGradient id="ring" gradientUnits="userSpaceOnUse" x1="%[5]d" x2="%[6]d" y1="0" y2="0" spreadMethod="repeat">%[7]s
    </linearGradient>
    <clipPath id="name"><path d="%[8]s"/></clipPath>
  </defs>
  <rect width="100%%" height="100%%" rx="14" fill="%[9]s"/>
  <g clip-path="url(#name)"><rect class="flow" x="-%[4]d" width="%[10]d" height="100%%" fill="url(#ring)"/></g>
</svg>
`, width, height, float64(beats)/screen.Beats, ring, edge, edge+ring, colours.String(), letters.String(), paneColour, ring+width)
}
