package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chati/architect/internal/index"
)

// FileDiff represents a diff for a single file
type FileDiff struct {
	Path      string `json:"path"`
	Status    string `json:"status"` // A, M, D, R
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Domain    string `json:"domain,omitempty"`
	Component string `json:"component,omitempty"`
	Layer     string `json:"layer,omitempty"`
}

// DiffResult represents the result of a git diff
type DiffResult struct {
	Base    string     `json:"base"`
	Head    string     `json:"head"`
	Changes []FileDiff `json:"changes"`
}

// GetDiff gets the diff between base and head, plus staged changes, mapped to components
func GetDiff(rootPath string, base string, head string, idx *index.Index) (*DiffResult, error) {
	return GetDiffWithIgnore(rootPath, base, head, idx, nil)
}

// GetDiffWithIgnore gets the diff with custom ignore patterns
func GetDiffWithIgnore(rootPath string, base string, head string, idx *index.Index, ignorePatterns []string) (*DiffResult, error) {
	if base == "" {
		base = "main"
	}
	if head == "" {
		head = "HEAD"
	}

	result := &DiffResult{
		Base:    base,
		Head:    head,
		Changes: []FileDiff{},
	}

	// Track files we've already seen to avoid duplicates
	seenFiles := make(map[string]bool)

	// FIRST: Get staged changes only
	cmd := exec.Command("git", "diff", "--cached", "--name-status")
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(output)))
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				continue
			}

			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}

			status := parts[0]
			path := parts[1]

			// Skip .architect directory
			if strings.HasPrefix(path, ".architect/") {
				continue
			}

			// Check ignore patterns
			if shouldIgnore(path, ignorePatterns) {
				continue
			}

			// Get stats for this file
			additions, deletions := getStagedStats(rootPath, path, status)

			fileDiff := FileDiff{
				Path:      path,
				Status:    status,
				Additions: additions,
				Deletions: deletions,
			}

			// Map file to component using index
			if idx != nil {
				if fileInfo, ok := idx.Files[path]; ok {
					fileDiff.Domain = fileInfo.Domain
					fileDiff.Component = fileInfo.Component
					fileDiff.Layer = fileInfo.Layer
				}
			}

			result.Changes = append(result.Changes, fileDiff)
			seenFiles[path] = true
		}
	}

	// SECOND: Get committed changes between branches (only if not already in working dir)
	cmd = exec.Command("git", "diff", "--name-status", base+"..."+head)
	cmd.Dir = rootPath
	output, err = cmd.Output()
	if err != nil {
		// If diff fails, try without ... (might not be on a branch)
		cmd = exec.Command("git", "diff", "--name-status", base, head)
		cmd.Dir = rootPath
		output, err = cmd.Output()
	}

	if err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(output)))
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				continue
			}

			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}

			status := parts[0]
			path := parts[1]

			// Skip if already seen in working directory
			if seenFiles[path] {
				continue
			}

			// Skip .architect directory
			if strings.HasPrefix(path, ".architect/") {
				continue
			}

			// Check ignore patterns
			if shouldIgnore(path, ignorePatterns) {
				continue
			}

			// Get stats for this file
			additions, deletions := getFileStats(rootPath, base, head, path)

			fileDiff := FileDiff{
				Path:      path,
				Status:    status,
				Additions: additions,
				Deletions: deletions,
			}

			// Map file to component using index
			if idx != nil {
				if fileInfo, ok := idx.Files[path]; ok {
					fileDiff.Domain = fileInfo.Domain
					fileDiff.Component = fileInfo.Component
					fileDiff.Layer = fileInfo.Layer
				}
			}

			result.Changes = append(result.Changes, fileDiff)
		}
	}

	return result, nil
}

// shouldIgnore checks if a path matches any ignore pattern
func shouldIgnore(path string, patterns []string) bool {
	for _, pattern := range patterns {
		// Try exact match first
		if path == pattern {
			return true
		}

		// Try glob match
		matched, err := filepath.Match(pattern, path)
		if err == nil && matched {
			return true
		}

		// Try prefix match for patterns like ".specs/**/*"
		if len(pattern) > 4 && pattern[len(pattern)-4:] == "/**/*" {
			prefix := pattern[:len(pattern)-4]
			if len(path) >= len(prefix) && path[:len(prefix)+1] == prefix+"/" {
				return true
			}
		}

		// Try simple prefix for patterns like ".specs/"
		if len(pattern) > 0 && pattern[len(pattern)-1] == '/' {
			prefix := pattern[:len(pattern)-1]
			if len(path) > len(prefix) && path[:len(prefix)+1] == prefix+"/" {
				return true
			}
		}
	}
	return false
}

// getStagedStats gets addition/deletion counts for staged changes
func getStagedStats(rootPath, path, status string) (int, int) {
	// Use git diff --cached to get staged changes only
	cmd := exec.Command("git", "diff", "--cached", "--numstat", "--", path)
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return 0, 0
	}

	line := strings.TrimSpace(string(output))
	if line == "" {
		return 0, 0
	}

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return 0, 0
	}

	additions, _ := strconv.Atoi(parts[0])
	deletions, _ := strconv.Atoi(parts[1])

	return additions, deletions
}

// getFileStats gets addition/deletion counts for a specific file
func getFileStats(rootPath, base, head, path string) (int, int) {
	cmd := exec.Command("git", "diff", "--numstat", base+"..."+head, "--", path)
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		// Try without ...
		cmd = exec.Command("git", "diff", "--numstat", base, head, "--", path)
		cmd.Dir = rootPath
		output, err = cmd.Output()
		if err != nil {
			return 0, 0
		}
	}

	line := strings.TrimSpace(string(output))
	if line == "" {
		return 0, 0
	}

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return 0, 0
	}

	additions, _ := strconv.Atoi(parts[0])
	deletions, _ := strconv.Atoi(parts[1])

	return additions, deletions
}

// GetCurrentBranch gets the current git branch name
func GetCurrentBranch(rootPath string) (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// GetDefaultBranch tries to get the default branch (main or master)
func GetDefaultBranch(rootPath string) (string, error) {
	// Try main first
	cmd := exec.Command("git", "rev-parse", "--verify", "main")
	cmd.Dir = rootPath
	if err := cmd.Run(); err == nil {
		return "main", nil
	}

	// Try master
	cmd = exec.Command("git", "rev-parse", "--verify", "master")
	cmd.Dir = rootPath
	if err := cmd.Run(); err == nil {
		return "master", nil
	}

	return "", fmt.Errorf("could not determine default branch")
}

// Commit represents a git commit with its changes
type Commit struct {
	Hash      string     `json:"hash"`
	ShortHash string     `json:"short_hash"`
	Author    string     `json:"author"`
	Email     string     `json:"email"`
	Date      string     `json:"date"`
	Message   string     `json:"message"`
	Changes   []FileDiff `json:"changes"`
}

// GetCommitHistory gets the commit history between base and head
func GetCommitHistory(rootPath, base, head string, idx *index.Index) ([]Commit, error) {
	if base == "" {
		base = "main"
	}
	if head == "" {
		head = "HEAD"
	}

	// Get commit list with format: hash|short_hash|author|email|date|message
	format := "%H|%h|%an|%ae|%ci|%s"
	cmd := exec.Command("git", "log", "--format="+format, base+".."+head)
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		// Try without .. (might be comparing refs)
		cmd = exec.Command("git", "log", "--format="+format, "-20", head)
		cmd.Dir = rootPath
		output, err = cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("failed to get commit history: %w", err)
		}
	}

	var commits []Commit
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "|", 6)
		if len(parts) != 6 {
			continue
		}

		commit := Commit{
			Hash:      parts[0],
			ShortHash: parts[1],
			Author:    parts[2],
			Email:     parts[3],
			Date:      parts[4],
			Message:   parts[5],
		}

		// Get changes for this commit
		commit.Changes = getCommitChanges(rootPath, commit.Hash, idx)
		commits = append(commits, commit)
	}

	return commits, nil
}

// getCommitChanges gets the file changes for a specific commit
func getCommitChanges(rootPath, hash string, idx *index.Index) []FileDiff {
	cmd := exec.Command("git", "diff-tree", "--no-commit-id", "--name-status", "-r", hash)
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	var changes []FileDiff
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		status := parts[0]
		path := parts[1]

		// Skip .architect directory
		if strings.HasPrefix(path, ".architect/") {
			continue
		}

		// Get stats
		additions, deletions := getCommitFileStats(rootPath, hash, path)

		change := FileDiff{
			Path:      path,
			Status:    status,
			Additions: additions,
			Deletions: deletions,
		}

		// Map to component
		if idx != nil {
			if fileInfo, ok := idx.Files[path]; ok {
				change.Domain = fileInfo.Domain
				change.Component = fileInfo.Component
				change.Layer = fileInfo.Layer
			}
		}

		changes = append(changes, change)
	}

	return changes
}

// getCommitFileStats gets addition/deletion counts for a file in a specific commit
func getCommitFileStats(rootPath, hash, path string) (int, int) {
	cmd := exec.Command("git", "diff-tree", "--numstat", "-r", hash, "--", path)
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return 0, 0
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) >= 3 && strings.HasSuffix(line, path) {
			additions, _ := strconv.Atoi(parts[0])
			deletions, _ := strconv.Atoi(parts[1])
			return additions, deletions
		}
	}

	return 0, 0
}

// GetUncommittedChanges gets uncommitted changes (staged + unstaged)
func GetUncommittedChanges(rootPath string, idx *index.Index) []FileDiff {
	var changes []FileDiff
	seenFiles := make(map[string]bool)

	// Get staged changes
	cmd := exec.Command("git", "diff", "--cached", "--name-status")
	cmd.Dir = rootPath
	if output, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(output)))
		for scanner.Scan() {
			line := scanner.Text()
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}

			status := parts[0]
			path := parts[1]

			if strings.HasPrefix(path, ".architect/") {
				continue
			}

			additions, deletions := getStagedStats(rootPath, path, status)

			change := FileDiff{
				Path:      path,
				Status:    status,
				Additions: additions,
				Deletions: deletions,
			}

			if idx != nil {
				if fileInfo, ok := idx.Files[path]; ok {
					change.Domain = fileInfo.Domain
					change.Component = fileInfo.Component
					change.Layer = fileInfo.Layer
				}
			}

			changes = append(changes, change)
			seenFiles[path] = true
		}
	}

	// Get unstaged changes
	cmd = exec.Command("git", "diff", "--name-status")
	cmd.Dir = rootPath
	if output, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(output)))
		for scanner.Scan() {
			line := scanner.Text()
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}

			path := parts[1]
			if seenFiles[path] {
				continue
			}

			status := parts[0]
			if strings.HasPrefix(path, ".architect/") {
				continue
			}

			change := FileDiff{
				Path:   path,
				Status: status,
			}

			if idx != nil {
				if fileInfo, ok := idx.Files[path]; ok {
					change.Domain = fileInfo.Domain
					change.Component = fileInfo.Component
					change.Layer = fileInfo.Layer
				}
			}

			changes = append(changes, change)
		}
	}

	return changes
}
