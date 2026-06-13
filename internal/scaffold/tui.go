package scaffold

import (
	"fmt"
	"strings"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
)

// Static directory tree previews for each template.
var templateDirTrees = map[string]string{
	"Clean Architecture": `
  {{.ProjectName}}/
  ├── cmd/
  │   └── main.go
  ├── internal/
  │   └── service.go
  ├── pkg/
  ├── go.mod
  └── README.md
`,
	"Layered": `
  {{.ProjectName}}/
  ├── api/
  │   └── handlers.go
  ├── service/
  │   └── service.go
  ├── repo/
  ├── go.mod
  └── README.md
`,
	"Standard": `
  {{.ProjectName}}/
  ├── main.go
  └── go.mod
`,
}

type Model struct {
	templates         []string
	cursor            int
	selected          map[int]struct{}
	projectNameInput  textinput.Model
	focusIndex        int // 0 = projectNameInput, 1 = template list
	projectCreated    bool // true after simulating project creation
}

func InitialModel(templates []string) Model {
	ti := textinput.New()
	ti.Placeholder = "Project name"
	ti.Focus()
	return Model{
		templates:        templates,
		cursor:           0,
		selected:         make(map[int]struct{}),
		projectNameInput: ti,
		focusIndex:       0, // start with projectNameInput
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.projectCreated {
			// Any key after project is created exits immediately.
			return m, tea.Quit
		}
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "shift+tab":
			if len(m.templates) > 0 {
				if m.focusIndex == 0 {
					m.focusIndex = 1
					m.projectNameInput.Blur()
				} else {
					m.focusIndex = 0
					m.projectNameInput.Focus()
				}
			} else {
				m.focusIndex = 0
				m.projectNameInput.Focus()
			}
			return m, nil
		}
		if m.focusIndex == 0 {
			var cmd tea.Cmd
			m.projectNameInput, cmd = m.projectNameInput.Update(msg)
			cmds = append(cmds, cmd)
		} else {
			switch msg.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.templates)-1 {
					m.cursor++
				}
			case "enter", " ":
				_, ok := m.selected[m.cursor]
				if ok {
					delete(m.selected, m.cursor)
				} else {
					m.selected[m.cursor] = struct{}{}
				}
			case "y":
				m.projectCreated = true
				return m, nil
			}
		}
	}
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.projectCreated {
		return "\n\nProject created! Press any key to exit.\n"
	}
	var left strings.Builder
	left.WriteString("Project Name:\n")
	left.WriteString(m.projectNameInput.View())
	left.WriteString("\n\n")
	left.WriteString("Select a template:\n\n")
	for i, template := range m.templates {
		cursor := " "
		if m.focusIndex == 1 && m.cursor == i {
			cursor = ">"
		}
		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}
		fmt.Fprintf(&left, "%s [%s] %s\n", cursor, checked, template)
	}
	left.WriteString("\n[Tab] switches between project name and template list. Press q to quit.\n")

	var right strings.Builder
	right.WriteString("Directory Structure Preview:\n\n")
	projectName := m.projectNameInput.Value()
	if strings.TrimSpace(projectName) == "" {
		projectName = "project"
	}
	var currentTemplate string
	if len(m.templates) > 0 && m.cursor < len(m.templates) {
		currentTemplate = m.templates[m.cursor]
	}
	tree, ok := templateDirTrees[currentTemplate]
	if !ok {
		right.WriteString("No preview available.\n")
	} else {
		preview := strings.ReplaceAll(tree, "{{.ProjectName}}", projectName)
		right.WriteString(preview)
	}

	leftLines := strings.Split(left.String(), "\n")
	rightLines := strings.Split(right.String(), "\n")
	maxLines := len(leftLines)
	if len(rightLines) > maxLines {
		maxLines = len(rightLines)
	}
	var out strings.Builder
	pad := 35 // width of left pane
	for i := 0; i < maxLines; i++ {
		var l, r string
		if i < len(leftLines) {
			l = leftLines[i]
		}
		if i < len(rightLines) {
			r = rightLines[i]
		}
		out.WriteString(fmt.Sprintf("%-*s │ %s\n", pad, l, r))
	}
	return out.String()
}
