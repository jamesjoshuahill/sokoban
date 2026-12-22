package ui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamesjoshuahill/sokoban/internal/game"
	"github.com/jamesjoshuahill/sokoban/internal/progress"
)

// playChrome is the rows around the board: two above, two below and a blank
// line between each and the board.
const playChrome = 6

// play opens a level, picking up an unfinished game where it was left.
func (m *Model) play(r ref) {
	g, ok := m.games[r]
	if !ok {
		g = game.New(m.level(r).Board)
		m.games[r] = g
	}
	m.screen, m.at, m.game = playScreen, r, g
	m.facing, m.result = game.Down, ""
	m.anim.reset()
	m.warn(m.progress.SetLast(m.level(r).ID))
}

func (m *Model) inProgress() bool { return m.game.Moves() > 0 && !m.game.Solved() }

// neighbour returns the level delta places away, continuing between sets.
func (m *Model) neighbour(delta int) (ref, bool) {
	r := ref{m.at.set, m.at.level + delta}
	switch {
	case r.level < 0 && r.set > 0:
		r.set--
		r.level = len(m.sets[r.set].Levels) - 1
	case r.level >= len(m.sets[r.set].Levels) && r.set+1 < len(m.sets):
		r = ref{set: r.set + 1}
	}
	return r, r.level >= 0 && r.level < len(m.sets[r.set].Levels)
}

func (m *Model) pressPlay(k tea.KeyPressMsg) {
	solved := m.game.Solved()
	switch {
	case key.Matches(k, keys.back):
		m.openSelect()
	case key.Matches(k, keys.next), solved && key.Matches(k, keys.enter):
		if r, ok := m.neighbour(1); ok {
			m.play(r)
		} else {
			m.notice = "That was the last level"
		}
	case key.Matches(k, keys.prev):
		if r, ok := m.neighbour(-1); ok {
			m.play(r)
		} else {
			m.notice = "This is the first level"
		}
	case solved:
		if key.Matches(k, keys.replay) {
			m.play(m.at)
		}
	case key.Matches(k, keys.undo):
		if !m.game.Undo() {
			m.notice = "Nothing to undo"
		}
		m.anim.reset()
	case key.Matches(k, keys.restart):
		if m.game.Restart() {
			m.notice = "Restarted; u to undo"
		}
		m.anim.reset()
	default:
		if d, ok := direction(k); ok {
			m.move(d)
		}
	}
}

func (m *Model) move(d game.Dir) {
	step := m.game.Move(d)
	m.facing = d
	landed := step.Outcome == game.Pushed && m.game.Board.At(m.game.Boxes()[step.Box]) == game.Goal
	now := m.clock()
	m.anim.move(now, step, landed)
	if m.game.Solved() {
		m.anim.celebrate(now, len(m.game.Boxes()))
		m.finish()
	}
}

// finish records a solution. The next level becomes the one to continue from.
func (m *Model) finish() {
	delete(m.games, m.at)
	id := m.level(m.at).ID
	score := progress.Result{Moves: m.game.Moves(), Pushes: m.game.Pushes()}
	old, had := m.progress.Best(id)
	m.warn(m.progress.Record(id, score))
	best, _ := m.progress.Best(id)
	switch {
	case !had:
		m.result = "First time!"
	case best != old:
		m.result = fmt.Sprintf("New best! It was %s, %s", count(old.Moves, "move"), count(old.Pushes, "push"))
	case score == old:
		m.result = "Matches your best"
	default:
		m.result = fmt.Sprintf("Your best is %s, %s", count(old.Moves, "move"), count(old.Pushes, "push"))
	}
	if r, ok := m.neighbour(1); ok {
		m.warn(m.progress.SetLast(m.level(r).ID))
	}
}

func (m *Model) viewPlay() string {
	b := m.game.Board
	tiles, ok := fit(b, m.width, m.height-playChrome)
	if !ok {
		return m.tooSmall(b.Width*smallest.w, b.Height*smallest.h+playChrome)
	}

	l := m.level(m.at)
	name := m.palette.accent.Render(fmt.Sprintf("%s %d", m.sets[m.at.set].Name, l.Number))
	if l.Title != "" {
		name += m.palette.muted.Render("  " + l.Title)
	}
	stats := m.palette.text.Render(fmt.Sprintf("Moves %-4d  Pushes %-4d  Home %d/%d",
		m.game.Moves(), m.game.Pushes(), m.game.Home(), len(m.game.Boxes())))
	if best, ok := m.progress.Best(l.ID); ok {
		stats += m.palette.muted.Render(fmt.Sprintf("  Best %d/%d", best.Moves, best.Pushes))
	}
	message := m.palette.accent.Render(m.notice)
	bindings := []key.Binding{keys.move, keys.undo, keys.restart, keys.levels, keys.back, keys.help, keys.quit}

	if m.game.Solved() {
		name = m.palette.success.Render(fmt.Sprintf("★ %s %d solved ★", m.sets[m.at.set].Name, l.Number))
		stats = m.palette.text.Render(fmt.Sprintf("%s, %s", count(m.game.Moves(), "move"), count(m.game.Pushes(), "push")))
		if m.notice == "" {
			message = m.palette.success.Render(m.result)
		}
		next := keys.enter
		next.SetHelp("enter", "next level")
		levels := keys.back
		levels.SetHelp("esc", "choose a level")
		bindings = []key.Binding{next, keys.replay, levels, keys.quit}
	}

	return m.stack(
		name,
		stats,
		"",
		drawBoard(m.game, tiles, m.palette, &m.anim, m.facing),
		"",
		message,
		m.help.ShortHelpView(bindings),
	)
}

func (m *Model) tooSmall(w, h int) string {
	s := lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(fmt.Sprintf(
		"Please make the terminal bigger.\nNeeds %d×%d, now %d×%d.", max(w, m.width), max(h, m.height), m.width, m.height))
	return lipgloss.NewStyle().MaxHeight(m.height).MaxWidth(m.width).Render(s)
}
