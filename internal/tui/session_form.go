package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// SessionFormField represents which field is focused
type SessionFormField int

const (
	FormFieldName SessionFormField = iota
	FormFieldBranch
	FormFieldTask
	FormFieldComponents
)

// SessionForm holds the state for session creation form
type SessionForm struct {
	nameInput       textinput.Model
	branchInput     textinput.Model
	taskInput       textinput.Model
	componentsInput textinput.Model

	focusedField SessionFormField
	submitted    bool
	cancelled    bool
	err          string
}

// NewSessionForm creates a new session creation form
func NewSessionForm() SessionForm {
	nameInput := textinput.New()
	nameInput.Placeholder = "fix-calendar-sync"
	nameInput.CharLimit = 50
	nameInput.Width = 40
	nameInput.Focus()

	branchInput := textinput.New()
	branchInput.Placeholder = "feature/fix-calendar-sync"
	branchInput.CharLimit = 100
	branchInput.Width = 40

	taskInput := textinput.New()
	taskInput.Placeholder = "Fix the calendar sync issue in integrations/calendar"
	taskInput.CharLimit = 500
	taskInput.Width = 60

	componentsInput := textinput.New()
	componentsInput.Placeholder = "integrations/calendar, data/database"
	componentsInput.CharLimit = 200
	componentsInput.Width = 60

	return SessionForm{
		nameInput:       nameInput,
		branchInput:     branchInput,
		taskInput:       taskInput,
		componentsInput: componentsInput,
		focusedField:    FormFieldName,
	}
}

// Update handles key events for the form
func (f SessionForm) Update(key string) SessionForm {
	switch key {
	case "tab", "down":
		f = f.nextField()
	case "shift+tab", "up":
		f = f.prevField()
	case "enter":
		// If on last field or shift+enter, submit
		if f.focusedField == FormFieldComponents {
			f.submitted = true
		} else {
			f = f.nextField()
		}
	case "ctrl+enter":
		f.submitted = true
	case "esc":
		f.cancelled = true
	default:
		// Pass to focused input
		switch f.focusedField {
		case FormFieldName:
			f.nameInput, _ = f.nameInput.Update(nil)
		case FormFieldBranch:
			f.branchInput, _ = f.branchInput.Update(nil)
		case FormFieldTask:
			f.taskInput, _ = f.taskInput.Update(nil)
		case FormFieldComponents:
			f.componentsInput, _ = f.componentsInput.Update(nil)
		}
	}
	return f
}

// HandleRune handles character input
func (f SessionForm) HandleRune(r rune) SessionForm {
	switch f.focusedField {
	case FormFieldName:
		f.nameInput.SetValue(f.nameInput.Value() + string(r))
	case FormFieldBranch:
		f.branchInput.SetValue(f.branchInput.Value() + string(r))
	case FormFieldTask:
		f.taskInput.SetValue(f.taskInput.Value() + string(r))
	case FormFieldComponents:
		f.componentsInput.SetValue(f.componentsInput.Value() + string(r))
	}
	return f
}

// HandleBackspace handles backspace input
func (f SessionForm) HandleBackspace() SessionForm {
	var val string
	switch f.focusedField {
	case FormFieldName:
		val = f.nameInput.Value()
		if len(val) > 0 {
			f.nameInput.SetValue(val[:len(val)-1])
		}
	case FormFieldBranch:
		val = f.branchInput.Value()
		if len(val) > 0 {
			f.branchInput.SetValue(val[:len(val)-1])
		}
	case FormFieldTask:
		val = f.taskInput.Value()
		if len(val) > 0 {
			f.taskInput.SetValue(val[:len(val)-1])
		}
	case FormFieldComponents:
		val = f.componentsInput.Value()
		if len(val) > 0 {
			f.componentsInput.SetValue(val[:len(val)-1])
		}
	}
	return f
}

func (f SessionForm) nextField() SessionForm {
	f.blurCurrent()
	f.focusedField = (f.focusedField + 1) % 4
	f.focusCurrent()
	return f
}

func (f SessionForm) prevField() SessionForm {
	f.blurCurrent()
	if f.focusedField == 0 {
		f.focusedField = FormFieldComponents
	} else {
		f.focusedField--
	}
	f.focusCurrent()
	return f
}

func (f *SessionForm) blurCurrent() {
	switch f.focusedField {
	case FormFieldName:
		f.nameInput.Blur()
	case FormFieldBranch:
		f.branchInput.Blur()
	case FormFieldTask:
		f.taskInput.Blur()
	case FormFieldComponents:
		f.componentsInput.Blur()
	}
}

func (f *SessionForm) focusCurrent() {
	switch f.focusedField {
	case FormFieldName:
		f.nameInput.Focus()
	case FormFieldBranch:
		f.branchInput.Focus()
	case FormFieldTask:
		f.taskInput.Focus()
	case FormFieldComponents:
		f.componentsInput.Focus()
	}
}

// GetValues returns the form values
func (f SessionForm) GetValues() (name, branch, task string, components []string) {
	name = strings.TrimSpace(f.nameInput.Value())
	branch = strings.TrimSpace(f.branchInput.Value())
	task = strings.TrimSpace(f.taskInput.Value())

	// If branch is empty, derive from name
	if branch == "" && name != "" {
		branch = "feature/" + name
	}

	// Parse components
	compStr := strings.TrimSpace(f.componentsInput.Value())
	if compStr != "" {
		parts := strings.Split(compStr, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				components = append(components, p)
			}
		}
	}

	return
}

// IsSubmitted returns true if form was submitted
func (f SessionForm) IsSubmitted() bool {
	return f.submitted
}

// IsCancelled returns true if form was cancelled
func (f SessionForm) IsCancelled() bool {
	return f.cancelled
}

// Validate returns an error if the form is invalid
func (f SessionForm) Validate() string {
	name, _, task, _ := f.GetValues()

	if name == "" {
		return "Session name is required"
	}

	if task == "" {
		return "Task description is required"
	}

	return ""
}

// SetError sets an error message
func (f *SessionForm) SetError(err string) {
	f.err = err
}

// Session form styles
var (
	formTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("105")).
			MarginBottom(1)

	formLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Width(15)

	formLabelFocusedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("117")).
				Bold(true).
				Width(15)

	formInputStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	formInputFocusedStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(lipgloss.Color("105")).
				Padding(0, 1)

	formHintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Italic(true).
			MarginTop(1)

	formErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")).
			Bold(true).
			MarginTop(1)

	formFooterStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			MarginTop(2)
)

// View renders the form
func (f SessionForm) View() string {
	var b strings.Builder

	b.WriteString(formTitleStyle.Render("Create New Claude Session"))
	b.WriteString("\n\n")

	// Name field
	labelStyle := formLabelStyle
	inputStyle := formInputStyle
	if f.focusedField == FormFieldName {
		labelStyle = formLabelFocusedStyle
		inputStyle = formInputFocusedStyle
	}
	b.WriteString(labelStyle.Render("Name:"))
	b.WriteString(inputStyle.Render(f.nameInput.View()))
	b.WriteString("\n")

	// Branch field
	labelStyle = formLabelStyle
	inputStyle = formInputStyle
	if f.focusedField == FormFieldBranch {
		labelStyle = formLabelFocusedStyle
		inputStyle = formInputFocusedStyle
	}
	b.WriteString(labelStyle.Render("Branch:"))
	b.WriteString(inputStyle.Render(f.branchInput.View()))
	b.WriteString("\n")
	b.WriteString(formHintStyle.Render("  (leave empty to use feature/<name>)"))
	b.WriteString("\n")

	// Task field
	labelStyle = formLabelStyle
	inputStyle = formInputStyle
	if f.focusedField == FormFieldTask {
		labelStyle = formLabelFocusedStyle
		inputStyle = formInputFocusedStyle
	}
	b.WriteString(labelStyle.Render("Task:"))
	b.WriteString(inputStyle.Render(f.taskInput.View()))
	b.WriteString("\n")
	b.WriteString(formHintStyle.Render("  (describe what Claude should do)"))
	b.WriteString("\n")

	// Components field
	labelStyle = formLabelStyle
	inputStyle = formInputStyle
	if f.focusedField == FormFieldComponents {
		labelStyle = formLabelFocusedStyle
		inputStyle = formInputFocusedStyle
	}
	b.WriteString(labelStyle.Render("Components:"))
	b.WriteString(inputStyle.Render(f.componentsInput.View()))
	b.WriteString("\n")
	b.WriteString(formHintStyle.Render("  (comma-separated, e.g., ui/main_layout, data/database)"))
	b.WriteString("\n")

	// Error message
	if f.err != "" {
		b.WriteString(formErrorStyle.Render(fmt.Sprintf("Error: %s", f.err)))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString(formFooterStyle.Render("[Tab] next field  [Shift+Tab] previous  [Enter] submit  [Esc] cancel"))

	return b.String()
}
