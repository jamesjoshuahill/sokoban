// Package progress remembers solved levels between sessions.
package progress

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const version = 1

// Result is a solution's score.
type Result struct {
	Moves  int `json:"moves"`
	Pushes int `json:"pushes"`
}

func (r Result) beats(other Result) bool {
	return r.Moves < other.Moves || r.Moves == other.Moves && r.Pushes < other.Pushes
}

// Store holds progress in memory and saves it to a file.
type Store struct {
	path string // empty when progress can't be saved
	data data
}

type data struct {
	Version int               `json:"version"`
	Last    string            `json:"last,omitempty"`
	Best    map[string]Result `json:"best"`
}

// DefaultPath returns where progress is kept for the current user.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sokoban", "progress.json"), nil
}

// InMemory returns a store that is never saved.
func InMemory() *Store {
	return &Store{data: data{Version: version, Best: map[string]Result{}}}
}

// Open reads progress from path. The store is always usable: an error explains
// why earlier progress is missing or why this session won't be saved. A file
// that can't be understood is never overwritten.
func Open(path string) (*Store, error) {
	s := InMemory()
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		s.path = path
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("progress won't be saved: %w", err)
	}

	var d data
	if err := json.Unmarshal(raw, &d); err != nil || d.Version < 1 {
		backup := fmt.Sprintf("%s.damaged-%d", path, time.Now().UnixNano())
		if err := os.Rename(path, backup); err != nil {
			return s, fmt.Errorf("progress file is damaged and won't be saved: %w", err)
		}
		s.path = path
		return s, fmt.Errorf("progress file was damaged; kept as %s", filepath.Base(backup))
	}
	if d.Version > version {
		return s, errors.New("progress is from a newer version of sokoban and won't be changed")
	}
	if d.Best == nil {
		d.Best = map[string]Result{}
	}
	s.path, s.data = path, d
	return s, nil
}

// Last returns the ID of the level played most recently, or "".
func (s *Store) Last() string { return s.data.Last }

// SetLast records the level being played.
func (s *Store) SetLast(id string) error {
	if s.data.Last == id {
		return nil
	}
	s.data.Last = id
	return s.save()
}

// Best returns the fewest-moves result for a level, if it has been solved.
func (s *Store) Best(id string) (Result, bool) {
	r, ok := s.data.Best[id]
	return r, ok
}

// Record notes a solution, keeping it only if it is the best so far.
func (s *Store) Record(id string, r Result) error {
	if old, ok := s.data.Best[id]; ok && !r.beats(old) {
		return nil
	}
	s.data.Best[id] = r
	return s.save()
}

// save replaces the file in one step so that a crash can't leave half of it.
func (s *Store) save() (err error) {
	if s.path == "" {
		return nil
	}
	defer func() {
		if err != nil {
			err = fmt.Errorf("couldn't save progress: %w", err)
		}
	}()
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "progress-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails harmlessly once renamed
	_, err = tmp.Write(append(raw, '\n'))
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
