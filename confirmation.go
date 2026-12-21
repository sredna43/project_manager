package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type confirmation struct {
	prompt    string
	detail    string
	onConfirm func(*model) tea.Cmd
	onCancel  func(*model) tea.Cmd
}

func (c *confirmation) Update(m *model, key string) tea.Cmd {
	switch key {
	case "y", "shift+y":
		if c.onConfirm != nil {
			return c.onConfirm(m)
		}
	case "n", "shift+n", "esc":
		if c.onCancel != nil {
			return c.onCancel(m)
		}
	}
	return nil
}

func (c confirmation) View() string {
	lines := []string{c.prompt}
	if c.detail != "" {
		lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(c.detail))
	}
	lines = append(lines, "", "[Y]es / [N]o • Esc: cancel")
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
