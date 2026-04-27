package symbols

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Indexer handles batch indexing of codebase files using tree-sitter
type Indexer struct {
	parser   *Parser
	index    *Index
	rootPath string
}

// NewIndexer creates a new tree-sitter based indexer
func NewIndexer(rootPath string) (*Indexer, error) {
	idx, err := NewIndex(rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create index: %w", err)
	}

	return &Indexer{
		parser:   NewParser(),
		index:    idx,
		rootPath: rootPath,
	}, nil
}

// Close closes the indexer and its resources
func (i *Indexer) Close() error {
	return i.index.Close()
}

// Index returns the underlying symbol index
func (i *Indexer) Index() *Index {
	return i.index
}

// IndexAll indexes all supported files in the codebase
func (i *Indexer) IndexAll(progress func(current, total int)) error {
	files, err := i.scanFiles()
	if err != nil {
		return fmt.Errorf("failed to scan files: %w", err)
	}

	total := len(files)
	if progress != nil {
		progress(0, total)
	}

	// Process files with limited concurrency
	var wg sync.WaitGroup
	errChan := make(chan error, len(files))
	semaphore := make(chan struct{}, 8) // Limit concurrency

	for idx, file := range files {
		wg.Add(1)
		go func(f string, current int) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			if err := i.IndexFile(f); err != nil {
				// Log but continue
				fmt.Fprintf(os.Stderr, "Warning: failed to index %s: %v\n", f, err)
			}

			if progress != nil {
				progress(current+1, total)
			}
		}(file, idx)
	}

	wg.Wait()
	close(errChan)

	// Return first error if any
	for err := range errChan {
		return err
	}

	return nil
}

// IndexFile indexes a single file
func (i *Indexer) IndexFile(filePath string) error {
	// Make path relative if absolute
	relPath := filePath
	if filepath.IsAbs(filePath) {
		var err error
		relPath, err = filepath.Rel(i.rootPath, filePath)
		if err != nil {
			relPath = filePath
		}
	}

	fullPath := filepath.Join(i.rootPath, relPath)

	// Read file content
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Compute hash
	hash := fmt.Sprintf("%x", sha256.Sum256(content))[:16]

	// Check if file needs reindexing
	existingHash, err := i.index.GetFileHash(relPath)
	if err == nil && existingHash == hash {
		// File unchanged, skip
		return nil
	}

	// Parse file
	fileIndex, err := i.parser.ParseFile(fullPath)
	if err != nil {
		return fmt.Errorf("failed to parse file: %w", err)
	}

	// Use relative path in index
	fileIndex.FilePath = relPath

	// Store in index
	return i.index.IndexFile(fileIndex)
}

// IndexFiles indexes specific files (for delta updates)
func (i *Indexer) IndexFiles(filePaths []string) error {
	for _, path := range filePaths {
		if !IsSupported(path) {
			continue
		}
		if err := i.IndexFile(path); err != nil {
			// Log but continue
			fmt.Fprintf(os.Stderr, "Warning: failed to index %s: %v\n", path, err)
		}
	}
	return nil
}

// RemoveFiles removes files from the index
func (i *Indexer) RemoveFiles(filePaths []string) error {
	for _, path := range filePaths {
		// Make path relative
		relPath := path
		if filepath.IsAbs(path) {
			var err error
			relPath, err = filepath.Rel(i.rootPath, path)
			if err != nil {
				relPath = path
			}
		}
		if err := i.index.RemoveFile(relPath); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove %s: %v\n", path, err)
		}
	}
	return nil
}

// scanFiles finds all supported files in the codebase
func (i *Indexer) scanFiles() ([]string, error) {
	ignorePatterns := i.loadGitignore()

	// Always ignore these directories
	defaultIgnores := []string{
		".git",
		".architect",
		"node_modules",
		"vendor",
		"target",
		"dist",
		"build",
		".next",
		"__pycache__",
		".pytest_cache",
		".venv",
		"venv",
		".idea",
		".vscode",
		"coverage",
	}

	var files []string

	err := filepath.Walk(i.rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		// Skip ignored directories
		if info.IsDir() {
			name := info.Name()
			for _, ignore := range defaultIgnores {
				if name == ignore {
					return filepath.SkipDir
				}
			}

			// Check gitignore patterns
			relPath, _ := filepath.Rel(i.rootPath, path)
			if i.shouldIgnore(relPath, ignorePatterns) {
				return filepath.SkipDir
			}

			return nil
		}

		// Check if file is supported
		if !IsSupported(path) {
			return nil
		}

		// Check gitignore
		relPath, _ := filepath.Rel(i.rootPath, path)
		if i.shouldIgnore(relPath, ignorePatterns) {
			return nil
		}

		// Skip large files (> 1MB)
		if info.Size() > 1024*1024 {
			return nil
		}

		files = append(files, path)
		return nil
	})

	return files, err
}

// loadGitignore reads .gitignore patterns
func (i *Indexer) loadGitignore() []string {
	gitignorePath := filepath.Join(i.rootPath, ".gitignore")
	content, err := os.ReadFile(gitignorePath)
	if err != nil {
		return nil
	}

	var patterns []string
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}

	return patterns
}

// shouldIgnore checks if a path matches any ignore pattern
func (i *Indexer) shouldIgnore(relPath string, patterns []string) bool {
	for _, pattern := range patterns {
		// Simple pattern matching
		if strings.HasSuffix(pattern, "/") {
			// Directory pattern
			if strings.HasPrefix(relPath, strings.TrimSuffix(pattern, "/")) {
				return true
			}
		} else if strings.Contains(pattern, "*") {
			// Glob pattern - simple check
			if matched, _ := filepath.Match(pattern, filepath.Base(relPath)); matched {
				return true
			}
		} else {
			// Exact match or prefix
			if relPath == pattern || strings.HasPrefix(relPath, pattern+"/") {
				return true
			}
			// Match against basename
			if filepath.Base(relPath) == pattern {
				return true
			}
		}
	}
	return false
}

// GetStats returns indexing statistics
func (i *Indexer) GetStats() (*IndexStats, error) {
	return i.index.GetStats()
}

// Search searches for symbols
func (i *Indexer) Search(query string, limit int) ([]SearchResult, error) {
	return i.index.Search(query, limit)
}

// SearchByKind searches for symbols of a specific kind
func (i *Indexer) SearchByKind(kind SymbolKind, limit int) ([]SearchResult, error) {
	return i.index.SearchByKind(kind, limit)
}

// GetFileSymbols returns all symbols in a file
func (i *Indexer) GetFileSymbols(filePath string) ([]Symbol, error) {
	return i.index.GetFileSymbols(filePath)
}

// FindReferences finds files that reference a given import path
func (i *Indexer) FindReferences(importPath string) ([]string, error) {
	return i.index.FindReferences(importPath)
}

// GetAllFiles returns all indexed file paths
func (i *Indexer) GetAllFiles() ([]string, error) {
	return i.index.GetAllFiles()
}
