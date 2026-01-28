package state

import (
	"sync"
	"time"

	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
)

// Store manages the daemon's state
type Store struct {
	mu sync.RWMutex

	system *model.System
	index  *index.Index
	diff   *git.DiffResult

	rootDir      string
	diffBase     string
	diffHead     string
	lastIndexed  time.Time
	fileChanges  []FileChange
	maxChanges   int // Keep last N changes
}

// FileChange represents a detected file change
type FileChange struct {
	Path      string
	Timestamp time.Time
	Domain    string
	Component string
	Layer     string
}

// NewStore creates a new state store
func NewStore(rootDir string) *Store {
	return &Store{
		rootDir:     rootDir,
		diffBase:    "main",
		diffHead:    "HEAD",
		maxChanges:  100, // Keep last 100 changes
		fileChanges: make([]FileChange, 0),
	}
}

// LoadSystem loads the system definition
func (s *Store) LoadSystem(sys *model.System) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.system = sys
}

// LoadIndex loads the index
func (s *Store) LoadIndex(idx *index.Index) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.index = idx
	s.lastIndexed = time.Now()
}

// GetSystem returns a copy of the system (read-only)
func (s *Store) GetSystem() *model.System {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.system
}

// GetIndex returns a copy of the index (read-only)
func (s *Store) GetIndex() *index.Index {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.index
}

// RecordFileChange records a file change event
func (s *Store) RecordFileChange(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Look up file in index
	domain := ""
	component := ""
	layer := ""

	if s.index != nil {
		if fileInfo, ok := s.index.Files[path]; ok {
			domain = fileInfo.Domain
			component = fileInfo.Component
			layer = fileInfo.Layer
		}
	}

	change := FileChange{
		Path:      path,
		Timestamp: time.Now(),
		Domain:    domain,
		Component: component,
		Layer:     layer,
	}

	s.fileChanges = append(s.fileChanges, change)

	// Keep only last N changes
	if len(s.fileChanges) > s.maxChanges {
		s.fileChanges = s.fileChanges[len(s.fileChanges)-s.maxChanges:]
	}
}

// GetRecentChanges returns recent file changes
func (s *Store) GetRecentChanges(limit int) []FileChange {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 || limit > len(s.fileChanges) {
		limit = len(s.fileChanges)
	}

	// Return last N changes
	start := len(s.fileChanges) - limit
	if start < 0 {
		start = 0
	}

	changes := make([]FileChange, limit)
	copy(changes, s.fileChanges[start:])
	return changes
}

// GetRootDir returns the project root directory
func (s *Store) GetRootDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rootDir
}

// GetDiff returns the current diff (recalculated fresh each time)
func (s *Store) GetDiff() *git.DiffResult {
	// Recalculate diff on each request for real-time updates
	diff, err := git.GetDiff(s.rootDir, s.diffBase, s.diffHead, s.index)
	if err != nil {
		// Return cached diff on error
		s.mu.RLock()
		defer s.mu.RUnlock()
		return s.diff
	}

	// Update cache
	s.mu.Lock()
	s.diff = diff
	s.mu.Unlock()

	return diff
}

// UpdateDiff recalculates and stores the diff
func (s *Store) UpdateDiff() error {
	diff, err := git.GetDiff(s.rootDir, s.diffBase, s.diffHead, s.index)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.diff = diff
	return nil
}
