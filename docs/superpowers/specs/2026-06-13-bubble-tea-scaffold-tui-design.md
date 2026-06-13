# Bubble Tea Scaffold TUI Redesign

**Date:** 2026-06-13

## Purpose
Replace the existing CLI-based Go project scaffolding tool in /internal/scaffold/ with a Text User Interface (TUI) implemented using Bubble Tea. The goal: make project bootstrapping friendlier, faster, and more visually intuitive, with live feedback as the user configures their project.

## Layout

- **Left Pane (Sidebar, Fixed Width)**
  - **Project Name Input:** At the top, single-line text input. This element is focused first on screen start.
  - **Template List:** Below project name. Shows all YAML templates (e.g., "Clean Architecture", "Layered", "Standard"), selectable with j/k, highlights the selected item. The list is always visible.
  - **Navigation:** Tab cycles between project name and template list. When at the last, Tab wraps back to the first.

- **Right Pane (Main Area)**
  - **Live Project Tree Preview:** Mirrors what the generated folder/file structure would look like, based on the current template and project name. Updates in real time as the user types/changes selection. Simple tree, no file content.

- **Footer**
  - Short help line: `[Tab] next  [j/k] up/down  [y] create  [Ctrl+C] quit`

## Navigation & Keymap
- `Tab`: Move focus; wraps to first element after last. No Shift+Tab.
- `j`/`k`: Move up/down the template list when focused
- `y`: Confirm creation/generation with current options
- `Ctrl+C`: Quit the TUI at any time

## Behavior
- On launch, cursor is in project name input (sidebar, top-left)
- User can type project name, Tab to template list, j/k to choose
- Tree preview updates instantly with any change
- Press `y` at any point to confirm/setup (if valid)
- Shows confirmation message then automatically exits after a short delay or Enter
- Handles errors (bad project name, missing templates) inline

## Extensibility
- The sidebar design allows adding more configuration fields in future (ex: module name, dependencies)

---

**This specification is locked for this UI cycle. Any out-of-band feature additions will require spec revision and new sign-off.**
