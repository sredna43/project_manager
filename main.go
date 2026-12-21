package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sredna43/pm/database"
	"sredna43/pm/filesystem"
	"strings"

	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var style = lipgloss.NewStyle().Margin(1, 2)
var successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
var primaryStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))
var warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))

type projectsLoadedMsg struct {
	projects []*database.Project
	err      error
}

type projectListItem struct {
	*database.Project
}

func (i *projectListItem) Description() string {
	if i.Exists {
		return i.Desc
	}

	warning := warningStyle.Render("Project not found on system.")
	if i.Desc == "" {
		return warning
	}
	return warning + " " + i.Desc
}

func loadProjects(r *database.ProjectRepository) tea.Cmd {
	return func() tea.Msg {
		projects, err := r.List(context.Background())
		if err != nil {
			return projectsLoadedMsg{err: err}
		}

		var checkErr error
		for _, project := range projects {
			exists, err := filesystem.PathExistsOnSystem(project.Location)
			project.Exists = exists || err != nil
			if err != nil && checkErr == nil {
				checkErr = fmt.Errorf("check project %q: %w", project.Name, err)
			}
		}
		return projectsLoadedMsg{projects: projects, err: checkErr}
	}
}

const (
	NAME = iota
	DESCRIPTION
	LOCATION
)

const (
	SMALL  = 40
	MEDIUM = 70
	LARGE  = 100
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
		input.SetWidth(SMALL)
		if i == LOCATION {
			input.SetWidth(LARGE)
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
	inputs[DEFAULT_LOCATION].SetWidth(LARGE)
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

type projectRecordDeletedMsg struct {
	project *database.Project
	err     error
}

type existingProjectAddedMsg struct {
	project  *database.Project
	location string
	err      error
}

type projectRecordUpdatedMsg struct {
	project *database.Project
	err     error
}

func deleteProjectRecord(m *model, project *database.Project) tea.Cmd {
	return func() tea.Msg {
		deletedProject, err := m.projectRepository.DeleteProjectRecord(context.Background(), project)
		return projectRecordDeletedMsg{project: deletedProject, err: err}
	}
}

func updateProjectRecord(m *model, project *database.Project) tea.Cmd {
	return func() tea.Msg {
		updatedProject, err := m.projectRepository.UpdateProject(context.Background(), project)
		return projectRecordUpdatedMsg{project: updatedProject, err: err}
	}
}

func addExistingProject(m *model, location string) tea.Cmd {
	return func() tea.Msg {
		project, err := m.projectRepository.CreateProject(context.Background(), &database.Project{
			Location: location,
			Name:     filepath.Base(location),
		})
		return existingProjectAddedMsg{project: project, location: location, err: err}
	}
}

type view int

const (
	LIST view = iota
	ADDING
	EDITING
	CONFIG
	BROWSING
	CONFIRMING
)

func createProject(m *model) tea.Cmd {
	return func() tea.Msg {
		location, err := filesystem.CreateProjectLocation(m.createProjectInputs[LOCATION].Value())
		if err != nil {
			return createProjectMsg{err: err}
		}

		project := &database.Project{
			Location: location,
			Name:     m.createProjectInputs[NAME].Value(),
			Desc:     m.createProjectInputs[DESCRIPTION].Value(),
		}
		_, err = m.projectRepository.CreateProject(context.Background(), project)
		return createProjectMsg{location: location, err: err}
	}
}

func submitProjectForm(m *model) tea.Cmd {
	if m.view == EDITING {
		project := &database.Project{
			ID:       m.editingProject.ID,
			Location: m.createProjectInputs[LOCATION].Value(),
			Name:     m.createProjectInputs[NAME].Value(),
			Desc:     m.createProjectInputs[DESCRIPTION].Value(),
		}
		m.view = LIST
		return updateProjectRecord(m, project)
	}
	return createProject(m)
}

func saveDefaultLocation(m model) tea.Cmd {
	return func() tea.Msg {
		err := m.configRepository.SetDefaultLocation(context.Background(), m.configInputs[DEFAULT_LOCATION].Value())
		return configSavedMsg{err: err}
	}
}

type model struct {
	list                list.Model
	filepicker          filepicker.Model
	listReady           bool
	choice              *database.Project
	editingProject      *database.Project
	projectRepository   *database.ProjectRepository
	configRepository    *database.ConfigRepository
	view                view
	createProjectInputs []textinput.Model
	configInputs        []textinput.Model
	confirmation        *confirmation
	focused             int
	status              string
	statusAfterLoad     string
	createdLocation     string
	existingLocation    string
	editingAddedProject bool
	projectBaseLocation string
	windowWidth         int
	windowHeight        int
}

func (m *model) resizeList() {
	if !m.listReady || m.windowWidth <= 0 || m.windowHeight <= 0 {
		return
	}

	width := m.windowWidth - 4 // Account for the horizontal margins in style.
	height := m.windowHeight - 2
	if m.status != "" {
		height--
	}
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	m.list.SetSize(width, height)
}

func (m *model) resizeFilepicker() {
	if m.windowHeight <= 0 {
		return
	}

	height := m.windowHeight - 8 // Leave room for the title, path, help, and margins.
	if m.status != "" {
		height--
	}
	if height < 1 {
		height = 1
	}
	m.filepicker.SetHeight(height)
}

func (m model) Init() tea.Cmd {
	return loadProjects(m.projectRepository)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		m.resizeList()
		if m.view == BROWSING {
			m.resizeFilepicker()
			m.filepicker, _ = m.filepicker.Update(msg)
		}
		return m, nil
	case projectsLoadedMsg:
		items := make([]list.Item, 0, len(msg.projects))
		for _, project := range msg.projects {
			items = append(items, &projectListItem{Project: project})
		}
		m.list = list.New(items, list.NewDefaultDelegate(), 0, 0)
		m.list.Title = "Projects"
		m.listReady = true
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not check project paths: %v", msg.err)
		} else {
			m.status = m.statusAfterLoad
		}
		m.statusAfterLoad = ""
		m.resizeList()
		m.list.AdditionalShortHelpKeys = func() []key.Binding {
			return []key.Binding{
				key.NewBinding(
					key.WithKeys("n"),
					key.WithHelp("n", "create project"),
				),
				key.NewBinding(
					key.WithKeys("c"),
					key.WithHelp("c", "edit config"),
				),
				key.NewBinding(
					key.WithKeys("a"),
					key.WithHelp("a", "add existing project"),
				),
				key.NewBinding(
					key.WithKeys("d"),
					key.WithHelp("d", "delete project record"),
				),
				key.NewBinding(
					key.WithKeys("e"),
					key.WithHelp("e", "edit project"),
				),
			}
		}
		return m, nil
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
			m.status = successStyle.Render("Config saved.")
		}
		return m, nil
	case projectRecordDeletedMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not remove project record: %v", msg.err)
			return m, nil
		}
		m.statusAfterLoad = successStyle.Render(fmt.Sprintf("Removed %q from the project list; system files were not changed.", msg.project.Name))
		return m, loadProjects(m.projectRepository)
	case existingProjectAddedMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not add project: %v", msg.err)
			return m, nil
		}
		m.existingLocation = msg.location
		m.editingAddedProject = true
		m.editingProject = msg.project
		m.createProjectInputs = newProjectInputs(m.configRepository)
		m.createProjectInputs[NAME].SetValue(msg.project.Name)
		m.createProjectInputs[DESCRIPTION].SetValue(msg.project.Desc)
		m.createProjectInputs[LOCATION].SetValue(msg.project.Location)
		m.focused = 0
		m.status = ""
		m.view = EDITING
		return m, m.createProjectInputs[0].Focus()
	case projectRecordUpdatedMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Could not update project: %v", msg.err)
			return m, nil
		}
		m.editingAddedProject = false
		m.statusAfterLoad = successStyle.Render(fmt.Sprintf("Updated %q", msg.project.Name))
		return m, loadProjects(m.projectRepository)
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.view {
		case ADDING, EDITING:
			switch msg.String() {
			case "esc":
				cancelledAddedProject := m.editingAddedProject
				projectName := ""
				if m.editingProject != nil {
					projectName = m.editingProject.Name
				}
				m.view = LIST
				m.editingProject = nil
				m.status = ""
				if cancelledAddedProject {
					m.editingAddedProject = false
					m.statusAfterLoad = successStyle.Render(fmt.Sprintf("Added %q to the project list", projectName))
					return m, loadProjects(m.projectRepository)
				}
				return m, nil
			case "enter":
				if m.focused < len(m.createProjectInputs)-1 {
					m.createProjectInputs[m.focused].Blur()
					m.focused++
					return m, m.createProjectInputs[m.focused].Focus()
				}
				return m, submitProjectForm(&m)
			case "ctrl+s":
				return m, submitProjectForm(&m)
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
			if m.view == ADDING && m.focused == NAME {
				name := strings.ReplaceAll(strings.ToLower(m.createProjectInputs[NAME].Value()), " ", "_")
				m.createProjectInputs[LOCATION].SetValue(filepath.Join(m.projectBaseLocation, name))
			}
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
		case BROWSING:
			switch msg.String() {
			case "esc":
				m.view = LIST
				m.status = ""
				return m, nil
			case "a":
				location, err := filepath.Abs(m.filepicker.CurrentDirectory)
				if err != nil {
					m.status = fmt.Sprintf("Could not resolve selected path: %v", err)
					return m, nil
				}
				m.confirmation = &confirmation{
					prompt: fmt.Sprintf("Add %s to project list?", primaryStyle.Render(location)),
					onConfirm: func(m *model) tea.Cmd {
						m.confirmation = nil
						m.view = LIST
						m.status = "Adding project to the list..."
						return addExistingProject(m, location)
					},
					onCancel: func(m *model) tea.Cmd {
						m.confirmation = nil
						m.view = BROWSING
						return nil
					},
				}
				m.view = CONFIRMING
				return m, nil
			}
			var cmd tea.Cmd
			m.filepicker, cmd = m.filepicker.Update(msg)
			return m, cmd
		case CONFIRMING:
			if m.confirmation == nil {
				m.view = LIST
				return m, nil
			}
			return m, m.confirmation.Update(&m, msg.String())
		default:
			if msg.String() == "q" {
				return m, tea.Quit
			}
			switch msg.String() {
			case "enter":
				i, ok := m.list.SelectedItem().(*projectListItem)
				if ok {
					m.choice = i.Project
				}
				return m, tea.Quit
			case "n":
				m.view = ADDING
				m.status = ""
				m.createProjectInputs = newProjectInputs(m.configRepository)
				m.projectBaseLocation = m.createProjectInputs[LOCATION].Value()
				m.focused = 0
				return m, m.createProjectInputs[0].Focus()
			case "e":
				item, ok := m.list.SelectedItem().(*projectListItem)
				if !ok {
					return m, nil
				}
				project := item.Project
				m.view = EDITING
				m.status = ""
				m.editingProject = project
				m.createProjectInputs = newProjectInputs(m.configRepository)
				m.createProjectInputs[NAME].SetValue(project.Name)
				m.createProjectInputs[DESCRIPTION].SetValue(project.Desc)
				m.createProjectInputs[LOCATION].SetValue(project.Location)
				m.focused = 0
				return m, m.createProjectInputs[0].Focus()
			case "c":
				m.view = CONFIG
				m.status = ""
				m.configInputs = newConfigInputs(m.configRepository)
				m.focused = 0
				return m, m.configInputs[0].Focus()
			case "a":
				defaultPath, err := m.configRepository.GetUserConfigPath(context.Background())
				if err != nil {
					defaultPath = ""
				}
				if defaultPath == "" {
					defaultPath = "."
				}
				if info, statErr := os.Stat(defaultPath); statErr != nil || !info.IsDir() {
					defaultPath = "."
					m.status = "Configured default path is unavailable; showing the current directory"
				} else {
					m.status = ""
				}

				picker := filepicker.New()
				picker.CurrentDirectory = defaultPath
				picker.FileAllowed = false
				picker.DirAllowed = false
				picker.AutoHeight = false
				m.filepicker = picker
				m.view = BROWSING
				m.resizeFilepicker()
				return m, m.filepicker.Init()
			case "d":
				item, ok := m.list.SelectedItem().(*projectListItem)
				if !ok {
					return m, nil
				}
				project := item.Project
				m.confirmation = &confirmation{
					prompt: fmt.Sprintf(
						"Remove %s from the project list?",
						primaryStyle.Render(fmt.Sprintf("%q", project.Name)),
					),
					detail: "This action only removes reference from project list; Project files remain unchanged.",
					onConfirm: func(m *model) tea.Cmd {
						m.confirmation = nil
						m.view = LIST
						m.status = fmt.Sprintf("Removing %q from the project list...", project.Name)
						return deleteProjectRecord(m, project)
					},
					onCancel: func(m *model) tea.Cmd {
						m.confirmation = nil
						m.view = LIST
						return nil
					},
				}
				m.view = CONFIRMING
				return m, nil
			}
		}
	}

	if m.view == BROWSING {
		var cmd tea.Cmd
		m.filepicker, cmd = m.filepicker.Update(msg)
		return m, cmd
	}

	if m.view == LIST && m.listReady {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() tea.View {
	switch m.view {
	case ADDING, EDITING:
		title := "Add project"
		if m.view == EDITING {
			title = "Edit project"
		}
		form := lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			"",
			m.createProjectInputs[NAME].View(),
			m.createProjectInputs[DESCRIPTION].View(),
			m.createProjectInputs[LOCATION].View(),
			"",
			m.status,
			"Enter: next field / submit • Ctrl+S: submit • Esc: cancel",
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
			"Enter: save • Esc: cancel/back",
		)
		return tea.NewView(style.Render(form))
	case BROWSING:
		content := lipgloss.JoinVertical(
			lipgloss.Left,
			"Add existing project",
			m.filepicker.CurrentDirectory,
			"",
			m.filepicker.View(),
			"↑/↓: navigate • Enter: open directory • a: choose this directory • h/←: parent • Esc: back",
		)
		if m.status != "" {
			content = lipgloss.JoinVertical(lipgloss.Left, content, m.status)
		}
		return tea.NewView(style.Render(content))
	case CONFIRMING:
		if m.confirmation == nil {
			return tea.NewView("")
		}
		return tea.NewView(style.Render(m.confirmation.View()))
	default:
		if m.choice != nil {
			return tea.NewView(fmt.Sprintf("Select project %s at path %s", m.choice.Name, m.choice.Location))
		}
		content := m.list.View()
		if m.status != "" {
			content = lipgloss.JoinVertical(lipgloss.Left, content, m.status)
		}
		return tea.NewView(style.Render(content))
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
	if m, ok := finalModel.(model); ok {
		if m.createdLocation != "" {
			fmt.Println(m.createdLocation)
		} else if m.choice != nil {
			fmt.Println(m.choice.Location)
		} else if m.existingLocation != "" {
			fmt.Println(m.existingLocation)
		}
	}
}
