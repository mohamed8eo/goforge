package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github/mohamed8eo/goforge/internal/config"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	stateNormal = iota
	stateSuccess

	defaultWidth  = 160
	defaultHeight = 50
	sidebarWidth  = 75
)

var (
	colorAccent    = lipgloss.Color("86")
	colorSelected  = lipgloss.Color("205")
	colorMuted     = lipgloss.Color("245")
	colorText      = lipgloss.Color("252")
	colorError     = lipgloss.Color("203")
	colorDim       = lipgloss.Color("240")
	colorHeaderFG  = lipgloss.Color("235")
	colorDivider   = lipgloss.Color("238")
	colorHeaderDim = lipgloss.Color("238")

	brandStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			MarginBottom(1)

	headerActiveStyle = lipgloss.NewStyle().
				Background(colorAccent).
				Foreground(colorHeaderFG).
				Bold(true).
				Padding(0, 1)

	headerIdleStyle = lipgloss.NewStyle().
			Background(colorHeaderDim).
			Foreground(colorMuted).
			Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
			Foreground(colorAccent)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(colorSelected).
				Bold(true)

	descStyle = lipgloss.NewStyle().
			Foreground(colorDim).
			PaddingLeft(4)

	selectedDescStyle = lipgloss.NewStyle().
				Foreground(colorSelected).
				PaddingLeft(4)

	dimItemStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	dividerStyle = lipgloss.NewStyle().
			Foreground(colorDivider)

	footerStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	footerKeyStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	footerRuleStyle = lipgloss.NewStyle().
			Foreground(colorDivider)

	treeStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	successStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			Padding(2, 4).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorError).
			MarginTop(1)
)

type Model struct {
	templates           []Template
	cursor              int
	projectNameInput    textinput.Model
	githubUsernameInput textinput.Model
	customPathInput     textinput.Model
	focusIndex          int
	output              string
	dryRun              bool
	force               bool
	state               int
	statusMsg           string
	width               int
	height              int
	githubUsername      string
}

func InitialModel(templates []Template, output string, dryRun, force bool) Model {
	cfg, err := config.LoadConfig()
	if err != nil {
		// Log error to a file if needed, but for now, ignore if it just doesn't exist
		cfg = config.Config{}
	}

	ti := textinput.New()
	ti.Placeholder = "my-project"
	ti.CharLimit = 64
	ti.Width = sidebarWidth - 4
	ti.Prompt = "> "
	ti.Focus()

	ti.PromptStyle = lipgloss.NewStyle().Foreground(colorSelected)
	ti.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(colorDim)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(colorSelected)

	gh := textinput.New()
	gh.Placeholder = "github-username"
	gh.CharLimit = 39
	gh.Width = sidebarWidth - 4
	gh.Prompt = "> "
	gh.PromptStyle = lipgloss.NewStyle().Foreground(colorSelected)
	gh.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	gh.PlaceholderStyle = lipgloss.NewStyle().Foreground(colorDim)
	gh.Cursor.Style = lipgloss.NewStyle().Foreground(colorSelected)

	cp := textinput.New()
	cp.Placeholder = "path/to/template.yaml"
	cp.Width = sidebarWidth - 8
	cp.Prompt = "  > "
	cp.PromptStyle = lipgloss.NewStyle().Foreground(colorSelected)
	cp.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	cp.PlaceholderStyle = lipgloss.NewStyle().Foreground(colorDim)
	cp.Cursor.Style = lipgloss.NewStyle().Foreground(colorSelected)

	return Model{
		templates:           templates,
		cursor:              0,
		projectNameInput:    ti,
		githubUsernameInput: gh,
		customPathInput:     cp,
		focusIndex:          0,
		output:              output,
		dryRun:              dryRun,
		force:               force,
		width:               defaultWidth,
		height:              defaultHeight,
		githubUsername:      cfg.GithubUsername,
	}
}

func resizeTerminal(width, height int) {
	fmt.Fprintf(os.Stdout, "\033[8;%d;%dt", height, width)
}

func (m Model) Init() tea.Cmd {
	resizeTerminal(defaultWidth, defaultHeight)
	return tea.Batch(textinput.Blink, tea.WindowSize())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.state == stateSuccess {
		if _, ok := msg.(tea.KeyMsg); ok {
			return m, tea.Quit
		}
		return m, nil
	}

	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		if m.width < defaultWidth || m.height < defaultHeight {
			resizeTerminal(defaultWidth, defaultHeight)
		}
		m.projectNameInput.Width = sidebarWidth - 4
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab":
			if m.focusIndex == 0 {
				if m.githubUsername == "" {
					m.focusIndex = 1
					m.githubUsernameInput.Focus()
				} else {
					m.focusIndex = 2
				}
				m.projectNameInput.Blur()
			} else if m.focusIndex == 1 {
				m.focusIndex = 2
				m.githubUsernameInput.Blur()
			} else if m.focusIndex == 2 {
				if m.templates[m.cursor].Name == "Custom" {
					m.focusIndex = 3
					m.customPathInput.Focus()
				} else {
					m.focusIndex = 0
					m.projectNameInput.Focus()
				}
			} else {
				m.focusIndex = 0
				m.projectNameInput.Focus()
				m.customPathInput.Blur()
			}
			return m, nil
		case "enter":
			if m.focusIndex == 0 {
				if m.githubUsername == "" {
					m.focusIndex = 1
					m.githubUsernameInput.Focus()
				} else {
					m.focusIndex = 2
				}
				m.projectNameInput.Blur()
				return m, nil
			}

			if m.focusIndex == 1 {
				username := strings.TrimSpace(m.githubUsernameInput.Value())
				if username == "" {
					m.statusMsg = "github username is required"
					return m, nil
				}
				m.githubUsername = username
				config.SaveConfig(config.Config{GithubUsername: username})
				m.focusIndex = 2
				m.githubUsernameInput.Blur()
				return m, nil
			}

			if m.focusIndex == 2 && m.templates[m.cursor].Name == "Custom" {
				m.focusIndex = 3
				m.customPathInput.Focus()
				return m, nil
			}

			// Confirm and generate
			projectName := strings.TrimSpace(m.projectNameInput.Value())
			if err := ValidateProjectName(projectName); err != nil && projectName != "." {
				m.statusMsg = err.Error()
				return m, nil
			}
			if len(m.templates) == 0 {
				m.statusMsg = "no templates available"
				return m, nil
			}

			template := m.templates[m.cursor]
			templatePath := template.Path
			if template.Name == "Custom" {
				templatePath = strings.TrimSpace(m.customPathInput.Value())
				if templatePath == "" {
					m.statusMsg = "custom template path is required"
					return m, nil
				}
			}

			if err := Generate(projectName, templatePath, m.output, m.dryRun, m.force); err != nil {
				m.statusMsg = err.Error()
				return m, nil
			}

			return m, tea.Quit
		}

		if m.focusIndex == 0 {
			m.statusMsg = ""
			var cmd tea.Cmd
			m.projectNameInput, cmd = m.projectNameInput.Update(msg)
			cmds = append(cmds, cmd)
		} else if m.focusIndex == 1 {
			m.statusMsg = ""
			var cmd tea.Cmd
			m.githubUsernameInput, cmd = m.githubUsernameInput.Update(msg)
			cmds = append(cmds, cmd)
		} else if m.focusIndex == 3 {
			m.statusMsg = ""
			var cmd tea.Cmd
			m.customPathInput, cmd = m.customPathInput.Update(msg)
			cmds = append(cmds, cmd)
		} else {
			switch msg.String() {
			case "up", "k":
				m.statusMsg = ""
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				m.statusMsg = ""
				if m.cursor < len(m.templates)-1 {
					m.cursor++
				}
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) previewTree() string {
	projectName := strings.TrimSpace(m.projectNameInput.Value())
	if projectName == "" {
		projectName = "project"
	}

	if len(m.templates) == 0 || m.cursor >= len(m.templates) {
		return "No preview available."
	}

	template := m.templates[m.cursor]
	templatePath := template.Path
	if template.Name == "Custom" {
		templatePath = strings.TrimSpace(m.customPathInput.Value())
		if templatePath == "" {
			return "Enter a path to preview your custom template."
		}
	}

	project, err := LoadProject(templatePath)
	if err != nil {
		return fmt.Sprintf("Could not load template:\n%s", err.Error())
	}

	return RenderProjectTree(projectName, project.Structure)
}

func (m Model) previewWidth() int {
	return m.width - sidebarWidth - 1
}

func (m Model) renderSectionHeader(title string, width int, focused bool) string {
	if focused {
		return headerActiveStyle.Width(width).Render(title)
	}
	return headerIdleStyle.Width(width).Render(title)
}

func (m Model) renderProjectNameSection() string {
	var b strings.Builder
	b.WriteString(m.renderSectionHeader("What is the name of your project?", sidebarWidth, m.focusIndex == 0))
	b.WriteString("\n")

	if m.focusIndex == 0 {
		b.WriteString(m.projectNameInput.View())
	} else {
		value := strings.TrimSpace(m.projectNameInput.Value())
		if value == "" {
			value = m.projectNameInput.Placeholder
		}
		b.WriteString(dimItemStyle.Render("> " + value))
	}

	return b.String()
}

func (m Model) renderTemplateItem(i int, template Template) string {
	checkbox := "[ ]"
	if m.cursor == i {
		checkbox = "[x]"
	}

	prefix := "  "
	if m.focusIndex == 2 && m.cursor == i {
		prefix = "> "
	}

	line := prefix + checkbox + " " + template.Name

	var b strings.Builder
	switch {
	case m.cursor == i && (m.focusIndex == 2 || m.focusIndex == 3):
		activeColor := colorSelected
		if m.focusIndex == 3 && template.Name == "Custom" {
			activeColor = colorAccent
		}

		b.WriteString(lipgloss.NewStyle().Foreground(activeColor).Bold(true).Render(line))
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(activeColor).Render("    "+template.Description))

		if template.Name == "Custom" {
			b.WriteString("\n")
			if m.focusIndex == 3 {
				b.WriteString(m.customPathInput.View())
			} else {
				val := m.customPathInput.Value()
				if val == "" {
					val = m.customPathInput.Placeholder
				}
				b.WriteString(dimItemStyle.Render("      > "+val))
			}
		}
	case m.cursor == i:
		b.WriteString(lipgloss.NewStyle().Foreground(colorSelected).Render(line))
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(colorSelected).Render("    " + template.Description))
	default:
		if m.focusIndex == 2 {
			b.WriteString(itemStyle.Render(line))
		} else {
			b.WriteString(dimItemStyle.Render(line))
		}
		b.WriteString("\n")
		b.WriteString(descStyle.Render(template.Description))
	}

	return b.String()
}

func (m Model) renderTemplateSection() string {
	var b strings.Builder
	b.WriteString(m.renderSectionHeader("What template do you want to use?", sidebarWidth, m.focusIndex == 2 || m.focusIndex == 3))
	b.WriteString("\n")

	for i, template := range m.templates {
		b.WriteString(m.renderTemplateItem(i, template))
		if i < len(m.templates)-1 {
			b.WriteString("\n\n")
		}
	}

	return b.String()
}

func (m Model) renderGithubUsernameSection() string {
	var b strings.Builder
	b.WriteString(m.renderSectionHeader("What is your GitHub username?", sidebarWidth, m.focusIndex == 1))
	b.WriteString("\n")

	if m.focusIndex == 1 {
		b.WriteString(m.githubUsernameInput.View())
	} else {
		value := strings.TrimSpace(m.githubUsernameInput.Value())
		if value == "" {
			value = m.githubUsername
		}
		if value == "" {
			value = m.githubUsernameInput.Placeholder
		}
		b.WriteString(dimItemStyle.Render("> " + value))
	}

	return b.String()
}

func (m Model) renderSidebar() string {
	var b strings.Builder
	b.WriteString(brandStyle.Render("goForge"))
	b.WriteString("\n")
	b.WriteString(m.renderProjectNameSection())
	b.WriteString("\n\n")

	if m.githubUsername == "" || m.focusIndex == 1 {
		b.WriteString(m.renderGithubUsernameSection())
		b.WriteString("\n\n")
	}

	b.WriteString(m.renderTemplateSection())

	if m.statusMsg != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(m.statusMsg))
	}

	return lipgloss.NewStyle().
		Width(sidebarWidth).
		Render(b.String())
}

func (m Model) renderPreview() string {
	width := m.previewWidth()
	header := m.renderSectionHeader("Project Structure", width, true)
	tree := m.previewTree()
	content := header + "\n" + treeStyle.Render(tree)

	return lipgloss.NewStyle().
		Width(width).
		Render(content)
}

func (m Model) renderDivider(height int) string {
	if height < 1 {
		height = 20
	}
	line := dividerStyle.Render("│")
	lines := make([]string, height)
	for i := range lines {
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderFooter() string {
	rule := footerRuleStyle.Width(m.width).Render(strings.Repeat("─", m.width))
	help := strings.Join([]string{
		footerKeyStyle.Render("Tab/Enter") + " next",
		footerKeyStyle.Render("j/k") + " up/down",
		footerKeyStyle.Render("Enter") + " confirm",
		footerKeyStyle.Render("Ctrl+C") + " quit",
	}, "   ")

	return lipgloss.JoinVertical(lipgloss.Center,
		rule,
		footerStyle.Width(m.width).Align(lipgloss.Center).Render(help),
	)
}

func (m Model) View() string {
	sidebar := m.renderSidebar()
	preview := m.renderPreview()
	bodyHeight := max(lipgloss.Height(sidebar), lipgloss.Height(preview))
	divider := m.renderDivider(bodyHeight)

	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, divider, preview)
	footer := m.renderFooter()

	remaining := m.height - lipgloss.Height(body) - lipgloss.Height(footer) - 1
	if remaining < 0 {
		remaining = 0
	}
	spacer := strings.Repeat("\n", remaining)

	return body + spacer + footer
}

func RunTUI(output string, dryRun, force bool) error {
	m := InitialModel(Catalog(), output, dryRun, force)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("tui error: %w", err)
	}

	m = finalModel.(Model)
	if m.projectNameInput.Value() != "" {
		projectName := strings.TrimSpace(m.projectNameInput.Value())
		displayProjectName := projectName
		if projectName == "." {
			abs, _ := filepath.Abs(".")
			displayProjectName = filepath.Base(abs)
		}
		
		projectRoot := filepath.Join(output, projectName)
		username := m.githubUsername
		if username == "" {
			username = "<your-username>"
		}
		fmt.Printf("\n✅ Done! Your project \"%s\" is ready.\n", displayProjectName)
		fmt.Printf("   cd %s && go mod init github.com/%s/%s\n\n", projectRoot, username, displayProjectName)
	}

	return nil
}
