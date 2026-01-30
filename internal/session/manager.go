package session

import (
	"fmt"
	"sync"
	"time"

	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
)

// Manager orchestrates Claude Code sessions
type Manager struct {
	mu sync.RWMutex

	store    *Store
	worktree *WorktreeManager
	tmux     *TmuxManager
	context  *ContextBuilder

	system   *model.System
	index    *index.Index
	rootPath string
	dataDir  string

	// Callbacks for session events
	onSessionStart  func(*Session)
	onSessionUpdate func(*Session)
	onSessionEnd    func(*Session)
}

// NewManager creates a new session manager
func NewManager(rootPath, dataDir string, system *model.System, idx *index.Index) *Manager {
	return &Manager{
		store:    NewStore(dataDir),
		worktree: NewWorktreeManager(rootPath),
		tmux:     NewTmuxManager("architect"),
		context:  NewContextBuilder(system, idx, rootPath),
		system:   system,
		index:    idx,
		rootPath: rootPath,
		dataDir:  dataDir,
	}
}

// SetCallbacks sets the event callbacks
func (m *Manager) SetCallbacks(onStart, onUpdate, onEnd func(*Session)) {
	m.onSessionStart = onStart
	m.onSessionUpdate = onUpdate
	m.onSessionEnd = onEnd
}

// UpdateSystemData updates the system and index data
func (m *Manager) UpdateSystemData(system *model.System, idx *index.Index) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.system = system
	m.index = idx
	m.context = NewContextBuilder(system, idx, m.rootPath)
}

// Load loads existing sessions from disk
func (m *Manager) Load() error {
	return m.store.Load()
}

// CreateSession creates a new Claude session
func (m *Manager) CreateSession(name, branch, baseBranch, task string, components []string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if session name already exists
	if _, exists := m.store.GetByName(name); exists {
		return nil, fmt.Errorf("session with name '%s' already exists", name)
	}

	// Determine worktree path
	worktreePath := m.worktree.GetDefaultWorktreePath(name)

	// Create the worktree
	if err := m.worktree.Create(worktreePath, branch, baseBranch); err != nil {
		return nil, fmt.Errorf("failed to create worktree: %w", err)
	}

	// Create the session
	session := NewSession(name, worktreePath, branch, baseBranch, task, components)

	// Write context file to worktree
	if _, err := m.context.WriteContextFile(session); err != nil {
		// Non-fatal, just log
		fmt.Printf("Warning: failed to write context file: %v\n", err)
	}

	// Save to store
	if err := m.store.Add(session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	return session, nil
}

// StartSession starts a session in tmux
func (m *Manager) StartSession(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.store.Get(sessionID)
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	if session.Status != StatusPending {
		return fmt.Errorf("session is not in pending state: %s", session.Status)
	}

	// Check if tmux is available
	if !m.tmux.IsAvailable() {
		return fmt.Errorf("tmux is not available")
	}

	// Update status
	session.Status = StatusStarting
	session.LastActivity = time.Now()

	// Spawn in tmux
	if err := m.tmux.SpawnClaudeSession(session); err != nil {
		session.Status = StatusError
		session.Error = err.Error()
		m.store.Update(session)
		return fmt.Errorf("failed to spawn session: %w", err)
	}

	// Update status to working
	session.Status = StatusWorking
	if err := m.store.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	// Trigger callback
	if m.onSessionStart != nil {
		m.onSessionStart(session)
	}

	return nil
}

// PauseSession pauses a running session
func (m *Manager) PauseSession(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.store.Get(sessionID)
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	if session.Status != StatusWorking {
		return fmt.Errorf("session is not working: %s", session.Status)
	}

	// Send Ctrl+C to pause Claude
	if session.TmuxPane != "" {
		m.tmux.SendKeys(session.TmuxPane, "C-c", false)
	}

	session.Status = StatusPaused
	session.LastActivity = time.Now()

	if err := m.store.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	if m.onSessionUpdate != nil {
		m.onSessionUpdate(session)
	}

	return nil
}

// ResumeSession resumes a paused session
func (m *Manager) ResumeSession(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.store.Get(sessionID)
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	if session.Status != StatusPaused && session.Status != StatusIdle {
		return fmt.Errorf("session is not paused or idle: %s", session.Status)
	}

	session.Status = StatusWorking
	session.LastActivity = time.Now()

	if err := m.store.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	if m.onSessionUpdate != nil {
		m.onSessionUpdate(session)
	}

	return nil
}

// SendMessage sends a message to a session
func (m *Manager) SendMessage(sessionID, message string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.store.Get(sessionID)
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	if session.TmuxPane == "" {
		return fmt.Errorf("session has no tmux pane")
	}

	// Send the message to the tmux pane
	if err := m.tmux.SendKeys(session.TmuxPane, message, true); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	session.LastActivity = time.Now()
	session.Status = StatusWorking

	if err := m.store.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	if m.onSessionUpdate != nil {
		m.onSessionUpdate(session)
	}

	return nil
}

// KillSession terminates a session
func (m *Manager) KillSession(sessionID string, removeWorktree bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.store.Get(sessionID)
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	// Kill tmux session if it exists
	if session.TmuxSession != "" {
		m.tmux.KillSession(session.TmuxSession)
	}

	// Optionally remove worktree
	if removeWorktree && session.Worktree != "" {
		if err := m.worktree.Remove(session.Worktree, true); err != nil {
			fmt.Printf("Warning: failed to remove worktree: %v\n", err)
		}
	}

	// Update status
	session.Status = StatusDone
	session.LastActivity = time.Now()

	if err := m.store.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	// Trigger callback
	if m.onSessionEnd != nil {
		m.onSessionEnd(session)
	}

	return nil
}

// DeleteSession removes a session completely
func (m *Manager) DeleteSession(sessionID string, removeWorktree bool) error {
	// First kill if still running
	m.KillSession(sessionID, removeWorktree)

	m.mu.Lock()
	defer m.mu.Unlock()

	// Remove from store
	return m.store.Remove(sessionID)
}

// GetSession returns a session by ID
func (m *Manager) GetSession(sessionID string) (*Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.store.Get(sessionID)
}

// GetSessionByName returns a session by name
func (m *Manager) GetSessionByName(name string) (*Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.store.GetByName(name)
}

// ListSessions returns all sessions
func (m *Manager) ListSessions() []*Session {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.store.List()
}

// ListActiveSessions returns all active sessions
func (m *Manager) ListActiveSessions() []*Session {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.store.ListActive()
}

// ListSessionSummaries returns summaries of all sessions
func (m *Manager) ListSessionSummaries() []SessionSummary {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.store.ListSummaries()
}

// GetWorktrees returns all worktrees
func (m *Manager) GetWorktrees() ([]Worktree, error) {
	return m.worktree.List()
}

// MonitorSessions periodically checks session status
func (m *Manager) MonitorSessions(interval time.Duration, stop <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			m.checkSessionActivity()
		}
	}
}

// checkSessionActivity checks for activity in running sessions
func (m *Manager) checkSessionActivity() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, session := range m.store.ListActive() {
		if session.TmuxPane == "" {
			continue
		}

		// Try to detect if Claude is still running
		output, err := m.tmux.GetPaneOutput(session.TmuxPane)
		if err != nil {
			continue
		}

		// Simple heuristic: check if output changed or Claude prompt is visible
		// This is a basic implementation - could be enhanced
		_ = output

		// Update last activity
		session.LastActivity = time.Now()
		m.store.Update(session)

		if m.onSessionUpdate != nil {
			m.onSessionUpdate(session)
		}
	}
}

// GetSessionChanges gets file changes for a session's worktree
func (m *Manager) GetSessionChanges(sessionID string) (int, int, int, error) {
	session, ok := m.store.Get(sessionID)
	if !ok {
		return 0, 0, 0, fmt.Errorf("session not found")
	}

	return m.worktree.GetWorktreeStatus(session.Worktree)
}
