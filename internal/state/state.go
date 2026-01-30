package state

import (
	"sync"
	"time"

	"github.com/chati/architect/internal/claude"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
)

// Store manages the daemon's state
type Store struct {
	mu sync.RWMutex

	system   *model.System
	index    *index.Index
	diff     *git.DiffResult
	analysis *claude.DiffAnalysis

	rootDir         string
	diffBase        string
	diffHead        string
	lastIndexed     time.Time
	lastDiffHash    string
	analysisLoading bool
	fileChanges     []FileChange
	maxChanges      int // Keep last N changes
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

// GetAnalysis returns the current analysis
func (s *Store) GetAnalysis() *claude.DiffAnalysis {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.analysis
}

// SetAnalysis sets the current analysis
func (s *Store) SetAnalysis(analysis *claude.DiffAnalysis) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.analysis = analysis
	if analysis != nil {
		s.lastDiffHash = analysis.DiffHash
	}
}

// IsAnalysisStale returns true if analysis needs to be regenerated
func (s *Store) IsAnalysisStale() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.diff == nil {
		return false // No diff, no analysis needed
	}

	currentHash := claude.HashDiff(s.diff)
	return s.lastDiffHash != currentHash
}

// IsAnalysisLoading returns true if analysis is currently being generated
func (s *Store) IsAnalysisLoading() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.analysisLoading
}

// SetAnalysisLoading sets the analysis loading state
func (s *Store) SetAnalysisLoading(loading bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.analysisLoading = loading
}

// InvalidateAnalysis clears the current analysis
func (s *Store) InvalidateAnalysis() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.analysis = nil
	s.lastDiffHash = ""
}
