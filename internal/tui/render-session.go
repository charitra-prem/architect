package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/session"
)

// Session view styles
var (
	sessionTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("105"))

	sessionCardStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("240")).
				Padding(0, 1)

	sessionCardSelectedStyle = lipgloss.NewStyle().
					Border(lipgloss.RoundedBorder()).
					BorderForeground(lipgloss.Color("105")).
					Padding(0, 1)

	sessionNameStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("117"))

	sessionStatusWorkingStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("120")).
					Bold(true)

	sessionStatusIdleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245"))

	sessionStatusErrorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("203")).
				Bold(true)

	sessionDetailStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	sessionContextStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245")).
				Italic(true)

	sessionProgressBarStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("120"))

	sessionProgressEmptyStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("240"))
)

// renderSessionView renders the session management view
func renderSessionView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(sessionTitleStyle.Render(projectName + " - Sessions"))
	b.WriteString("\n\n")

	// Get sessions from manager
	sessions := m.sessions
	if len(sessions) == 0 {
		b.WriteString(sessionDetailStyle.Render("No active sessions.\n\n"))
		b.WriteString(sessionContextStyle.Render("Press 'n' to create a new session.\n"))
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("[n] new session  •  1-5 views  •  q quit"))
		return b.String()
	}

	// Count by status
	var active, idle, done int
	for _, s := range sessions {
		switch s.Status {
		case session.StatusWorking, session.StatusStarting:
			active++
		case session.StatusIdle, session.StatusPaused:
			idle++
		case session.StatusDone:
			done++
		}
	}

	// Summary line
	b.WriteString(statsStyle.Render(fmt.Sprintf(
		"Active: %d  •  Idle: %d  •  Done: %d  •  Total: %d",
		active, idle, done, len(sessions))))
	b.WriteString("\n\n")

	// Render each session as a card
	for i, s := range sessions {
		isSelected := i == m.selectedSession
		b.WriteString(renderSessionCard(s, isSelected, i+1))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n")
	b.WriteString(footerStyle.Render("[n] new  •  [enter] select  •  [c] send msg  •  [p] pause  •  [k] kill  •  1-5 views  •  q quit"))

	return b.String()
}

// renderSessionCard renders a single session as a card
func renderSessionCard(s *session.Session, selected bool, number int) string {
	var b strings.Builder

	// Status indicator
	statusIcon := "○"
	var statusStyle lipgloss.Style
	switch s.Status {
	case session.StatusWorking, session.StatusStarting:
		statusIcon = "●"
		statusStyle = sessionStatusWorkingStyle
	case session.StatusIdle:
		statusIcon = "○"
		statusStyle = sessionStatusIdleStyle
	case session.StatusPaused:
		statusIcon = "⏸"
		statusStyle = sessionStatusIdleStyle
	case session.StatusError:
		statusIcon = "✗"
		statusStyle = sessionStatusErrorStyle
	case session.StatusDone:
		statusIcon = "✓"
		statusStyle = sessionStatusIdleStyle
	}

	// Header line
	header := fmt.Sprintf("[%d] %s %s", number, statusIcon, s.Name)
	statusText := string(s.Status)
	b.WriteString(sessionNameStyle.Render(header))
	b.WriteString("  ")
	b.WriteString(statusStyle.Render(statusText))
	b.WriteString("\n")

	// Worktree and branch
	b.WriteString(sessionDetailStyle.Render(fmt.Sprintf("    %s • %s", s.Worktree, s.Branch)))
	b.WriteString("\n")

	// Task (truncated)
	if s.Task != "" {
		task := s.Task
		if len(task) > 60 {
			task = task[:57] + "..."
		}
		b.WriteString(sessionDetailStyle.Render(fmt.Sprintf("    Task: \"%s\"", task)))
		b.WriteString("\n")
	}

	// Context components
	if len(s.Context) > 0 {
		ctx := strings.Join(s.Context, ", ")
		if len(ctx) > 50 {
			ctx = ctx[:47] + "..."
		}
		b.WriteString(sessionContextStyle.Render(fmt.Sprintf("    Context: %s", ctx)))
		b.WriteString("\n")
	}

	// Progress bar if available
	if s.Progress != nil {
		b.WriteString(renderProgressBar(s.Progress.Percent, 30))
		b.WriteString("\n")
		if s.Progress.CurrentStep != "" {
			b.WriteString(sessionContextStyle.Render(fmt.Sprintf("    └─ %s", s.Progress.CurrentStep)))
			b.WriteString("\n")
		}
	}

	// Last activity
	if !s.LastActivity.IsZero() {
		ago := formatTimeAgo(s.LastActivity)
		b.WriteString(sessionContextStyle.Render(fmt.Sprintf("    Last activity: %s", ago)))
		b.WriteString("\n")
	}

	// Wrap in card style
	cardStyle := sessionCardStyle
	if selected {
		cardStyle = sessionCardSelectedStyle
	}

	return cardStyle.Render(b.String())
}

// renderProgressBar renders a progress bar
func renderProgressBar(percent, width int) string {
	if width <= 0 {
		width = 20
	}

	filled := (percent * width) / 100
	empty := width - filled

	return fmt.Sprintf("    Progress: [%s] %d%%",
		sessionProgressBarStyle.Render(strings.Repeat("█", filled))+
			sessionProgressEmptyStyle.Render(strings.Repeat("░", empty)),
		percent)
}

// formatTimeAgo formats a time as "X ago"
func formatTimeAgo(t time.Time) string {
	d := time.Since(t)

	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	case d < 24*time.Hour:
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	default:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// rebuildLineMapForSessions rebuilds line map for session view
func (m Model) rebuildLineMapForSessions(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	// Session view uses selectedSession for navigation
	if resetCursor {
		m.selectedSession = 0
	}

	return m
}

// moveSessionCursor moves the cursor in session view
func (m Model) moveSessionCursor(direction string) Model {
	if len(m.sessions) == 0 {
		return m
	}

	switch direction {
	case "up":
		if m.selectedSession > 0 {
			m.selectedSession--
		}
	case "down":
		if m.selectedSession < len(m.sessions)-1 {
			m.selectedSession++
		}
	}

	return m
}

// getSelectedSession returns the currently selected session
func (m Model) getSelectedSession() *session.Session {
	if len(m.sessions) == 0 || m.selectedSession < 0 || m.selectedSession >= len(m.sessions) {
		return nil
	}
	return m.sessions[m.selectedSession]
}
