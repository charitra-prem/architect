package daemon

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/chati/architect/internal/state"
)

// Watcher monitors file system changes
type Watcher struct {
	rootDir   string
	state     *state.Store
	fsWatcher *fsnotify.Watcher
	events    chan<- Event

	// Debouncing
	debounceDelay time.Duration
	pending       map[string]time.Time
	ticker        *time.Ticker

	stopCh chan struct{}
}

// NewWatcher creates a new file watcher
func NewWatcher(rootDir string, state *state.Store, events chan<- Event) (*Watcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}

	return &Watcher{
		rootDir:       rootDir,
		state:         state,
		fsWatcher:     fsWatcher,
		events:        events,
		debounceDelay: 500 * time.Millisecond,
		pending:       make(map[string]time.Time),
		stopCh:        make(chan struct{}),
	}, nil
}

// Start begins watching for file changes
func (w *Watcher) Start() error {
	// Add directories to watch (recursively)
	if err := w.addWatchRecursive(w.rootDir); err != nil {
		return fmt.Errorf("failed to add watch: %w", err)
	}

	// Start debounce ticker
	w.ticker = time.NewTicker(w.debounceDelay)

	go w.watchLoop()
	go w.debounceLoop()

	log.Printf("File watcher started for %s", w.rootDir)
	return nil
}

// Stop stops the watcher
func (w *Watcher) Stop() {
	close(w.stopCh)
	w.ticker.Stop()
	w.fsWatcher.Close()
	log.Println("File watcher stopped")
}

func (w *Watcher) watchLoop() {
	for {
		select {
		case <-w.stopCh:
			return

		case event, ok := <-w.fsWatcher.Events:
			if !ok {
				return
			}

			// Ignore directories and non-source files
			if w.shouldIgnore(event.Name) {
				continue
			}

			// Record pending change
			if event.Op&fsnotify.Write == fsnotify.Write ||
				event.Op&fsnotify.Create == fsnotify.Create ||
				event.Op&fsnotify.Remove == fsnotify.Remove {

				w.pending[event.Name] = time.Now()
			}

		case err, ok := <-w.fsWatcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)
		}
	}
}

func (w *Watcher) debounceLoop() {
	for {
		select {
		case <-w.stopCh:
			return

		case <-w.ticker.C:
			// Process pending changes
			now := time.Now()
			var toProcess []string

			for path, timestamp := range w.pending {
				if now.Sub(timestamp) >= w.debounceDelay {
					toProcess = append(toProcess, path)
					delete(w.pending, path)
				}
			}

			// Process changes
			for _, path := range toProcess {
				w.processFileChange(path)
			}
		}
	}
}

func (w *Watcher) processFileChange(path string) {
	// Convert to relative path
	relPath, err := filepath.Rel(w.rootDir, path)
	if err != nil {
		relPath = path
	}

	// Record in state
	w.state.RecordFileChange(relPath)

	// Emit event
	w.events <- Event{
		Type: EventFileChanged,
		Data: FileChangedEventData{
			Path: relPath,
		},
	}

	log.Printf("File changed: %s", relPath)
}

func (w *Watcher) addWatchRecursive(root string) error {
	// Directories to exclude
	excludeDirs := map[string]bool{
		"node_modules":  true,
		".git":          true,
		"target":        true,
		"dist":          true,
		"build":         true,
		".next":         true,
		"coverage":      true,
		".turbo":        true,
		"__pycache__":   true,
		".pytest_cache": true,
		"vendor":        true,
	}

	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			return nil
		}

		// Skip excluded directories
		dirName := info.Name()
		if excludeDirs[dirName] {
			return filepath.SkipDir
		}

		// Add watch
		if err := w.fsWatcher.Add(path); err != nil {
			log.Printf("Warning: failed to watch %s: %v", path, err)
		}

		return nil
	})
}

func (w *Watcher) shouldIgnore(path string) bool {
	// Check if directory
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		return true
	}

	// Check file extension
	ext := filepath.Ext(path)
	validExts := map[string]bool{
		".rs":   true,
		".ts":   true,
		".tsx":  true,
		".js":   true,
		".jsx":  true,
		".go":   true,
		".py":   true,
		".toml": true,
		".json": true,
		".yaml": true,
		".yml":  true,
	}

	// Ignore if not a valid extension
	if !validExts[ext] {
		return true
	}

	// Ignore hidden files and temp files
	name := filepath.Base(path)
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
		return true
	}

	return false
}
