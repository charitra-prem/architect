package session

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

// TmuxManager handles tmux operations for Claude sessions
type TmuxManager struct {
	sessionPrefix string // Prefix for tmux session names
}

// TmuxPane represents a tmux pane
type TmuxPane struct {
	Session string `json:"session"`
	Window  int    `json:"window"`
	Pane    int    `json:"pane"`
	Active  bool   `json:"active"`
	Pid     string `json:"pid"`
	Command string `json:"command"`
	Path    string `json:"path"`
}

// NewTmuxManager creates a new tmux manager
func NewTmuxManager(sessionPrefix string) *TmuxManager {
	if sessionPrefix == "" {
		sessionPrefix = "architect"
	}
	return &TmuxManager{sessionPrefix: sessionPrefix}
}

// IsAvailable checks if tmux is available
func (m *TmuxManager) IsAvailable() bool {
	cmd := exec.Command("tmux", "-V")
	return cmd.Run() == nil
}

// IsInTmux checks if we're running inside tmux
func (m *TmuxManager) IsInTmux() bool {
	cmd := exec.Command("printenv", "TMUX")
	output, err := cmd.Output()
	return err == nil && len(output) > 0
}

// GetCurrentSession returns the current tmux session name if in tmux
func (m *TmuxManager) GetCurrentSession() (string, error) {
	cmd := exec.Command("tmux", "display-message", "-p", "#S")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not in tmux session: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// CreateSession creates a new tmux session
func (m *TmuxManager) CreateSession(name, workdir string) error {
	sessionName := m.sessionPrefix + "-" + name
	cmd := exec.Command("tmux", "new-session", "-d", "-s", sessionName, "-c", workdir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create tmux session: %s: %w", string(output), err)
	}
	return nil
}

// CreatePane creates a new pane in an existing session
func (m *TmuxManager) CreatePane(sessionName, workdir string, horizontal bool) (string, error) {
	args := []string{"split-window", "-t", sessionName, "-c", workdir, "-P", "-F", "#{pane_id}"}
	if horizontal {
		args = append(args, "-h")
	}

	cmd := exec.Command("tmux", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to create pane: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// SendKeys sends keys to a tmux pane
func (m *TmuxManager) SendKeys(paneID string, keys string, enter bool) error {
	args := []string{"send-keys", "-t", paneID, keys}
	if enter {
		args = append(args, "Enter")
	}

	cmd := exec.Command("tmux", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to send keys: %s: %w", string(output), err)
	}
	return nil
}

// SpawnClaudeSession spawns a new Claude Code session in tmux
func (m *TmuxManager) SpawnClaudeSession(session *Session) error {
	// Determine if we need a new session or can use an existing one
	sessionName := m.sessionPrefix + "-" + session.Name

	// Create tmux session if it doesn't exist
	checkCmd := exec.Command("tmux", "has-session", "-t", sessionName)
	if checkCmd.Run() != nil {
		// Session doesn't exist, create it
		if err := m.CreateSession(session.Name, session.Worktree); err != nil {
			return err
		}
	}

	// Build the Claude command
	claudeCmd := m.buildClaudeCommand(session)

	// Get the first pane
	paneID := sessionName + ":0.0"

	// Send the claude command
	if err := m.SendKeys(paneID, claudeCmd, true); err != nil {
		return err
	}

	// Update session with tmux info
	session.TmuxSession = sessionName
	session.TmuxPane = paneID

	return nil
}

// buildClaudeCommand builds the opencode command with context
func (m *TmuxManager) buildClaudeCommand(session *Session) string {
	// Use opencode instead of claude
	cmd := "opencode"

	// Add the task as the initial prompt
	if session.Task != "" {
		// Escape single quotes in the task
		task := strings.ReplaceAll(session.Task, "'", "'\\''")
		cmd = fmt.Sprintf("opencode '%s'", task)
	}

	return cmd
}

// KillSession kills a tmux session
func (m *TmuxManager) KillSession(sessionName string) error {
	cmd := exec.Command("tmux", "kill-session", "-t", sessionName)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to kill session: %s: %w", string(output), err)
	}
	return nil
}

// KillPane kills a specific tmux pane
func (m *TmuxManager) KillPane(paneID string) error {
	cmd := exec.Command("tmux", "kill-pane", "-t", paneID)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to kill pane: %s: %w", string(output), err)
	}
	return nil
}

// ListSessions lists all architect-prefixed tmux sessions
func (m *TmuxManager) ListSessions() ([]string, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}")
	output, err := cmd.Output()
	if err != nil {
		return nil, nil // No sessions or tmux not running
	}

	var sessions []string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		name := scanner.Text()
		if strings.HasPrefix(name, m.sessionPrefix+"-") {
			sessions = append(sessions, name)
		}
	}

	return sessions, nil
}

// ListPanes lists all panes in a session
func (m *TmuxManager) ListPanes(sessionName string) ([]TmuxPane, error) {
	format := "#{session_name}|#{window_index}|#{pane_index}|#{pane_active}|#{pane_pid}|#{pane_current_command}|#{pane_current_path}"
	cmd := exec.Command("tmux", "list-panes", "-t", sessionName, "-F", format)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list panes: %w", err)
	}

	var panes []TmuxPane
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "|")
		if len(parts) != 7 {
			continue
		}

		var windowIdx, paneIdx int
		fmt.Sscanf(parts[1], "%d", &windowIdx)
		fmt.Sscanf(parts[2], "%d", &paneIdx)

		panes = append(panes, TmuxPane{
			Session: parts[0],
			Window:  windowIdx,
			Pane:    paneIdx,
			Active:  parts[3] == "1",
			Pid:     parts[4],
			Command: parts[5],
			Path:    parts[6],
		})
	}

	return panes, nil
}

// FocusPane focuses on a specific pane
func (m *TmuxManager) FocusPane(paneID string) error {
	cmd := exec.Command("tmux", "select-pane", "-t", paneID)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to focus pane: %s: %w", string(output), err)
	}
	return nil
}

// CapturePane captures the content of a pane
func (m *TmuxManager) CapturePane(paneID string, lines int) (string, error) {
	args := []string{"capture-pane", "-t", paneID, "-p"}
	if lines > 0 {
		args = append(args, "-S", fmt.Sprintf("-%d", lines))
	}

	cmd := exec.Command("tmux", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to capture pane: %w", err)
	}
	return string(output), nil
}

// GetPaneOutput gets recent output from a pane for activity detection
func (m *TmuxManager) GetPaneOutput(paneID string) (string, error) {
	return m.CapturePane(paneID, 50) // Last 50 lines
}
