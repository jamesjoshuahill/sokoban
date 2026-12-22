package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const logo = "SOKOBAN"

func (m *Model) openTitle() tea.Cmd {
	m.screen = titleScreen
	m.anim.reset()
	m.anim.startWave(m.clock(), len(logo))
	return m.anim.tick()
}

func (m *Model) menuItems() []string {
	start := "Start playing"
	if r := m.lastPlayed(); m.progress.Last() != "" {
		start = fmt.Sprintf("Continue %s %d", m.sets[r.set].Name, m.level(r).Number)
	}
	return []string{start, "Choose a level", "How to play", "Quit"}
}

func (m *Model) pressTitle(k tea.KeyPressMsg) tea.Cmd {
	count := len(m.menuItems())
	switch {
	case key.Matches(k, keys.up):
		m.menu = (m.menu + count - 1) % count
	case key.Matches(k, keys.down):
		m.menu = (m.menu + 1) % count
	case key.Matches(k, keys.enter):
		switch m.menu {
		case 0:
			m.play(m.lastPlayed())
		case 1:
			m.openSelect()
		case 2:
			m.showHelp = true
		case 3:
			return tea.Quit
		}
	}
	return nil
}

func (m *Model) viewTitle() string {
	items := m.menuItems()
	for i, item := range items {
		if i == m.menu {
			items[i] = m.palette.accent.Render("› " + item)
		} else {
			items[i] = m.palette.text.Render("  " + item)
		}
	}
	return m.stack(
		m.viewLogo(),
		"",
		m.palette.muted.Render("Push every box home"),
		"",
		lipgloss.JoinVertical(lipgloss.Left, items...),
		"",
		m.palette.muted.Render("Levels by David W. Skinner"),
		m.palette.accent.Render(m.notice),
	)
}

// viewLogo spells the name in boxes, which arrive home one by one.
func (m *Model) viewLogo() string {
	const boxWidth, gap = 7, 1
	if m.width < len(logo)*(boxWidth+gap) {
		return m.palette.accent.Render(strings.Join(strings.Split(logo, ""), " "))
	}
	c := newCanvas(len(logo)*(boxWidth+gap)-gap, 3)
	for i, letter := range logo {
		colours := m.palette.box
		if m.anim.waveReached(i) {
			colours = m.palette.home
		}
		c.draw(i*(boxWidth+gap), 0, []string{
			"╔═════╗",
			"║  " + string(letter) + "  ║",
			"╚═════╝",
		}, glow(colours, m.anim.glow(i)))
	}
	return c.String()
}
