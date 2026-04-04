package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Quit    key.Binding
	Left    key.Binding
	Right   key.Binding
	Tab     key.Binding
	Filter  key.Binding
	Hourly  key.Binding
	Weekly  key.Binding
}

var keys = keyMap{
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Left:   key.NewBinding(key.WithKeys("left"), key.WithHelp("←", "prev day")),
	Right:  key.NewBinding(key.WithKeys("right"), key.WithHelp("→", "next day")),
	Tab:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next section")),
	Filter: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Hourly: key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "hourly view")),
	Weekly: key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "weekly view")),
}
