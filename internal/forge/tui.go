package forge

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	colorAccent   = lipgloss.Color("86")
	colorSelected = lipgloss.Color("205")
	colorMuted    = lipgloss.Color("245")
	colorText     = lipgloss.Color("252")
	colorHeaderFG = lipgloss.Color("235")
	colorDim      = lipgloss.Color("240")
	colorDesc     = lipgloss.Color("39")

	headerStyle = lipgloss.NewStyle().
			Background(colorAccent).
			Foreground(colorHeaderFG).
			Bold(true).
			Padding(0, 1).
			MarginBottom(1)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(colorSelected).
				Bold(true)

	itemStyle = lipgloss.NewStyle().
			Foreground(colorAccent)

	descStyle = lipgloss.NewStyle().
			Foreground(colorDesc).
			PaddingLeft(4)

	footerStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			MarginTop(1)

	footerKeyStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)
)

type installResult struct {
	name string
	err  error
}

type installMsg struct {
	results []installResult
}

type Model struct {
	categories  []Category
	focusIndex  int
	maxVisible  int
	cursors     []int
	confirmed   []bool
	singleSel   []int                // store single selection for each cat (-1 if none)
	multiSel    map[int]map[int]bool // map[categoryIndex]map[itemIndex]selected
	width       int
	height      int
	quitting    bool
	installing  bool
	isDone      bool
	installResults []installResult
	viewport    viewport.Model
	spinner     spinner.Model
	ready       bool
}

func InitialModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Line
	s.Style = lipgloss.NewStyle().Foreground(colorSelected)

	singleSel := make([]int, len(Catalog))
	for i := range singleSel {
		singleSel[i] = -1
	}

	return Model{
		categories: Catalog,
		cursors:    make([]int, len(Catalog)),
		confirmed:  make([]bool, len(Catalog)),
		singleSel:  singleSel,
		multiSel:   make(map[int]map[int]bool),
		spinner:    s,
		maxVisible: 1,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	if m.installing {
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "ctrl+c" {
				m.quitting = true
				return m, tea.Quit
			}
		case installMsg:
			m.installing = false
			m.isDone = true
			m.installResults = msg.results
			return m, tea.Quit
		}
		return m, tea.Batch(cmds...)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
		footerHeight := 4
		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-footerHeight)
			m.viewport.HighPerformanceRendering = false
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - footerHeight
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.cursors[m.focusIndex] > 0 {
				m.cursors[m.focusIndex]--
			}

		case "down", "j":
			if m.cursors[m.focusIndex] < len(m.categories[m.focusIndex].Dependencies)-1 {
				m.cursors[m.focusIndex]++
			}

		case "enter":
			cat := m.categories[m.focusIndex]
			if cat.IsMulti {
				if m.multiSel[m.focusIndex] == nil {
					m.multiSel[m.focusIndex] = make(map[int]bool)
				}
				m.multiSel[m.focusIndex][m.cursors[m.focusIndex]] = !m.multiSel[m.focusIndex][m.cursors[m.focusIndex]]
			} else {
				// Selection ONLY (mark with [x], don't advance)
				m.singleSel[m.focusIndex] = m.cursors[m.focusIndex]
			}

		case "y":
			// Confirmation advances to next step
			cat := m.categories[m.focusIndex]
			if cat.IsMulti {
				// Advance for multi-select
				m.confirmCurrent()
			} else {
				// Only advance if something was selected with Enter
				if m.singleSel[m.focusIndex] != -1 {
					m.confirmCurrent()
				}
			}
			
			if m.installing {
				return m, tea.Batch(m.spinner.Tick, m.runInstall())
			}
		}
	}

	if m.ready {
		m.viewport.SetContent(m.renderContent())
		m.scrollToFocus()
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) confirmCurrent() {
	m.confirmed[m.focusIndex] = true
	
	if m.focusIndex < len(m.categories)-1 {
		m.focusIndex++
		if m.focusIndex >= m.maxVisible {
			m.maxVisible = m.focusIndex + 1
		}
	} else {
		m.installing = true
	}
}

func (m Model) runInstall() tea.Cmd {
	return func() tea.Msg {
		time.Sleep(1 * time.Second)
		var results []installResult
		for i, cat := range m.categories {
			if cat.IsMulti {
				for itemIdx, selected := range m.multiSel[i] {
					if selected {
						dep := cat.Dependencies[itemIdx]
						if dep.Path != "" {
							err := exec.Command("go", "get", dep.Path).Run()
							results = append(results, installResult{name: dep.Name, err: err})
						}
					}
				}
			} else {
				selIdx := m.singleSel[i]
				if selIdx != -1 {
					dep := cat.Dependencies[selIdx]
					if dep.Path != "" {
						err := exec.Command("go", "get", dep.Path).Run()
						results = append(results, installResult{name: dep.Name, err: err})
					}
				}
			}
		}
		return installMsg{results: results}
	}
}

func (m *Model) scrollToFocus() {
	if !m.ready {
		return
	}

	top := 0
	for i := 0; i < m.focusIndex; i++ {
		top += lipgloss.Height(m.renderCategory(i)) + 2
	}
	bottom := top + lipgloss.Height(m.renderCategory(m.focusIndex))

	// If the current category is already visible, don't scroll
	if top >= m.viewport.YOffset && bottom <= m.viewport.YOffset+m.viewport.Height {
		return
	}

	// If the top is above the viewport, scroll up to the top of the category
	if top < m.viewport.YOffset {
		m.viewport.YOffset = top
	}

	// If the bottom is below the viewport, scroll down just enough to show the bottom
	if bottom > m.viewport.YOffset+m.viewport.Height {
		m.viewport.YOffset = bottom - m.viewport.Height
	}
}

func (m Model) renderCategory(catIdx int) string {
	var b strings.Builder
	cat := m.categories[catIdx]
	isActive := m.focusIndex == catIdx
	isConfirmed := m.confirmed[catIdx]
	
	contentWidth := m.width - 2
	if contentWidth < 20 {
		contentWidth = 20
	}

	title := cat.Title
	if isConfirmed {
		title += " ✓"
	}
	b.WriteString(headerStyle.Render(title))
	b.WriteString("\n\n")

	for i, dep := range cat.Dependencies {
		isCursor := isActive && m.cursors[catIdx] == i
		
		isSelected := false
		if cat.IsMulti {
			isSelected = m.multiSel[catIdx][i]
		} else {
			isSelected = m.singleSel[catIdx] == i
		}

		prefix := "  "
		if isCursor {
			prefix = "> "
		}

		checkbox := "[ ]"
		if isSelected {
			checkbox = "[x]"
		}

		line := fmt.Sprintf("%s%s %s", prefix, checkbox, dep.Name)
		
		if isCursor || isSelected {
			b.WriteString(selectedItemStyle.Render(line))
		} else {
			b.WriteString(itemStyle.Render(line))
		}
		b.WriteString("\n")
		
		b.WriteString(descStyle.Width(contentWidth - 4).Render(dep.Description))
		b.WriteString("\n\n")
	}

	if isActive {
		prompt := "Press Enter to select, y to confirm choice."
		if cat.IsMulti {
			prompt = "Press Enter to toggle, y to confirm all."
		}
		b.WriteString(lipgloss.NewStyle().Foreground(colorAccent).Render(prompt))
	}

	return lipgloss.NewStyle().Width(contentWidth).Render(b.String())
}

func (m Model) renderContent() string {
	var b strings.Builder
	for i := 0; i < m.maxVisible; i++ {
		b.WriteString(m.renderCategory(i))
		if i < m.maxVisible-1 {
			b.WriteString("\n\n")
		}
	}

	if m.installing {
		b.WriteString("\n\n" + lipgloss.NewStyle().PaddingLeft(2).Render(fmt.Sprintf("%s Preparing...", m.spinner.View())))
	}

	return b.String()
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	if !m.ready {
		return "\n  Initializing..."
	}

	if m.installing {
		return "\n" + m.renderContent() + "\n"
	}

	footer := footerStyle.Render(strings.Join([]string{
		footerKeyStyle.Render("j/k") + " move",
		footerKeyStyle.Render("Enter") + " select",
		footerKeyStyle.Render("y") + " confirm",
		footerKeyStyle.Render("Ctrl+C") + " quit",
	}, "   "))

	return fmt.Sprintf("%s\n\n%s", m.viewport.View(), footer)
}

func RunTUI() error {
	if _, err := os.Stat("go.mod"); os.IsNotExist(err) {
		return fmt.Errorf("no go.mod found in current directory. Please use 'scaffold' to create a project first")
	}

	m := InitialModel()
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	m = finalModel.(Model)
	if m.isDone {
		var failed []installResult
		succeeded := 0
		for _, r := range m.installResults {
			if r.err != nil {
				failed = append(failed, r)
			} else {
				succeeded++
			}
		}

		if len(failed) == 0 {
			fmt.Printf("\n✅ All %d dependencies installed successfully.\n", succeeded)
		} else {
			fmt.Printf("\n⚠️  %d installed, %d failed:\n", succeeded, len(failed))
			for _, r := range failed {
				fmt.Printf("   ✗ %s — %v\n", r.name, r.err)
			}
		}
	}

	return nil
}
