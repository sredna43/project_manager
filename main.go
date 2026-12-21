package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sredna43/pm/database"
	"sredna43/pm/filesystem"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var style = lipgloss.NewStyle().Margin(1, 2)

type projectsLoadedMsg struct {
	projects []*database.Project
	err      error
}

func loadProjects(r *database.ProjectRepository) tea.Cmd {
	return func() tea.Msg {
		projects, err := r.List(context.Background())
		return projectsLoadedMsg{projects: projects, err: err}
	}
}

const (
	NAME = iota
	DESCRIPTION
	LOCATION
)

func newProjectInputs(configRepository *database.ConfigRepository) []textinput.Model {
	defaultPath, err := configRepository.GetUserConfigPath(context.Background())
	if err != nil {
		defaultPath = ""
	}
	placeholders := []string{"Name", "Description", "Location"}
	inputs := make([]textinput.Model, len(placeholders))
	for i, placeholder := range placeholders {
		input := textinput.New()
		input.Placeholder = placeholder
		input.Prompt = placeholder + ": "
		input.SetWidth(40)
		if i == LOCATION {
			input.SetValue(defaultPath)
		}
		inputs[i] = input
	}
	return inputs
}

const (
	DEFAULT_LOCATION = iota
)

func newConfigInputs(configRepository *database.ConfigRepository) []textinput.Model {
	inputs := []textinput.Model{textinput.New()}
	inputs[DEFAULT_LOCATION].Placeholder = "Default location"
	inputs[DEFAULT_LOCATION].Prompt = "Default location: "
	inputs[DEFAULT_LOCATION].SetWidth(40)
	if defaultPath, err := configRepository.GetUserConfigPath(context.Background()); err == nil {
		inputs[DEFAULT_LOCATION].SetValue(defaultPath)
	}
	return inputs
}

type createProjectMsg struct {
	location string
	err      error
}

type configSavedMsg struct {
	err error
}

type view int

const (
	LIST view = iota
	ADDING
	CONFIG
)

func createProject(path string) tea.Cmd {
	return func() tea.Msg {
		location, err := filesystem.CreateProjectLocation(path)
		return createProjectMsg{location: location, err: err}
	}
}

func saveDefaultLocation(m model) tea.Cmd {
	return func() tea.Msg {
		err := m.configRepository.SetDefaultLocation(context.Background(), m.configInputs[DEFAULT_LOCATION].Value())
		return configSavedMsg{err: err}
	}
}

type model struct {
	list                list.Model
	choice              *database.Project
	projectRepository   *database.ProjectRepository
	configRepository    *database.ConfigRepository
	view                view
	createProjectInputs []textinput.Model
	configInputs        []textinput.Model
	focused             int
	status              string
	createdLocation     string
}

func (m model) Init() tea.Cmd {
	return loadProjects(m.projectRepository)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case projectsLoadedMsg:
		items := make([]list.Item, 0, len(msg.projects))
		for _, project := range msg.projects {
			items = append(items, project)
		}
		m.list = list.New(items, list.NewDefaultDelegate(), 0, 0)
		m.list.AdditionalShortHelpKeys = func() []key.Binding {
			return []key.Binding{
				key.NewBinding(
					key.WithKeys("a"),
					key.WithHelp("a", "create project"),
				),
				key.NewBinding(
					key.WithKeys("c"),
					key.WithHelp("c", "edit config"),
				),
			}
		}
	case createProjectMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not create project location: %v", msg.err)
			return m, nil
		}
		m.createdLocation = msg.location
		return m, tea.Quit
	case configSavedMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not save config: %v", msg.err)
		} else {
			m.status = "Default location saved"
		}
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.view {
		case ADDING:
			switch msg.String() {
			case "esc":
				m.view = LIST
				m.status = ""
				return m, nil
			case "enter":
				if m.focused < len(m.createProjectInputs)-1 {
					m.createProjectInputs[m.focused].Blur()
					m.focused++
					return m, m.createProjectInputs[m.focused].Focus()
				}
				return m, createProject(m.createProjectInputs[LOCATION].Value())
			case "tab", "down":
				if m.focused < len(m.createProjectInputs)-1 {
					m.createProjectInputs[m.focused].Blur()
					m.focused++
					return m, m.createProjectInputs[m.focused].Focus()
				}
				return m, nil
			case "shift+tab", "up":
				if m.focused > 0 {
					m.createProjectInputs[m.focused].Blur()
					m.focused--
					return m, m.createProjectInputs[m.focused].Focus()
				}
			}
			var cmd tea.Cmd
			m.createProjectInputs[m.focused], cmd = m.createProjectInputs[m.focused].Update(msg)
			return m, cmd
		case CONFIG:
			switch msg.String() {
			case "esc":
				m.view = LIST
				m.status = ""
				return m, nil
			case "enter":
				if m.focused < len(m.configInputs)-1 {
					m.configInputs[m.focused].Blur()
					m.focused++
					return m, m.configInputs[m.focused].Focus()
				}
				return m, saveDefaultLocation(m)
			case "tab", "down":
				if m.focused < len(m.configInputs)-1 {
					m.configInputs[m.focused].Blur()
					m.focused++
					return m, m.configInputs[m.focused].Focus()
				}
				return m, nil
			case "shift+tab", "up":
				if m.focused > 0 {
					m.configInputs[m.focused].Blur()
					m.focused--
					return m, m.configInputs[m.focused].Focus()
				}
			}
			var cmd tea.Cmd
			m.configInputs[m.focused], cmd = m.configInputs[m.focused].Update(msg)
			return m, cmd
		default:
			if msg.String() == "q" {
				return m, tea.Quit
			}
			switch msg.String() {
			case "enter":
				i, ok := m.list.SelectedItem().(*database.Project)
				if ok {
					m.choice = i
				}
				return m, tea.Quit
			case "a":
				m.view = ADDING
				m.status = ""
				m.createProjectInputs = newProjectInputs(m.configRepository)
				m.focused = 0
				return m, m.createProjectInputs[0].Focus()
			case "c":
				m.view = CONFIG
				m.status = ""
				m.configInputs = newConfigInputs(m.configRepository)
				m.focused = 0
				return m, m.configInputs[0].Focus()
			}
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	switch m.view {
	case ADDING:
		form := lipgloss.JoinVertical(
			lipgloss.Left,
			"Add project",
			"",
			m.createProjectInputs[NAME].View(),
			m.createProjectInputs[DESCRIPTION].View(),
			m.createProjectInputs[LOCATION].View(),
			"",
			m.status,
			"Enter: next field / submit • Esc: cancel",
		)
		return tea.NewView(style.Render(form))
	case CONFIG:
		inputs := make([]string, len(m.configInputs))
		for i, input := range m.configInputs {
			inputs[i] = input.View()
		}
		form := lipgloss.JoinVertical(
			lipgloss.Left,
			"Config",
			"",
			lipgloss.JoinVertical(lipgloss.Left, inputs...),
			"",
			m.status,
			"Enter: save • Esc: cancel",
		)
		return tea.NewView(style.Render(form))
	default:
		if m.choice != nil {
			return tea.NewView(fmt.Sprintf("Select project %s at path %s", m.choice.Name, m.choice.Location))
		}
		return tea.NewView(style.Render(m.list.View()))
	}
}

func main() {
	dbPath, err := filesystem.GetDataPath()
	if err != nil {
		fmt.Printf("Error finding path to ~/.local/share/ - %v", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		fmt.Printf("Error creating db file: %v", err)
		os.Exit(1)
	}

	db, err := database.Open(dbPath)
	if err != nil {
		fmt.Printf("Error connecting to sqlite db: %v", err)
		os.Exit(1)
	}
	defer db.Close()

	projectRepository := database.NewProjectRepository(db)
	configRepository := database.NewConfigRepository(db)
	p := tea.NewProgram(
		model{projectRepository: projectRepository, configRepository: configRepository},
		tea.WithOutput(os.Stderr),
	)
	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
	if m, ok := finalModel.(model); ok && m.createdLocation != "" {
		fmt.Println(m.createdLocation)
	}
}
