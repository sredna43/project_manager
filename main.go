package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sredna43/pm/db"
	"sredna43/pm/fs"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var style = lipgloss.NewStyle().Margin(1, 2)

type projectsLoadedMsg struct {
	projects []*db.Project
	err      error
}

func loadProjects(r db.ProjectRepository) tea.Cmd {
	return func() tea.Msg {
		projects, err := r.List(context.Background())
		return projectsLoadedMsg{projects: projects, err: err}
	}
}

func newProjectInputs() []textinput.Model {
	placeholders := []string{"Name", "Location", "Description"}
	inputs := make([]textinput.Model, len(placeholders))
	for i, placeholder := range placeholders {
		input := textinput.New()
		input.Placeholder = placeholder
		input.Prompt = placeholder + ": "
		input.SetWidth(40)
		inputs[i] = input
	}
	return inputs
}

type model struct {
	list       list.Model
	choice     *db.Project
	repository db.ProjectRepository
	adding     bool
	inputs     []textinput.Model
	focused    int
}

func (m model) Init() tea.Cmd {
	return loadProjects(m.repository)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case projectsLoadedMsg:
		items := make([]list.Item, 0, len(msg.projects))
		for _, project := range msg.projects {
			items = append(items, project)
		}
		m.list = list.New(items, list.NewDefaultDelegate(), 0, 0)
	case tea.KeyPressMsg:
		if m.adding {
			switch msg.String() {
			case "esc":
				m.adding = false
				return m, nil
			case "enter":
				if m.focused < len(m.inputs)-1 {
					m.inputs[m.focused].Blur()
					m.focused++
					return m, m.inputs[m.focused].Focus()
				}
				return m, nil
			}
			var cmd tea.Cmd
			m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			i, ok := m.list.SelectedItem().(*db.Project)
			if ok {
				m.choice = i
			}
			return m, tea.Quit
		case "i", "a":
			m.adding = true
			m.inputs = newProjectInputs()
			m.focused = 0
			return m, m.inputs[0].Focus()
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	if m.adding {
		form := fmt.Sprintf(
			"Add project\n\n%s\n%s\n%s\n\nEnter: next field / submit • Esc: cancel",
			m.inputs[0].View(),
			m.inputs[1].View(),
			m.inputs[2].View(),
		)
		return tea.NewView(style.Render(form))
	}
	if m.choice != nil {
		return tea.NewView(fmt.Sprintf("Select project %s at path %s", m.choice.Name, m.choice.Location))
	}
	return tea.NewView(style.Render(m.list.View()))
}

func main() {
	dbPath, err := fs.GetDataPath()
	if err != nil {
		fmt.Printf("Error finding path to ~/.local/share/ - %v", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		fmt.Printf("Error creating db file: %v", err)
		os.Exit(1)
	}

	repository, err := db.NewProjectRepository(dbPath)
	if err != nil {
		fmt.Printf("Error connecting to sqlite db: %v", err)
		os.Exit(1)
	}
	defer repository.Close()

	p := tea.NewProgram(model{repository: *repository})
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
