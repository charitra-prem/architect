package git

import (
	"bufio"
	"fmt"
	"os/exec"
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
