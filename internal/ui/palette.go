package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// paint is a pair of colours; nil leaves the terminal's own.
type paint struct{ fg, bg color.Color }

type palette struct {
	floor, wall, wallFront, goal paint
	box, home, player            paint
	text, muted, accent, success lipgloss.Style
	key                          lipgloss.Style
}

func newPalette(dark bool) palette {
	pick := lipgloss.LightDark(dark)
	c := func(light, dark string) color.Color {
		return pick(lipgloss.Color(light), lipgloss.Color(dark))
	}
	fg := func(light, dark string) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(c(light, dark))
	}
	floor := c("#EFE9DD", "#242830")
	return palette{
		floor:     paint{bg: floor},
		wall:      paint{fg: c("#8794AD", "#5B6B8C")},
		wallFront: paint{fg: c("#66728C", "#3D4A66")},
		goal:      paint{c("#C2397A", "#E97FAE"), floor},
		box:       paint{c("#5C3A17", "#4A2D10"), c("#DDA15E", "#CC9150")},
		home:      paint{c("#1D5C33", "#1A4A2A"), c("#6CC788", "#58B874")},
		player:    paint{c("#0B2A36", "#0B2A36"), c("#5CC8EA", "#5CC8EA")},
		text:      fg("#2B2F38", "#E6E6E6"),
		muted:     fg("#6B7280", "#8A93A6"),
		accent:    fg("#A8620F", "#F0B95B").Bold(true),
		success:   fg("#23783F", "#6FD08C").Bold(true),
		key:       fg("#2B2F38", "#C9D1E0").Bold(true),
	}
}
