package discover

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// ProjectType represents the detected project structure
type ProjectType int

const (
	ProjectTypeUnknown ProjectType = iota
	ProjectTypeMonorepo            // Has apps/, packages/, or workspaces
	ProjectTypeRustWorkspace       // Has Cargo.toml with [workspace]
	ProjectTypeRustCrate           // Single Rust crate
	ProjectTypeNode                // Has package.json
	ProjectTypeGo                  // Has go.mod
	ProjectTypePython              // Has pyproject.toml or setup.py
	ProjectTypeMixed               // Multiple languages detected
)

func (pt ProjectType) String() string {
	switch pt {
	case ProjectTypeMonorepo:
		return "monorepo"
	case ProjectTypeRustWorkspace:
		return "rust-workspace"
	case ProjectTypeRustCrate:
		return "rust-crate"
	case ProjectTypeNode:
		return "node"
	case ProjectTypeGo:
		return "go"
	case ProjectTypePython:
		return "python"
	case ProjectTypeMixed:
		return "mixed"
	default:
		return "unknown"
	}
}

// ProjectInfo contains detected project information
type ProjectInfo struct {
	Type        ProjectType
	Name        string
	Description string
	RootDir     string
	Languages   []string

	// Monorepo-specific
	WorkspaceDirs []string // e.g., ["apps/*", "packages/*", "crates/*"]

	// Package manifest paths
	CargoTomls    []string
	PackageJsons  []string
	GoMods        []string
	PyProjects    []string
}

// DetectProject scans the root directory and detects the project type
func DetectProject(rootDir string) (*ProjectInfo, error) {
	info := &ProjectInfo{
		RootDir:   rootDir,
		Languages: []string{},
	}

	// Check for various project files
	hasCargoToml := fileExists(filepath.Join(rootDir, "Cargo.toml"))
	hasPackageJson := fileExists(filepath.Join(rootDir, "package.json"))
	hasGoMod := fileExists(filepath.Join(rootDir, "go.mod"))
	hasPyProject := fileExists(filepath.Join(rootDir, "pyproject.toml"))
	hasSetupPy := fileExists(filepath.Join(rootDir, "setup.py"))

	// Detect languages
	if hasCargoToml {
		info.Languages = append(info.Languages, "rust")
	}
	if hasPackageJson {
		info.Languages = append(info.Languages, "javascript")
	}
	if hasGoMod {
		info.Languages = append(info.Languages, "go")
	}
	if hasPyProject || hasSetupPy {
		info.Languages = append(info.Languages, "python")
	}

	// Check for monorepo indicators
	hasApps := dirExists(filepath.Join(rootDir, "apps"))
	hasPackages := dirExists(filepath.Join(rootDir, "packages"))
	hasCrates := dirExists(filepath.Join(rootDir, "crates"))
	hasPlugins := dirExists(filepath.Join(rootDir, "plugins"))

	// Detect workspace dirs
	if hasApps {
		info.WorkspaceDirs = append(info.WorkspaceDirs, "apps")
	}
	if hasPackages {
		info.WorkspaceDirs = append(info.WorkspaceDirs, "packages")
	}
	if hasCrates {
		info.WorkspaceDirs = append(info.WorkspaceDirs, "crates")
	}
	if hasPlugins {
		info.WorkspaceDirs = append(info.WorkspaceDirs, "plugins")
	}

	// Determine project type
	if len(info.WorkspaceDirs) > 0 || isNpmWorkspace(rootDir) || isCargoWorkspace(rootDir) {
		info.Type = ProjectTypeMonorepo
	} else if hasCargoToml && isCargoWorkspace(rootDir) {
		info.Type = ProjectTypeRustWorkspace
	} else if hasCargoToml {
		info.Type = ProjectTypeRustCrate
	} else if hasGoMod {
		info.Type = ProjectTypeGo
	} else if hasPackageJson {
		info.Type = ProjectTypeNode
	} else if hasPyProject || hasSetupPy {
		info.Type = ProjectTypePython
	} else if len(info.Languages) > 1 {
		info.Type = ProjectTypeMixed
	} else {
		info.Type = ProjectTypeUnknown
	}

	// Get project name and description
	info.Name, info.Description = getProjectMeta(rootDir, hasPackageJson, hasCargoToml, hasGoMod)

	// Scan for all package manifests
	info.CargoTomls = findFiles(rootDir, "Cargo.toml")
	info.PackageJsons = findFiles(rootDir, "package.json")
	info.GoMods = findFiles(rootDir, "go.mod")
	info.PyProjects = findFiles(rootDir, "pyproject.toml")

	return info, nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// dirExists checks if a directory exists
func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// isCargoWorkspace checks if Cargo.toml has [workspace] section
func isCargoWorkspace(rootDir string) bool {
	cargoPath := filepath.Join(rootDir, "Cargo.toml")
	data, err := os.ReadFile(cargoPath)
	if err != nil {
		return false
	}

	var cargo map[string]interface{}
	if err := toml.Unmarshal(data, &cargo); err != nil {
		return false
	}

	_, hasWorkspace := cargo["workspace"]
	return hasWorkspace
}

// isNpmWorkspace checks if package.json has workspaces field
func isNpmWorkspace(rootDir string) bool {
	pkgPath := filepath.Join(rootDir, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return false
	}

	var pkg map[string]interface{}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}

	_, hasWorkspaces := pkg["workspaces"]
	return hasWorkspaces
}

// getProjectMeta extracts project name and description from manifests
func getProjectMeta(rootDir string, hasPackageJson, hasCargoToml, hasGoMod bool) (name, description string) {
	// Try package.json first
	if hasPackageJson {
		if n, d := readPackageJson(filepath.Join(rootDir, "package.json")); n != "" {
			return n, d
		}
	}

	// Try Cargo.toml
	if hasCargoToml {
		if n, d := readCargoToml(filepath.Join(rootDir, "Cargo.toml")); n != "" {
			return n, d
		}
	}

	// Try go.mod
	if hasGoMod {
		if n := readGoMod(filepath.Join(rootDir, "go.mod")); n != "" {
			return n, ""
		}
	}

	// Fallback to directory name
	return filepath.Base(rootDir), ""
}

func readPackageJson(path string) (name, description string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", ""
	}

	var pkg struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", ""
	}

	return pkg.Name, pkg.Description
}

func readCargoToml(path string) (name, description string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", ""
	}

	var cargo struct {
		Package struct {
			Name        string `toml:"name"`
			Description string `toml:"description"`
		} `toml:"package"`
		Workspace struct {
			Package struct {
				Name        string `toml:"name"`
				Description string `toml:"description"`
			} `toml:"package"`
		} `toml:"workspace"`
	}
	if err := toml.Unmarshal(data, &cargo); err != nil {
		return "", ""
	}

	// Try workspace.package first, then package
	if cargo.Workspace.Package.Name != "" {
		return cargo.Workspace.Package.Name, cargo.Workspace.Package.Description
	}
	return cargo.Package.Name, cargo.Package.Description
}

func readGoMod(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			mod := strings.TrimPrefix(line, "module ")
			// Extract last part of module path as name
			parts := strings.Split(mod, "/")
			return parts[len(parts)-1]
		}
	}
	return ""
}

// findFiles recursively finds all files with the given name
func findFiles(rootDir, fileName string) []string {
	var files []string

	// Directories to skip
	skipDirs := map[string]bool{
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
		".venv":         true,
		"venv":          true,
		".virtualenv":   true,
	}

	filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// Skip excluded directories
		if info.IsDir() && skipDirs[info.Name()] {
			return filepath.SkipDir
		}

		// Match file name
		if !info.IsDir() && info.Name() == fileName {
			relPath, err := filepath.Rel(rootDir, path)
			if err != nil {
				relPath = path
			}
			files = append(files, relPath)
		}

		return nil
	})

	return files
}
