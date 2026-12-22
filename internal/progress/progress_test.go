package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestKeepsBestBetweenSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "progress.json")
	s := open(t, path)
	check(t, s.SetLast("a/2"))
	check(t, s.Record("a/1", Result{Moves: 30, Pushes: 9}))
	check(t, s.Record("a/1", Result{Moves: 40, Pushes: 1}))
	check(t, s.Record("a/1", Result{Moves: 30, Pushes: 8}))

	s = open(t, path)
	if got, ok := s.Best("a/1"); !ok || got != (Result{30, 8}) {
		t.Errorf("best: got %v %v", got, ok)
	}
	if _, ok := s.Best("a/2"); ok {
		t.Error("a/2 was never solved")
	}
	if s.Last() != "a/2" {
		t.Errorf("last: got %q", s.Last())
	}
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 1 {
		t.Errorf("temporary files left behind: %v", files)
	}
}

func TestDamagedFileIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	check(t, os.WriteFile(path, []byte("{oops"), 0o600))
	s, err := Open(path)
	if err == nil {
		t.Error("want a warning")
	}
	check(t, s.Record("a/1", Result{Moves: 1}))
	backups, _ := filepath.Glob(path + ".damaged-*")
	if len(backups) != 1 {
		t.Fatalf("got backups %v", backups)
	}
	if raw, _ := os.ReadFile(backups[0]); string(raw) != "{oops" {
		t.Errorf("backup changed: %q", raw)
	}
	open(t, path)
}

func TestNewerFileIsUntouched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	const newer = `{"version": 99}`
	check(t, os.WriteFile(path, []byte(newer), 0o600))
	s, err := Open(path)
	if err == nil {
		t.Error("want a warning")
	}
	check(t, s.Record("a/1", Result{Moves: 1}))
	if raw, _ := os.ReadFile(path); string(raw) != newer {
		t.Errorf("file changed: %s", raw)
	}
}

func TestFailedSaveIsReportedAndRemembered(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	s := open(t, filepath.Join(blocker, "progress.json"))
	check(t, os.WriteFile(blocker, nil, 0o600)) // the folder can't be created now
	if err := s.Record("a/1", Result{Moves: 5}); err == nil {
		t.Error("want an error")
	}
	if _, ok := s.Best("a/1"); !ok {
		t.Error("the result should last for the session")
	}
}
