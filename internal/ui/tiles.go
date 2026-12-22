package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/jamesjoshuahill/sokoban/internal/game"
)

// tileset draws squares at one size. Walls, goals, boxes and the player differ in
// shape as well as colour; a box on a goal differs from other boxes by colour alone.
type tileset struct {
	w, h      int
	goal, box []string
	dance     [][]string // one pose a beat; short poses crouch
}

// tilesets are ordered from largest to smallest.
var tilesets = []tileset{
	{
		w: 6, h: 3,
		goal: []string{"╭╌╌╌╌╮", "╎    ╎", "╰╌╌╌╌╯"},
		box:  []string{"╭────╮", "│    │", "╰────╯"},
		dance: [][]string{
			{"╭^^──╮", "╲    ╲", "╰────╯"},
			{"╭─^^─╮", "╰────╯"},
			{"╭──^^╮", "╱    ╱", "╰────╯"},
			{"╭─^^─╮", "╰────╯"},
		},
	},
	{
		w: 4, h: 2,
		goal: []string{"╭╌╌╮", "╰╌╌╯"},
		box:  []string{"╭──╮", "╰──╯"},
		dance: [][]string{
			{"^^─╮", "╰──╯"},
			{"(^^)"},
			{"╭─^^", "╰──╯"},
			{"(^^)"},
		},
	},
	{
		w: 2, h: 1,
		goal: []string{"<>"},
		box:  []string{"()"},
		dance: [][]string{
			{"^-"},
			{"^^"},
			{"-^"},
			{"^^"},
		},
	},
}

var smallest = tilesets[len(tilesets)-1]

// fit returns the largest tiles that show the whole board in w by h cells.
func fit(b *game.Board, w, h int) (tileset, bool) {
	for _, t := range tilesets {
		if b.Width*t.w <= w && b.Height*t.h <= h {
			return t, true
		}
	}
	return tileset{}, false
}

// player draws the player's face, looking the way it last moved.
func (t tileset) player(facing game.Dir, onGoal, happy bool) []string {
	eyes := "oo"
	switch {
	case happy:
		eyes = "^^"
	case onGoal:
		eyes = "OO"
	case facing == game.Up:
		eyes = "°°"
	}
	switch t.w {
	case 6:
		look := "─" + eyes + "─"
		if facing == game.Left {
			look = eyes + "──"
		} else if facing == game.Right {
			look = "──" + eyes
		}
		return []string{"╭" + look + "╮", "│    │", "╰────╯"}
	case 4:
		return []string{"╭" + eyes + "╮", "╰──╯"}
	default:
		return []string{eyes}
	}
}

// drawBoard renders the game as it looks at this point in any animation.
func drawBoard(g *game.Game, t tileset, p palette, a *animator, facing game.Dir) string {
	b := g.Board
	c := newCanvas(b.Width*t.w, b.Height*t.h)
	for y := range b.Height {
		for x := range b.Width {
			drawCell(c, b, game.Pos{X: x, Y: y}, t, p)
		}
	}

	dx, dy := a.offset(t)
	for i, pos := range g.Boxes() {
		x, y := pos.X*t.w, pos.Y*t.h
		if a.step.Outcome == game.Pushed && a.step.Box == i {
			x, y = x+dx, y+dy
		}
		colours := p.box
		if b.At(pos) == game.Goal {
			colours = p.home
		}
		c.draw(x, y, t.box, glow(colours, a.glow(i)))
	}

	pos := g.Player()
	face := t.player(facing, b.At(pos) == game.Goal, g.Solved())
	if beat, ok := a.beat(); ok {
		face = t.dance[beat%len(t.dance)]
	}
	feet := (pos.Y+1)*t.h + dy
	c.draw(pos.X*t.w+dx, feet-len(face), face, p.player)
	return c.String()
}

func drawCell(c *canvas, b *game.Board, pos game.Pos, t tileset, p palette) {
	x, y := pos.X*t.w, pos.Y*t.h
	switch b.At(pos) {
	case game.Wall:
		for dy := range t.h {
			colours := p.wall
			// Walls show a darker front face above open floor.
			if t.h > 1 && dy == t.h-1 && b.At(pos.Add(game.Down)) != game.Wall {
				colours = p.wallFront
			}
			c.draw(x, y+dy, []string{strings.Repeat("█", t.w)}, colours)
		}
	case game.Floor:
		for dy := range t.h {
			c.draw(x, y+dy, []string{strings.Repeat(" ", t.w)}, p.floor)
		}
	case game.Goal:
		c.draw(x, y, t.goal, p.goal)
	}
}

func glow(p paint, amount float64) paint {
	if amount > 0 {
		p.bg = lipgloss.Lighten(p.bg, 0.35*amount)
	}
	return p
}

// drawPreview renders a level with two squares to each terminal cell.
func drawPreview(b *game.Board, p palette) string {
	g := game.New(b)
	at := map[game.Pos]color.Color{g.Player(): p.player.bg}
	for _, pos := range g.Boxes() {
		at[pos] = p.box.bg
		if b.At(pos) == game.Goal {
			at[pos] = p.home.bg
		}
	}
	colour := func(pos game.Pos) color.Color {
		if c, ok := at[pos]; ok {
			return c
		}
		switch b.At(pos) {
		case game.Wall:
			return p.wall.fg
		case game.Goal:
			return p.goal.fg
		}
		return nil
	}

	c := newCanvas(b.Width, (b.Height+1)/2)
	for y := 0; y < b.Height; y += 2 {
		for x := range b.Width {
			top, bottom := colour(game.Pos{X: x, Y: y}), colour(game.Pos{X: x, Y: y + 1})
			switch {
			case top != nil && top == bottom:
				c.set(x, y/2, '█', paint{fg: top})
			case top != nil:
				c.set(x, y/2, '▀', paint{top, bottom})
			case bottom != nil:
				c.set(x, y/2, '▄', paint{fg: bottom})
			}
		}
	}
	return c.String()
}
