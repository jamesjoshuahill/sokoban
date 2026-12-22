package game

import (
	"slices"
	"strings"
	"testing"
)

func parse(t *testing.T, s string) *Board {
	t.Helper()
	b, err := Parse(strings.Split(strings.Trim(s, "\n"), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestMove(t *testing.T) {
	tests := map[string]struct {
		row     string
		want    Outcome
		playerX int
		boxX    int
	}{
		"walk":               {"#@ $.#", Walked, 2, 3},
		"push":               {"#@$ .#", Pushed, 2, 3},
		"push onto goal":     {"#@$.#", Pushed, 2, 3},
		"push off goal":      {"#@* #", Pushed, 2, 3},
		"wall":               {"# *@#", Blocked, 3, 2},
		"box against wall":   {"#.@$#", Blocked, 2, 3},
		"box against box":    {"#@$$..#", Blocked, 1, 2},
		"walk from a goal":   {"#+ $#", Walked, 2, 3},
		"walk onto the goal": {"#@.$#", Walked, 2, 3},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			edge := strings.Repeat("#", len(tt.row))
			g := New(parse(t, edge+"\n"+tt.row+"\n"+edge))
			step := g.Move(Right)
			if step.Outcome != tt.want || g.Player().X != tt.playerX || g.Boxes()[0].X != tt.boxX {
				t.Errorf("got %v, player %v, boxes %v", step.Outcome, g.Player(), g.Boxes())
			}
			wantMoves, wantPushes := 0, 0
			if tt.want != Blocked {
				wantMoves = 1
			}
			if tt.want == Pushed {
				wantPushes = 1
			}
			if g.Moves() != wantMoves || g.Pushes() != wantPushes {
				t.Errorf("counted %d moves, %d pushes", g.Moves(), g.Pushes())
			}
		})
	}
}

func TestSolveUndoRestart(t *testing.T) {
	b := parse(t, `
######
#@$ .#
######`)
	g := New(b)
	if g.Restart() || g.Undo() {
		t.Error("a new game has nothing to restart or undo")
	}
	g.Move(Right)
	if g.Solved() {
		t.Error("solved too early")
	}
	g.Move(Right)
	if !g.Solved() || g.Home() != 1 || g.Moves() != 2 || g.Pushes() != 2 {
		t.Errorf("want solved in 2 pushes, got %+v", g.state)
	}
	if !g.Restart() || g.Moves() != 0 || g.Player() != (Pos{1, 1}) {
		t.Errorf("restart: got %+v", g.state)
	}
	if !g.Undo() || !g.Solved() || g.Moves() != 2 {
		t.Errorf("undoing the restart: got %+v", g.state)
	}
	g.Undo()
	g.Undo()
	if g.Moves() != 0 || g.Pushes() != 0 || !slices.Equal(g.Boxes(), []Pos{{2, 1}}) {
		t.Errorf("undoing everything: got %+v", g.state)
	}
	if !slices.Equal(b.boxes, []Pos{{2, 1}}) {
		t.Error("playing changed the board")
	}
}

func TestOutsideIsVoid(t *testing.T) {
	b := parse(t, `
  ####
###  #
#@$. #
######`)
	if got := b.At(Pos{0, 0}); got != Void {
		t.Errorf("outside: got %v", got)
	}
	if got := b.At(Pos{3, 1}); got != Floor {
		t.Errorf("inside: got %v", got)
	}
}

func TestParseRejects(t *testing.T) {
	for name, s := range map[string]string{
		"no player":   "#####\n# $.#\n#####",
		"two players": "######\n#@@$.#\n######",
		"no boxes":    "###\n#@#\n###",
		"few goals":   "#####\n#@$ #\n#####",
		"open wall":   "#####\n#@$. \n#####",
		"bad symbol":  "#####\n#@$x#\n#####",
	} {
		if _, err := Parse(strings.Split(s, "\n")); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
