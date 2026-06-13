package scaffold

import (
	"fmt"
	"strings"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
)

type Model struct {
	templates         []string
	cursor            int
	selected          map[int]struct{}
	projectNameInput  textinput.Model
	focusIndex        int // 0 = projectNameInput, 1 = template list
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
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "shift+tab":
			// Toggle focusIndex between 0 (input) and 1 (list)
			if len(m.templates) > 0 {
				if m.focusIndex == 0 {
					m.focusIndex = 1
					m.projectNameInput.Blur()
				} else {
					m.focusIndex = 0
					m.projectNameInput.Focus()
				}
			} else {
				// always focus input if no templates
				m.focusIndex = 0
				m.projectNameInput.Focus()
			}
			return m, nil
		}
		if m.focusIndex == 0 {
			// Handle text input events
			var cmd tea.Cmd
			m.projectNameInput, cmd = m.projectNameInput.Update(msg)
			cmds = append(cmds, cmd)
		} else {
			// Handle template list navigation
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
			}
		}
	}
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	var b strings.Builder
	// Project name Text Input
	b.WriteString("Project Name:\n")
	b.WriteString(m.projectNameInput.View())
	b.WriteString("\n\n")
	b.WriteString("Select a template:\n\n")
	for i, template := range m.templates {
		cursor := " " // no cursor
		if m.focusIndex == 1 && m.cursor == i {
			cursor = ">" // cursor on selected item
		}

		checked := " " // not selected
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		// Render template
		fmt.Fprintf(&b, "%s [%s] %s\n", cursor, checked, template)
	}
	b.WriteString("\n[Tab] switches between project name and template list. Press q to quit.\n")
	return b.String()
}
