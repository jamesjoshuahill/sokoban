package ui

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/jamesjoshuahill/sokoban/internal/game"
	"github.com/jamesjoshuahill/sokoban/internal/levels"
	"github.com/jamesjoshuahill/sokoban/internal/progress"
)

// solution solves Microban 1.
const solution = "dlurrrdLullddrUluRuulDrddrruLdlUU"

func newModel(t *testing.T, store *progress.Store, animate bool) *Model {
	t.Helper()
	sets, err := levels.Load()
	if err != nil {
		t.Fatal(err)
	}
	m := New(sets, store, Options{Animate: animate})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

func press(m *Model, names ...string) tea.Cmd {
	special := map[string]rune{
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab,
	}
	var cmd tea.Cmd
	for _, name := range names {
		k := tea.KeyPressMsg{Text: name, Code: rune(name[0])}
		if code, ok := special[name]; ok {
			k = tea.KeyPressMsg{Code: code}
		}
		_, cmd = m.Update(k)
	}
	return cmd
}

func walk(route string) []string {
	names := map[rune]string{'u': "up", 'd': "down", 'l': "left", 'r': "right"}
	var out []string
	for _, r := range strings.ToLower(route) {
		out = append(out, names[r])
	}
	return out
}

func screenText(m *Model) string { return ansi.Strip(m.content()) }

func wantText(t *testing.T, m *Model, want ...string) {
	t.Helper()
	got := screenText(m)
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("screen lacks %q:\n%s", w, got)
		}
	}
}

func TestEveryLevelFitsAStandardTerminal(t *testing.T) {
	t.Parallel()
	m := newModel(t, progress.InMemory(), false)
	for s, set := range m.sets {
		for l := range set.Levels {
			for name, open := range map[string]func(){
				"play":   func() { m.play(ref{s, l}) },
				"select": func() { m.at = ref{s, l}; m.openSelect() },
			} {
				open()
				got := screenText(m)
				if lipgloss.Width(got) != 80 || lipgloss.Height(got) != 24 {
					t.Errorf("%s %s: %d×%d", name, set.Levels[l].ID, lipgloss.Width(got), lipgloss.Height(got))
				}
				if strings.Contains(got, "bigger") || strings.Contains(got, "…") || !strings.Contains(got, "quit") {
					t.Errorf("%s %s doesn't fit:\n%s", name, set.Levels[l].ID, got)
				}
			}
		}
	}
}

func TestAnyTerminalSize(t *testing.T) {
	t.Parallel()
	for w := 1; w < 130; w += 3 {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			t.Parallel()
			m := newModel(t, progress.InMemory(), true)
			m.play(ref{1, 0})
			for h := 1; h < 50; h += 3 {
				m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				for _, s := range []screen{titleScreen, selectScreen, playScreen} {
					m.screen = s
					if got := screenText(m); lipgloss.Width(got) > w || lipgloss.Height(got) > h {
						t.Fatalf("screen %d overflows %d×%d: %d×%d", s, w, h, lipgloss.Width(got), lipgloss.Height(got))
					}
				}
			}
		})
	}
}

func TestFitPicksLargestTiles(t *testing.T) {
	t.Parallel()
	b, err := game.Parse([]string{"#####", "#@$.#", "#####"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ w, h, want int }{
		{30, 9, 6}, {29, 9, 4}, {30, 8, 4}, {20, 6, 4}, {19, 6, 2}, {10, 3, 2}, {9, 3, 0},
	} {
		if got, _ := fit(b, tt.w, tt.h); got.w != tt.want {
			t.Errorf("%d×%d: got width %d, want %d", tt.w, tt.h, got.w, tt.want)
		}
	}
}

func TestSpritesMatchTheirTiles(t *testing.T) {
	t.Parallel()
	for _, ts := range tilesets {
		sprites := [][]string{ts.goal, ts.box}
		for _, d := range []game.Dir{game.Up, game.Down, game.Left, game.Right} {
			sprites = append(sprites, ts.player(d, false, false))
		}
		for _, pose := range ts.dance {
			if len(pose) > ts.h {
				t.Errorf("pose is taller than %d: %q", ts.h, pose)
			}
			for _, row := range pose {
				if lipgloss.Width(row) != ts.w {
					t.Errorf("pose isn't %d wide: %q", ts.w, row)
				}
			}
		}
		for _, s := range sprites {
			got := strings.Join(s, "\n")
			if lipgloss.Width(got) != ts.w || lipgloss.Height(got) != ts.h {
				t.Errorf("sprite isn't %d×%d:\n%s", ts.w, ts.h, got)
			}
		}
	}
}

func TestSolveAndContinue(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "progress.json")
	store, err := progress.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(t, store, false)
	wantText(t, m, "Start playing", "David W. Skinner")
	press(m, "enter")
	press(m, walk(solution)...)
	wantText(t, m, "Microban 1 solved", "33 moves", "First time!")

	press(m, "up", "u") // stray keys don't disturb the result
	wantText(t, m, "Microban 1 solved")
	press(m, "enter")
	wantText(t, m, "Microban 2", "Moves 0")

	store, err = progress.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m = newModel(t, store, false)
	wantText(t, m, "Continue Microban 2")
	press(m, "enter", "p")
	wantText(t, m, "Best 33/")
	press(m, "esc")
	wantText(t, m, "Microban 1/151", "1✓", "Best: 33 moves")
}

func TestUnfinishedGamesAreKept(t *testing.T) {
	t.Parallel()
	m := newModel(t, progress.InMemory(), false)
	press(m, "enter", "right", "right")
	wantText(t, m, "Moves 2")
	press(m, "n", "p")
	wantText(t, m, "Moves 2")
	press(m, "r")
	wantText(t, m, "Moves 0", "u to undo")
	press(m, "u")
	wantText(t, m, "Moves 2")
	press(m, "esc", "enter")
	wantText(t, m, "Moves 2")
}

func TestQuitConfirmsOnlyMidGame(t *testing.T) {
	t.Parallel()
	quits := func(cmd tea.Cmd) bool {
		if cmd == nil {
			return false
		}
		_, ok := cmd().(tea.QuitMsg)
		return ok
	}
	m := newModel(t, progress.InMemory(), false)
	press(m, "enter")
	if !quits(press(m, "q")) {
		t.Error("should quit an untouched level at once")
	}
	if quits(press(m, "right", "q")) {
		t.Error("should ask first")
	}
	wantText(t, m, "Press q again")
	if quits(press(m, "left", "q")) {
		t.Error("another key should cancel quitting")
	}
	if !quits(press(m, "q")) {
		t.Error("should quit the second time")
	}
}

func TestLevelsContinueBetweenSets(t *testing.T) {
	t.Parallel()
	m := newModel(t, progress.InMemory(), false)
	m.play(ref{0, 0})
	press(m, "p")
	wantText(t, m, "first level")
	m.play(ref{0, 150})
	press(m, "n")
	wantText(t, m, "Sasquatch 1")
	press(m, "p")
	wantText(t, m, "Microban 151")
	m.play(ref{1, 49})
	press(m, "n")
	wantText(t, m, "last level")
}

func TestAnimationNeverDelaysPlay(t *testing.T) {
	t.Parallel()
	m := newModel(t, progress.InMemory(), true)
	now := time.Unix(1000, 0)
	m.clock = func() time.Time { return now }
	press(m, "enter")

	press(m, "right")
	big := tilesets[0]
	if dx, _ := m.anim.offset(big); dx != -big.w {
		t.Errorf("a slide starts a whole square back, got %d", dx)
	}
	if m.anim.tick() != nil {
		t.Error("only one frame should be scheduled at a time")
	}
	press(m, "right") // before the first slide ends
	if m.game.Moves() != 2 {
		t.Errorf("got %d moves", m.game.Moves())
	}
	if cmd := m.anim.frame(frameMsg{now.Add(time.Second), m.anim.id}); cmd != nil {
		t.Error("frames should stop once nothing moves")
	}
	if dx, dy := m.anim.offset(big); dx != 0 || dy != 0 {
		t.Errorf("still offset by %d,%d", dx, dy)
	}
}

func TestProgram(t *testing.T) {
	t.Parallel()
	m := newModel(t, progress.InMemory(), true)
	tm := teatest.NewTestModel(t, m, teatest.WithInitialTermSize(80, 24))
	seen := func(want string) {
		t.Helper()
		teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
			return bytes.Contains(b, []byte(want))
		}, teatest.WithDuration(5*time.Second))
	}
	seen("Start playing")
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	for _, name := range walk(solution) {
		code := map[string]rune{"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight}[name]
		tm.Send(tea.KeyPressMsg{Code: code})
	}
	seen("First time!")
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	tm.Send(tea.KeyPressMsg{Code: 'q', Text: "q"})
	tm.WaitFinished(t, teatest.WithFinalTimeout(5*time.Second))
	if _, err := io.ReadAll(tm.Output()); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(m.at); got != "{0 1}" {
		t.Errorf("ended on level %s", got)
	}
}

func TestLevelListStaysPut(t *testing.T) {
	t.Parallel()
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 140, Height: 50}, {Width: 50, Height: 40}} {
		m := newModel(t, progress.InMemory(), false)
		m.Update(size)
		m.openSelect()
		tabsRow := func() int {
			before, _, _ := strings.Cut(screenText(m), "Microban 0/")
			return strings.Count(before, "\n")
		}
		want := tabsRow()
		for s, set := range m.sets {
			for l := range set.Levels {
				m.cursor = ref{s, l}
				if got := tabsRow(); got != want {
					t.Errorf("%d×%d: %s moves the list from row %d to %d", size.Width, size.Height, set.Levels[l].ID, want, got)
				}
			}
		}
	}
}

func TestDanceFollowsCelebration(t *testing.T) {
	t.Parallel()
	m := newModel(t, progress.InMemory(), true)
	now := time.Unix(1000, 0)
	m.clock = func() time.Time { return now }
	press(m, "enter")
	press(m, walk(solution)...)

	at := func(d time.Duration) tea.Cmd {
		m.anim.running = false
		return m.anim.frame(frameMsg{now.Add(d), m.anim.id})
	}
	at(300 * time.Millisecond)
	if _, dancing := m.anim.beat(); dancing || m.anim.glow(1) == 0 {
		t.Error("the boxes should finish glowing before the dance")
	}
	var poses []string
	for i := range 4 {
		if at(time.Second+time.Duration(i)*beatTime) == nil {
			t.Fatal("the dance stopped")
		}
		if m.anim.glow(0) != 0 || m.anim.glow(1) != 0 {
			t.Error("the boxes still glow during the dance")
		}
		poses = append(poses, screenText(m))
	}
	if poses[0] == poses[1] || poses[0] == poses[2] || poses[1] != poses[3] {
		t.Error("the player should sway one way, crouch, sway the other way and crouch")
	}

	dropped := frameMsg{now.Add(2 * time.Second), m.anim.id}
	press(m, "enter", "right")
	started := m.anim.now
	m.Update(dropped)
	if _, dancing := m.anim.beat(); dancing || m.anim.now != started || !m.anim.running {
		t.Error("the next level should start with nothing left of the dance")
	}
}
