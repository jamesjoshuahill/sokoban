package game

import "slices"

// Outcome is what a move did.
type Outcome uint8

const (
	Blocked Outcome = iota
	Walked
	Pushed
)

// Step describes the result of a move, with enough detail to animate it.
type Step struct {
	Outcome Outcome
	Dir     Dir
	Box     int // index into Boxes of the pushed box; only set when Pushed
}

type state struct {
	player        Pos
	boxes         []Pos // copied before every change, so states can share it
	moves, pushes int
}

// Game is a level being played.
type Game struct {
	Board *Board

	state
	history []state
}

// New starts a game on b.
func New(b *Board) *Game {
	return &Game{Board: b, state: start(b)}
}

func start(b *Board) state { return state{player: b.player, boxes: b.boxes} }

// Player returns where the player stands.
func (g *Game) Player() Pos { return g.player }

// Boxes returns the box positions. A box keeps its index for the whole game.
// The caller must not modify the slice.
func (g *Game) Boxes() []Pos { return g.boxes }

// Moves returns the number of steps taken, pushes included.
func (g *Game) Moves() int { return g.moves }

// Pushes returns the number of steps that pushed a box.
func (g *Game) Pushes() int { return g.pushes }

// Move steps the player in direction d, pushing a box if one is in the way.
func (g *Game) Move(d Dir) Step {
	to := g.player.Add(d)
	if !g.open(to) {
		return Step{Dir: d}
	}
	step := Step{Outcome: Walked, Dir: d}
	box := slices.Index(g.boxes, to)
	if box >= 0 {
		beyond := to.Add(d)
		if !g.open(beyond) || slices.Contains(g.boxes, beyond) {
			return Step{Dir: d}
		}
		step.Outcome, step.Box = Pushed, box
	}

	g.history = append(g.history, g.state)
	g.player = to
	g.moves++
	if step.Outcome == Pushed {
		g.boxes = slices.Clone(g.boxes)
		g.boxes[box] = to.Add(d)
		g.pushes++
	}
	return step
}

func (g *Game) open(p Pos) bool {
	c := g.Board.At(p)
	return c == Floor || c == Goal
}

// Undo reverts the last move or restart, reporting whether there was one.
func (g *Game) Undo() bool {
	if len(g.history) == 0 {
		return false
	}
	last := len(g.history) - 1
	g.state = g.history[last]
	g.history = g.history[:last]
	return true
}

// Restart returns to the starting position. It can be undone. It reports false
// if the game is already there with nothing to reset.
func (g *Game) Restart() bool {
	if g.moves == 0 {
		return false
	}
	g.history = append(g.history, g.state)
	g.state = start(g.Board)
	return true
}

// Home returns how many boxes are on goals.
func (g *Game) Home() int {
	n := 0
	for _, p := range g.boxes {
		if g.Board.At(p) == Goal {
			n++
		}
	}
	return n
}

// Solved reports whether every box is on a goal.
func (g *Game) Solved() bool { return g.Home() == len(g.boxes) }
