// Package levels provides the built-in level sets.
package levels

import (
	"bufio"
	_ "embed"
	"fmt"
	"strings"

	"github.com/jamesjoshuahill/sokoban/internal/game"
)

// The levels are as published by their author, less four that he adapted from
// other games. See CREDITS.md.
var (
	//go:embed data/microban.txt
	microban string
	//go:embed data/sasquatch.txt
	sasquatch string
)

// Set is a named collection of levels.
type Set struct {
	ID, Name, Author, Blurb string
	Levels                  []Level
}

// Level is one puzzle.
type Level struct {
	ID     string // stable key for saved progress, such as "microban/12"
	Number int    // position in the set, from 1
	Title  string // often empty
	Board  *game.Board
}

// Load parses the built-in sets, easiest first.
func Load() ([]Set, error) {
	sets := []Set{
		{ID: "microban", Name: "Microban", Author: "David W. Skinner", Blurb: "small and gentle"},
		{ID: "sasquatch", Name: "Sasquatch", Author: "David W. Skinner", Blurb: "a serious challenge"},
	}
	for i, text := range []string{microban, sasquatch} {
		levels, err := parse(sets[i].ID, text)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", sets[i].Name, err)
		}
		sets[i].Levels = levels
	}
	return sets, nil
}

// parse reads levels separated by header lines of the form: ; 12 'Title'
func parse(setID, text string) ([]Level, error) {
	var (
		levels []Level
		title  string
		rows   []string
	)
	finish := func() error {
		if len(rows) == 0 {
			return nil
		}
		n := len(levels) + 1
		board, err := game.Parse(rows)
		if err != nil {
			return fmt.Errorf("level %d: %w", n, err)
		}
		levels = append(levels, Level{ID: fmt.Sprintf("%s/%d", setID, n), Number: n, Title: title, Board: board})
		title, rows = "", nil
		return nil
	}

	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), " \r")
		switch {
		case strings.HasPrefix(line, ";"):
			if err := finish(); err != nil {
				return nil, err
			}
			_, quoted, _ := strings.Cut(line, "'")
			title = strings.TrimSuffix(quoted, "'")
		case line != "":
			rows = append(rows, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	err := finish()
	return levels, err
}
