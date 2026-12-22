// Package game implements the rules of Sokoban, independent of any interface.
package game

import (
	"errors"
	"fmt"
)

// Pos is a square on the board. Y grows downwards.
type Pos struct{ X, Y int }

// Add returns the square one step from p in direction d.
func (p Pos) Add(d Dir) Pos { return Pos{p.X + d.X, p.Y + d.Y} }

// Dir is a unit step.
type Dir Pos

var (
	Up    = Dir{0, -1}
	Down  = Dir{0, 1}
	Left  = Dir{-1, 0}
	Right = Dir{1, 0}
)

// Cell is the fixed part of a square: everything except boxes and the player.
type Cell uint8

const (
	Void Cell = iota // outside the walls
	Wall
	Floor
	Goal
)

// Board is the immutable starting layout of a level.
type Board struct {
	Width, Height int

	cells  []Cell
	player Pos
	boxes  []Pos
}

// At returns the cell at p; squares off the board are Void.
func (b *Board) At(p Pos) Cell {
	if p.X < 0 || p.Y < 0 || p.X >= b.Width || p.Y >= b.Height {
		return Void
	}
	return b.cells[p.Y*b.Width+p.X]
}

// Parse reads a board in the standard XSB notation:
//
//	#  wall    $  box     *  box on goal
//	.  goal    @  player  +  player on goal
//
// It rejects boards that could not be played: without exactly one player, with
// unequal numbers of boxes and goals, or with a gap in the walls.
func Parse(rows []string) (*Board, error) {
	b := &Board{Height: len(rows)}
	for _, row := range rows {
		b.Width = max(b.Width, len(row))
	}
	b.cells = make([]Cell, b.Width*b.Height)

	players, goals := 0, 0
	for y, row := range rows {
		for x := range len(row) {
			p, cell := Pos{x, y}, Floor
			switch row[x] {
			case '#':
				cell = Wall
			case ' ', '-', '_':
			case '.':
				cell = Goal
			case '$':
				b.boxes = append(b.boxes, p)
			case '*':
				cell = Goal
				b.boxes = append(b.boxes, p)
			case '@':
				b.player = p
				players++
			case '+':
				cell = Goal
				b.player = p
				players++
			default:
				return nil, fmt.Errorf("unknown character %q at column %d, row %d", row[x], x+1, y+1)
			}
			if cell == Goal {
				goals++
			}
			b.cells[y*b.Width+x] = cell
		}
	}

	switch {
	case players != 1:
		return nil, fmt.Errorf("want 1 player, found %d", players)
	case len(b.boxes) == 0:
		return nil, errors.New("no boxes")
	case len(b.boxes) != goals:
		return nil, fmt.Errorf("found %d boxes but %d goals", len(b.boxes), goals)
	}
	return b, b.clearOutside()
}

// clearOutside turns floor the player could never reach into Void, so that
// blank space around the walls isn't drawn as floor. Unreachable goals and
// boxes are decoration in some levels and are kept.
func (b *Board) clearOutside() error {
	inside := make([]bool, len(b.cells))
	queue := []Pos{b.player}
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if b.At(p) == Void {
			return errors.New("walls do not enclose the player")
		}
		i := p.Y*b.Width + p.X
		if inside[i] || b.cells[i] == Wall {
			continue
		}
		inside[i] = true
		for _, d := range []Dir{Up, Down, Left, Right} {
			queue = append(queue, p.Add(d))
		}
	}
	boxed := map[Pos]bool{}
	for _, p := range b.boxes {
		boxed[p] = true
	}
	for i, cell := range b.cells {
		if cell == Floor && !inside[i] && !boxed[Pos{i % b.Width, i / b.Width}] {
			b.cells[i] = Void
		}
	}
	return nil
}
