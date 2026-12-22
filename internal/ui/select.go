package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamesjoshuahill/sokoban/internal/game"
)

const (
	levelWidth   = 5  // cells for each level number
	previewWidth = 30 // the widest level
	previewGap   = 3
	previewInfo  = 5 // rows of text above the preview
	selectChrome = 5 // rows around the list: tabs, blank, blank, notice, keys
)

func (m *Model) openSelect() {
	m.screen = selectScreen
	m.cursor = m.at
	m.anim.reset()
}

func (m *Model) showsPreview() bool {
	return m.width >= previewWidth+previewGap+5*levelWidth
}

func (m *Model) columns() int {
	w := m.width
	if m.showsPreview() {
		w -= previewWidth + previewGap
	}
	return max(1, min(10, w/levelWidth))
}

func (m *Model) pressSelect(k tea.KeyPressMsg) {
	if d, ok := direction(k); ok {
		next := m.cursor.level + d.X + d.Y*m.columns()
		if next >= 0 && next < len(m.sets[m.cursor.set].Levels) {
			m.cursor.level = next
		}
		return
	}
	switch {
	case key.Matches(k, keys.tab):
		// With two sets, forwards and backwards are the same.
		m.cursor = ref{set: (m.cursor.set + 1) % len(m.sets)}
		if m.cursor.set == m.at.set {
			m.cursor = m.at
		}
	case key.Matches(k, keys.enter):
		m.play(m.cursor)
	case key.Matches(k, keys.back):
		m.openTitle()
	}
}

func (m *Model) viewSelect() string {
	tabs := make([]string, len(m.sets))
	for i, set := range m.sets {
		solved := 0
		for _, l := range set.Levels {
			if _, ok := m.progress.Best(l.ID); ok {
				solved++
			}
		}
		label := fmt.Sprintf("%s %d/%d", set.Name, solved, len(set.Levels))
		if i == m.cursor.set {
			tabs[i] = m.palette.accent.Underline(true).Render(label)
		} else {
			tabs[i] = m.palette.muted.Render(label)
		}
	}

	rows := m.listHeight()
	body := m.viewLevels(rows)
	if m.showsPreview() {
		gap := strings.Repeat(" ", previewGap)
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, gap, m.viewSelected(rows))
	}
	body = lipgloss.NewStyle().Height(rows).Render(body)
	return m.stack(
		strings.Join(tabs, "    "),
		"",
		body,
		"",
		m.palette.accent.Render(m.notice),
		m.help.ShortHelpView([]key.Binding{keys.choose, keys.tab, keys.enter, keys.back, keys.help, keys.quit}),
	)
}

// listHeight is the rows given to the level list and preview. It is the same for
// every level and set, so that nothing shifts as the selection moves.
func (m *Model) listHeight() int {
	rows, cols := 0, m.columns()
	for _, set := range m.sets {
		rows = max(rows, (len(set.Levels)+cols-1)/cols)
		if m.showsPreview() {
			for _, l := range set.Levels {
				rows = max(rows, previewInfo+(l.Board.Height+1)/2)
			}
		}
	}
	return max(1, min(rows, m.height-selectChrome))
}

// viewLevels lists the level numbers, scrolled to keep the cursor in view.
func (m *Model) viewLevels(height int) string {
	set, cols := m.sets[m.cursor.set], m.columns()
	total := (len(set.Levels) + cols - 1) / cols
	first := max(0, min(m.cursor.level/cols-height/2, total-height))

	var lines []string
	for row := first; row < min(total, first+height); row++ {
		var line strings.Builder
		for i := row * cols; i < min((row+1)*cols, len(set.Levels)); i++ {
			marker, tick, style := " ", " ", m.palette.text
			if _, ok := m.progress.Best(set.Levels[i].ID); ok {
				tick, style = "✓", m.palette.success
			}
			if i == m.cursor.level {
				marker, style = "›", m.palette.accent.Reverse(true)
			}
			line.WriteString(style.Render(fmt.Sprintf("%s%3d%s", marker, i+1, tick)))
		}
		lines = append(lines, line.String())
	}
	return lipgloss.NewStyle().Width(cols * levelWidth).Render(strings.Join(lines, "\n"))
}

func (m *Model) viewSelected(height int) string {
	l := m.level(m.cursor)
	best := m.palette.muted.Render("Not solved yet")
	if r, ok := m.progress.Best(l.ID); ok {
		best = m.palette.success.Render(fmt.Sprintf("Best: %s, %s", count(r.Moves, "move"), count(r.Pushes, "push")))
	}
	info := m.palette.muted.Render(count(len(game.New(l.Board).Boxes()), "box"))
	set := m.sets[m.cursor.set]
	lines := []string{
		m.palette.accent.Render(fmt.Sprintf("%s %d", set.Name, l.Number)),
		m.palette.text.Render(l.Title),
		info,
		best,
		"",
		drawPreview(l.Board, m.palette),
	}
	if l.Title == "" {
		lines[1] = m.palette.muted.Render(set.Blurb)
	}
	return lipgloss.NewStyle().Width(previewWidth).MaxHeight(height).Render(strings.Join(lines, "\n"))
}

func count(n int, noun string) string {
	if n != 1 {
		if strings.HasSuffix(noun, "sh") || strings.HasSuffix(noun, "x") {
			noun += "e"
		}
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}
