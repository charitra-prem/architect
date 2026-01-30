package session

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Worktree represents a git worktree
type Worktree struct {
	Path     string `json:"path"`
	Branch   string `json:"branch"`
	Commit   string `json:"commit"`
	IsMain   bool   `json:"is_main"` // True if this is the main worktree
	IsBare   bool   `json:"is_bare"` // True if this is a bare repo
	Detached bool   `json:"detached"`
}

// WorktreeManager handles git worktree operations
type WorktreeManager struct {
	rootPath string // Main repository path
}

// NewWorktreeManager creates a new worktree manager
func NewWorktreeManager(rootPath string) *WorktreeManager {
	return &WorktreeManager{rootPath: rootPath}
}

// List returns all worktrees for the repository
func (m *WorktreeManager) List() ([]Worktree, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	cmd.Dir = m.rootPath
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	return m.parseWorktreeList(string(output))
}

// parseWorktreeList parses the porcelain output of git worktree list
func (m *WorktreeManager) parseWorktreeList(output string) ([]Worktree, error) {
	var worktrees []Worktree
	var current *Worktree

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "worktree ") {
			if current != nil {
				worktrees = append(worktrees, *current)
			}
			current = &Worktree{
				Path: strings.TrimPrefix(line, "worktree "),
			}
		} else if current != nil {
			if strings.HasPrefix(line, "HEAD ") {
				current.Commit = strings.TrimPrefix(line, "HEAD ")
			} else if strings.HasPrefix(line, "branch ") {
				branch := strings.TrimPrefix(line, "branch ")
				// Remove refs/heads/ prefix
				current.Branch = strings.TrimPrefix(branch, "refs/heads/")
			} else if line == "detached" {
				current.Detached = true
			} else if line == "bare" {
				current.IsBare = true
			}
		}
	}

	if current != nil {
		worktrees = append(worktrees, *current)
	}

	// Mark the first worktree as main (it's the main worktree)
	if len(worktrees) > 0 {
		worktrees[0].IsMain = true
	}

	return worktrees, scanner.Err()
}

// Create creates a new worktree with the given branch
func (m *WorktreeManager) Create(path, branch string, baseBranch string) error {
	// Ensure the parent directory exists
	parentDir := filepath.Dir(path)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("failed to create parent directory: %w", err)
	}

	// Check if branch exists
	checkCmd := exec.Command("git", "rev-parse", "--verify", branch)
	checkCmd.Dir = m.rootPath
	branchExists := checkCmd.Run() == nil

	var cmd *exec.Cmd
	if branchExists {
		// Branch exists, just add worktree
		cmd = exec.Command("git", "worktree", "add", path, branch)
	} else {
		// Create new branch from base
		if baseBranch == "" {
			baseBranch = "main"
		}
		cmd = exec.Command("git", "worktree", "add", "-b", branch, path, baseBranch)
	}

	cmd.Dir = m.rootPath
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create worktree: %s: %w", string(output), err)
	}

	return nil
}

// Remove removes a worktree
func (m *WorktreeManager) Remove(path string, force bool) error {
	args := []string{"worktree", "remove", path}
	if force {
		args = append(args, "--force")
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = m.rootPath
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to remove worktree: %s: %w", string(output), err)
	}

	return nil
}

// Prune removes stale worktree entries
func (m *WorktreeManager) Prune() error {
	cmd := exec.Command("git", "worktree", "prune")
	cmd.Dir = m.rootPath
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to prune worktrees: %s: %w", string(output), err)
	}

	return nil
}

// GetWorktreeByPath finds a worktree by its path
func (m *WorktreeManager) GetWorktreeByPath(path string) (*Worktree, error) {
	worktrees, err := m.List()
	if err != nil {
		return nil, err
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	for _, wt := range worktrees {
		wtAbs, err := filepath.Abs(wt.Path)
		if err != nil {
			continue
		}
		if wtAbs == absPath {
			return &wt, nil
		}
	}

	return nil, fmt.Errorf("worktree not found: %s", path)
}

// GetWorktreeByBranch finds a worktree by its branch name
func (m *WorktreeManager) GetWorktreeByBranch(branch string) (*Worktree, error) {
	worktrees, err := m.List()
	if err != nil {
		return nil, err
	}

	for _, wt := range worktrees {
		if wt.Branch == branch {
			return &wt, nil
		}
	}

	return nil, fmt.Errorf("no worktree found for branch: %s", branch)
}

// GetDefaultWorktreePath returns a suggested path for a new worktree
func (m *WorktreeManager) GetDefaultWorktreePath(name string) string {
	// Use sibling directory to main repo
	parentDir := filepath.Dir(m.rootPath)
	baseName := filepath.Base(m.rootPath)
	return filepath.Join(parentDir, baseName+"-"+name)
}

// IsValidWorktree checks if a path is a valid git worktree
func (m *WorktreeManager) IsValidWorktree(path string) bool {
	// Check for .git file (worktrees have a .git file pointing to main repo)
	gitPath := filepath.Join(path, ".git")
	info, err := os.Stat(gitPath)
	if err != nil {
		return false
	}

	// In a worktree, .git is a file, not a directory
	return !info.IsDir()
}

// GetWorktreeStatus returns git status for a worktree
func (m *WorktreeManager) GetWorktreeStatus(path string) (int, int, int, error) {
	// Get count of modified, added, deleted files
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to get status: %w", err)
	}

	var modified, added, deleted int
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 2 {
			continue
		}
		status := line[0:2]
		switch {
		case strings.Contains(status, "M"):
			modified++
		case strings.Contains(status, "A"):
			added++
		case strings.Contains(status, "D"):
			deleted++
		case status == "??":
			added++ // Untracked counts as added
		}
	}

	return modified, added, deleted, nil
}
