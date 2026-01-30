package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Status represents the current state of a session
type Status string

const (
	StatusPending  Status = "pending"  // Session created but not started
	StatusStarting Status = "starting" // Session is starting up
	StatusWorking  Status = "working"  // Session is actively working
	StatusIdle     Status = "idle"     // Session is idle/waiting for input
	StatusPaused   Status = "paused"   // Session is paused
	StatusError    Status = "error"    // Session encountered an error
	StatusDone     Status = "done"     // Session completed its task
)

// Session represents a Claude Code session
type Session struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`          // Human-readable name, e.g., "feature-auth"
	Worktree     string    `json:"worktree"`      // Path to git worktree
	Branch       string    `json:"branch"`        // Git branch name
	BaseBranch   string    `json:"base_branch"`   // Base branch (main/master)
	Status       Status    `json:"status"`        // Current session status
	Task         string    `json:"task"`          // The task/prompt given to Claude
	Context      []string  `json:"context"`       // Components Claude should know about
	TmuxSession  string    `json:"tmux_session"`  // Tmux session name
	TmuxPane     string    `json:"tmux_pane"`     // Tmux pane ID
	StartedAt    time.Time `json:"started_at"`    // When session started
	LastActivity time.Time `json:"last_activity"` // Last detected activity
	Error        string    `json:"error,omitempty"`
	Progress     *Progress `json:"progress,omitempty"`
}

// Progress tracks the progress of a Claude session
type Progress struct {
	Percent     int    `json:"percent"`
	CurrentStep string `json:"current_step"`
	Steps       []Step `json:"steps"`
}

// Step represents a single step in the task
type Step struct {
	Description string     `json:"description"`
	Status      string     `json:"status"` // pending, in_progress, done, skipped
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Change represents a file change made by a session
type Change struct {
	Path      string    `json:"path"`
	Status    string    `json:"status"` // A, M, D
	Additions int       `json:"additions"`
	Deletions int       `json:"deletions"`
	Timestamp time.Time `json:"timestamp"`
}

// SessionSummary is a lightweight view of a session for display
type SessionSummary struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Status       Status    `json:"status"`
	Branch       string    `json:"branch"`
	Task         string    `json:"task"`
	Progress     int       `json:"progress"` // Percent complete
	LastActivity time.Time `json:"last_activity"`
	ChangeCount  int       `json:"change_count"`
}

// ToSummary creates a lightweight summary of the session
func (s *Session) ToSummary() SessionSummary {
	progress := 0
	if s.Progress != nil {
		progress = s.Progress.Percent
	}
	return SessionSummary{
		ID:           s.ID,
		Name:         s.Name,
		Status:       s.Status,
		Branch:       s.Branch,
		Task:         s.Task,
		Progress:     progress,
		LastActivity: s.LastActivity,
	}
}

// IsActive returns true if the session is actively working
func (s *Session) IsActive() bool {
	return s.Status == StatusStarting || s.Status == StatusWorking
}

// IsTerminal returns true if the session is in a terminal state
func (s *Session) IsTerminal() bool {
	return s.Status == StatusDone || s.Status == StatusError
}

// NewSession creates a new session with the given parameters
func NewSession(name, worktree, branch, baseBranch, task string, context []string) *Session {
	return &Session{
		ID:           generateID(),
		Name:         name,
		Worktree:     worktree,
		Branch:       branch,
		BaseBranch:   baseBranch,
		Status:       StatusPending,
		Task:         task,
		Context:      context,
		StartedAt:    time.Now(),
		LastActivity: time.Now(),
	}
}

// generateID creates a unique session ID
func generateID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}

// Store manages persistence of sessions
type Store struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	dataDir  string
}

// NewStore creates a new session store
func NewStore(dataDir string) *Store {
	return &Store{
		sessions: make(map[string]*Session),
		dataDir:  dataDir,
	}
}

// Add adds a session to the store
func (s *Store) Add(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[session.ID] = session
	return s.persist(session)
}

// Get retrieves a session by ID
func (s *Store) Get(id string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[id]
	return session, ok
}

// GetByName retrieves a session by name
func (s *Store) GetByName(name string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, session := range s.sessions {
		if session.Name == name {
			return session, true
		}
	}
	return nil, false
}

// Update updates a session in the store
func (s *Store) Update(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[session.ID] = session
	return s.persist(session)
}

// Remove removes a session from the store
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, id)
	return s.removeFile(id)
}

// List returns all sessions
func (s *Store) List() []*Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions := make([]*Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		sessions = append(sessions, session)
	}
	return sessions
}

// ListActive returns all active sessions
func (s *Store) ListActive() []*Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions := make([]*Session, 0)
	for _, session := range s.sessions {
		if session.IsActive() {
			sessions = append(sessions, session)
		}
	}
	return sessions
}

// ListSummaries returns summaries of all sessions
func (s *Store) ListSummaries() []SessionSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summaries := make([]SessionSummary, 0, len(s.sessions))
	for _, session := range s.sessions {
		summaries = append(summaries, session.ToSummary())
	}
	return summaries
}

// Load loads all sessions from disk
func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionsDir := filepath.Join(s.dataDir, "sessions")
	if _, err := os.Stat(sessionsDir); os.IsNotExist(err) {
		return nil // No sessions directory yet
	}

	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return fmt.Errorf("failed to read sessions directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(sessionsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue // Skip files we can't read
		}

		var session Session
		if err := json.Unmarshal(data, &session); err != nil {
			continue // Skip invalid JSON
		}

		s.sessions[session.ID] = &session
	}

	return nil
}

// persist saves a session to disk
func (s *Store) persist(session *Session) error {
	sessionsDir := filepath.Join(s.dataDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0755); err != nil {
		return fmt.Errorf("failed to create sessions directory: %w", err)
	}

	path := filepath.Join(sessionsDir, session.ID+".json")
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// removeFile removes a session file from disk
func (s *Store) removeFile(id string) error {
	path := filepath.Join(s.dataDir, "sessions", id+".json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove session file: %w", err)
	}
	return nil
}
