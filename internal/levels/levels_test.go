package levels

import (
	"testing"

	"github.com/jamesjoshuahill/sokoban/internal/game"
)

func TestLoad(t *testing.T) {
	sets, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"microban": 151, "sasquatch": 50}
	if len(sets) != len(want) {
		t.Fatalf("got %d sets", len(sets))
	}
	for _, set := range sets {
		if len(set.Levels) != want[set.ID] {
			t.Errorf("%s: got %d levels, want %d", set.ID, len(set.Levels), want[set.ID])
		}
		for _, l := range set.Levels {
			if game.New(l.Board).Solved() {
				t.Errorf("%s starts solved", l.ID)
			}
		}
	}
	if got := sets[0].Levels[100]; got.Title != "Lockdown" || got.Number != 101 || got.ID != "microban/101" {
		t.Errorf("got %+v", got)
	}
}
