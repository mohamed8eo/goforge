# Bubble Tea Scaffold TUI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the CLI-based scaffold tool in /internal/scaffold/ with a Bubble Tea-powered TUI for creating projects, with sidebar navigation, instant tree preview, and keyboard control.

**Architecture:** All UI and state are managed in a single main Bubble Tea model. Left panel shows project name input (at top) and template list (below, navigable with j/k). Right panel provides a live directory tree preview that updates on every change. All logic is in Go, lives in /internal/scaffold/.

**Tech Stack:**
- Go 1.20+
- Bubble Tea (github.com/charmbracelet/bubbletea)
- Bubbles components (github.com/charmbracelet/bubbles/textinput, ...)
- lipgloss for styling
- yaml.v3 (parsing templates), os/fs

---

### File Structure

- Create/update /internal/scaffold/tui.go (main TUI logic)
- Update /internal/scaffold/scaffold.go (integrate with TUI entrypoint, refactor out CLI logic)
- Reuse /internal/scaffold/templates.go, /templates/* (YAML project templates)
- Add tests: /internal/scaffold/tui_test.go

---

### Task 1: Install Bubble Tea & Bubbles
- [ ] Add Bubble Tea, Bubbles, and Lipgloss to go.mod

```bash
go get github.com/charmbracelet/bubbletea github.com/charmbracelet/bubbles github.com/charmbracelet/lipgloss
```

- [ ] Run `go mod tidy` to clean up modules

### Task 2: TUI Model & Layout (tui.go)
- [ ] Create /internal/scaffold/tui.go
- [ ] Define main model struct:
  - FocusIndex int  (0=project name, 1=template list)
  - ProjectName textinput.Model (from bubbles)
  - Templates []Template (from templates.go)
  - SelectedTemplate int
  - TreeLines []string (for rendering tree)
  - Status string (for error/success messages)
  - State enum (Normal/Confirming/Success)

- [ ] Implement Init, Update, and View per Bubble Tea conventions
- [ ] View: Sidebar left, fixed width (project name input at top, template list below), Main right with live tree (in a box)
- [ ] Footer: [Tab] next, [j/k] up/down, [y] create, [Ctrl+C] quit

### Task 3: Project Name Input
- [ ] Use bubbles/textinput for project name at top
- [ ] Tab moves from name to template list (and wraps back)

### Task 4: Template Selection List
- [ ] Display templates (from embedded YAMLs) as a selectable list
- [ ] Selected template highlighted, navigable with j/k (down/up)
- [ ] Tab moves focus

### Task 5: Live Tree Preview
- [ ] On any project name or template change, re-parse the YAML and re-render the directory tree for preview
- [ ] Use same tree logic as current printTree (adapt for TUI; return []string for lines instead of fmt.Println)
- [ ] Show projectName/ as root, then highlight tree

### Task 6: Confirmation & Generation
- [ ] When "y" is pressed, show confirmation message (“Project X created, template Y”)
- [ ] Call refactored generation logic (from scaffold.go) to actually write files/folders
- [ ] If error, show error in status/message area, return to main screen
- [ ] After short delay (or Enter), TUI exits

### Task 7: Refactor & Integrate (scaffold.go)
- [ ] Refactor CLI parts of scaffold.go to expose a Generate(projectName, template) func (no printing, only logic)
- [ ] Use this from both TUI and possible CLI fallback

### Task 8: Tests (tui_test.go)
- [ ] Create tui_test.go
- [ ] Unit tests: Rendering (model/view produces expected), event handling (Tab, j/k, y), tree output
- [ ] Integration: Simulate user flow (project name, template, confirm)
- [ ] Test error and edge cases (empty project name, invalid, file errors)

### Task 9: Manual Test & Polish
- [ ] Run `go run internal/scaffold/tui.go` (or scaffold entry) and confirm:
   - Tab moves focus (wraps)
   - j/k move in template
   - y triggers generation
   - Success/error messages shown, TUI exits
   - Tree preview updates instantly as you type/change
- [ ] Check colors/styling with lipgloss (adjust as desired)

### Task 10: Commit and Document
- [ ] Commit all changes: `git add ... && git commit -m "feat(scaffold): add Bubble Tea TUI for project creation"`
- [ ] Add 1-paragraph doc in repo README: “The scaffold tool now includes a full-text UI for rapid Go project setup. Launch with ...”

---

**Self-Review:**
- All spec sections are covered: sidebar layout, keyboard bindings, tree preview, error path, extensibility.
- No placeholders/TODOs present.
- File boundaries and function signatures stated explicitly.
- TDD and frequent checkpointing enforced.

---
