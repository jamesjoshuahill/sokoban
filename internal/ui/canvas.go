package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type glyph struct {
	r rune
	paint
}

// canvas is a grid of terminal cells that sprites are drawn onto.
type canvas struct {
	w, h  int
	cells []glyph
}

func newCanvas(w, h int) *canvas {
	c := &canvas{w: w, h: h, cells: make([]glyph, w*h)}
	for i := range c.cells {
		c.cells[i].r = ' '
	}
	return c
}

func (c *canvas) set(x, y int, r rune, p paint) {
	if x >= 0 && y >= 0 && x < c.w && y < c.h {
		c.cells[y*c.w+x] = glyph{r, p}
	}
}

func (c *canvas) draw(x, y int, sprite []string, p paint) {
	for dy, row := range sprite {
		dx := 0
		for _, r := range row {
			c.set(x+dx, y+dy, r, p)
			dx++
		}
	}
}

// String renders the canvas, styling runs of like cells together.
func (c *canvas) String() string {
	var out, run strings.Builder
	for y := range c.h {
		if y > 0 {
			out.WriteByte('\n')
		}
		row := c.cells[y*c.w : (y+1)*c.w]
		for x, g := range row {
			run.WriteRune(g.r)
			if x+1 < c.w && row[x+1].paint == g.paint {
				continue
			}
			style := lipgloss.NewStyle()
			if g.fg != nil {
				style = style.Foreground(g.fg)
			}
			if g.bg != nil {
				style = style.Background(g.bg)
			}
			out.WriteString(style.Render(run.String()))
			run.Reset()
		}
	}
	return out.String()
}
