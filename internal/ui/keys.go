package ui

import "charm.land/bubbles/v2/key"

func bind(keys []string, label, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(label, desc))
}

var keys = struct {
	up, down, left, right                key.Binding
	undo, restart, next, prev, back      key.Binding
	enter, replay, tab, help, quit, kill key.Binding

	// Labels for groups of keys; never matched.
	move, choose, levels key.Binding
}{
	up:    bind([]string{"up", "w", "W", "k", "K"}, "↑ w k", "up"),
	down:  bind([]string{"down", "s", "S", "j", "J"}, "↓ s j", "down"),
	left:  bind([]string{"left", "a", "A", "h", "H"}, "← a h", "left"),
	right: bind([]string{"right", "d", "D", "l", "L"}, "→ d l", "right"),

	undo:    bind([]string{"u", "U", "backspace"}, "u", "undo"),
	restart: bind([]string{"r", "R"}, "r", "restart"),
	next:    bind([]string{"n", "N"}, "n", "next level"),
	prev:    bind([]string{"p", "P"}, "p", "previous level"),
	back:    bind([]string{"esc"}, "esc", "back"),

	enter:  bind([]string{"enter", "space"}, "enter", "select"),
	replay: bind([]string{"r", "R"}, "r", "replay"),
	tab:    bind([]string{"tab", "shift+tab"}, "tab", "switch set"),
	help:   bind([]string{"?"}, "?", "help"),
	quit:   bind([]string{"q", "Q"}, "q", "quit"),
	kill:   bind([]string{"ctrl+c"}, "ctrl+c", "quit now"),

	move:   bind([]string{""}, "↑↓←→", "move"),
	choose: bind([]string{""}, "↑↓←→", "choose"),
	levels: bind([]string{""}, "n/p", "level"),
}
