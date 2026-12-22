// Package ui is the terminal interface.
package ui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jamesjoshuahill/sokoban/internal/game"
	"github.com/jamesjoshuahill/sokoban/internal/levels"
	"github.com/jamesjoshuahill/sokoban/internal/progress"
)

type screen uint8

const (
	titleScreen screen = iota
	selectScreen
	playScreen
)

// ref locates a level: indexes into sets and their levels.
type ref struct{ set, level int }

// Model is the whole application.
type Model struct {
	sets     []levels.Set
	progress *progress.Store
	clock    func() time.Time

	width, height int
	palette       palette
	help          help.Model
	showHelp      bool
	screen        screen
	notice        string // one-off message, cleared by the next key
	anim          animator

	menu   int // title screen selection
	cursor ref // level select

	at       ref // level being played
	game     *game.Game
	games    map[ref]*game.Game // unfinished games, to come back to
	facing   game.Dir
	result   string // how the solution compares, once solved
	quitting bool   // q was pressed once
}

// Options configures New.
type Options struct {
	Animate bool
	Notice  string // shown on the title screen
}

// New creates the application, starting at the title screen.
func New(sets []levels.Set, store *progress.Store, o Options) *Model {
	m := &Model{
		sets:     sets,
		progress: store,
		clock:    time.Now,
		notice:   o.Notice,
		games:    map[ref]*game.Game{},
		anim:     animator{enabled: o.Animate},
	}
	m.setDark(true)
	m.at = m.lastPlayed()
	m.cursor = m.at
	return m
}

func (m *Model) setDark(dark bool) {
	m.palette = newPalette(dark)
	m.help = help.New()
	s := help.DefaultStyles(dark)
	s.ShortKey, s.FullKey = m.palette.key, m.palette.key
	s.ShortDesc, s.FullDesc = m.palette.muted, m.palette.muted
	m.help.Styles = s
	m.help.SetWidth(m.width)
}

func (m *Model) lastPlayed() ref {
	for i, set := range m.sets {
		for j, l := range set.Levels {
			if l.ID == m.progress.Last() {
				return ref{i, j}
			}
		}
	}
	return ref{}
}

func (m *Model) level(r ref) levels.Level { return m.sets[r.set].Levels[r.level] }

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, m.openTitle())
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(m.width)
	case tea.BackgroundColorMsg:
		m.setDark(msg.IsDark())
	case frameMsg:
		return m, m.anim.frame(time.Time(msg))
	case tea.KeyPressMsg:
		cmd := m.press(msg)
		return m, tea.Batch(cmd, m.anim.tick())
	}
	return m, nil
}

func (m *Model) press(k tea.KeyPressMsg) tea.Cmd {
	m.notice = ""
	confirmed := m.quitting
	m.quitting = false

	switch {
	case key.Matches(k, keys.kill):
		return tea.Quit
	case key.Matches(k, keys.quit):
		// q sits beside w and a, so don't lose a game to a slip.
		if m.screen == playScreen && !m.showHelp && !confirmed && m.inProgress() {
			m.quitting = true
			m.notice = "Press q again to quit and lose this attempt"
			return nil
		}
		return tea.Quit
	case m.showHelp:
		m.showHelp = false
		return nil
	case key.Matches(k, keys.help):
		m.showHelp = true
		return nil
	}

	switch m.screen {
	case titleScreen:
		return m.pressTitle(k)
	case selectScreen:
		m.pressSelect(k)
	case playScreen:
		m.pressPlay(k)
	}
	return nil
}

func direction(k tea.KeyPressMsg) (game.Dir, bool) {
	switch {
	case key.Matches(k, keys.up):
		return game.Up, true
	case key.Matches(k, keys.down):
		return game.Down, true
	case key.Matches(k, keys.left):
		return game.Left, true
	case key.Matches(k, keys.right):
		return game.Right, true
	}
	return game.Dir{}, false
}

// warn shows an error without interrupting play.
func (m *Model) warn(err error) {
	if err != nil {
		m.notice = err.Error()
	}
}

// View implements tea.Model.
func (m *Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	v.WindowTitle = "Sokoban"
	return v
}

func (m *Model) content() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	var s string
	switch {
	case m.showHelp:
		s = m.viewHelp()
	case m.screen == titleScreen:
		s = m.viewTitle()
	case m.screen == selectScreen:
		s = m.viewSelect()
	default:
		s = m.viewPlay()
	}
	if lipgloss.Width(s) > m.width || lipgloss.Height(s) > m.height {
		s = m.tooSmall(lipgloss.Width(s), lipgloss.Height(s))
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, s)
}

func (m *Model) viewHelp() string {
	return m.stack(
		m.palette.accent.Render("How to play"),
		"",
		m.palette.text.Render("Push every box onto a goal."),
		m.palette.text.Render("You can't pull, and you can only push one at a time."),
		"",
		m.help.FullHelpView([][]key.Binding{
			{keys.up, keys.down, keys.left, keys.right},
			{keys.undo, keys.restart, keys.next, keys.prev},
			{keys.back, keys.help, keys.quit, keys.kill},
		}),
		"",
		m.palette.muted.Render("Press any key to return"),
	)
}

// stack centres lines above one another, cut to the width of the terminal.
// Each is centred alone so that a change in one doesn't shift the others.
func (m *Model) stack(blocks ...string) string {
	for i, b := range blocks {
		lines := strings.Split(b, "\n")
		for j, line := range lines {
			lines[j] = ansi.Truncate(line, m.width, "…")
		}
		blocks[i] = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, strings.Join(lines, "\n"))
	}
	return strings.Join(blocks, "\n")
}
