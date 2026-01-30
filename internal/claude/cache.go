package claude

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chati/architect/internal/git"
)

// AnalysisCache tracks when analysis was last run and for what diff
type AnalysisCache struct {
	LastDiffHash    string    `json:"last_diff_hash"`
	LastAnalyzed    time.Time `json:"last_analyzed"`
	DomainsAnalyzed []string  `json:"domains_analyzed"`
	Version         int       `json:"analysis_version"`
}

const (
	CacheVersion    = 1
	AnalysisDir     = "analysis"
	CacheFile       = "cache.json"
	SummaryFile     = "summary.md"
	DomainsDir      = "domains"
)

// HashDiff computes a hash of the diff to detect changes
func HashDiff(diff *git.DiffResult) string {
	if diff == nil || len(diff.Changes) == 0 {
		return "empty"
	}

	h := sha256.New()
	// Include base and head in hash
	h.Write([]byte(diff.Base))
	h.Write([]byte(diff.Head))

	// Hash each change
	for _, change := range diff.Changes {
		h.Write([]byte(change.Path))
		h.Write([]byte(change.Status))
		// Include line counts to detect content changes
		h.Write([]byte(fmt.Sprintf("%d:%d", change.Additions, change.Deletions)))
	}

	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}

// GetAnalysisDir returns the path to the analysis directory
func GetAnalysisDir(rootPath string) string {
	return filepath.Join(rootPath, ".architect", AnalysisDir)
}

// GetDomainsDir returns the path to the domains analysis directory
func GetDomainsDir(rootPath string) string {
	return filepath.Join(GetAnalysisDir(rootPath), DomainsDir)
}

// LoadCache loads the analysis cache from disk
func LoadCache(rootPath string) (*AnalysisCache, error) {
	cachePath := filepath.Join(GetAnalysisDir(rootPath), CacheFile)

	data, err := os.ReadFile(cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty cache if file doesn't exist
			return &AnalysisCache{Version: CacheVersion}, nil
		}
		return nil, fmt.Errorf("failed to read cache: %w", err)
	}

	var cache AnalysisCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, fmt.Errorf("failed to parse cache: %w", err)
	}

	return &cache, nil
}

// Save writes the cache to disk
func (c *AnalysisCache) Save(rootPath string) error {
	analysisDir := GetAnalysisDir(rootPath)
	if err := os.MkdirAll(analysisDir, 0755); err != nil {
		return fmt.Errorf("failed to create analysis dir: %w", err)
	}

	cachePath := filepath.Join(analysisDir, CacheFile)

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cache: %w", err)
	}

	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write cache: %w", err)
	}

	return nil
}

// IsStale returns true if the cache is stale for the given diff
func (c *AnalysisCache) IsStale(currentDiffHash string) bool {
	// Stale if hash doesn't match
	if c.LastDiffHash != currentDiffHash {
		return true
	}

	// Stale if version mismatch
	if c.Version != CacheVersion {
		return true
	}

	// Stale if never analyzed
	if c.LastAnalyzed.IsZero() {
		return true
	}

	return false
}

// Update updates the cache with new analysis info
func (c *AnalysisCache) Update(diffHash string, domains []string) {
	c.LastDiffHash = diffHash
	c.LastAnalyzed = time.Now()
	c.DomainsAnalyzed = domains
	c.Version = CacheVersion
}

// EnsureAnalysisDirs creates the analysis directory structure
func EnsureAnalysisDirs(rootPath string) error {
	dirs := []string{
		GetAnalysisDir(rootPath),
		GetDomainsDir(rootPath),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
	}

	return nil
}

// GetSummaryPath returns the path to the summary file
func GetSummaryPath(rootPath string) string {
	return filepath.Join(GetAnalysisDir(rootPath), SummaryFile)
}

// GetDomainAnalysisPath returns the path to a domain's analysis file
func GetDomainAnalysisPath(rootPath, domain string) string {
	return filepath.Join(GetDomainsDir(rootPath), domain+".md")
}

// LoadSummary loads the summary analysis from disk
func LoadSummary(rootPath string) (string, error) {
	data, err := os.ReadFile(GetSummaryPath(rootPath))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

// SaveSummary saves the summary analysis to disk
func SaveSummary(rootPath, content string) error {
	if err := EnsureAnalysisDirs(rootPath); err != nil {
		return err
	}
	return os.WriteFile(GetSummaryPath(rootPath), []byte(content), 0644)
}

// LoadDomainAnalysis loads a domain's analysis from disk
func LoadDomainAnalysis(rootPath, domain string) (string, error) {
	data, err := os.ReadFile(GetDomainAnalysisPath(rootPath, domain))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

// SaveDomainAnalysis saves a domain's analysis to disk
func SaveDomainAnalysis(rootPath, domain, content string) error {
	if err := EnsureAnalysisDirs(rootPath); err != nil {
		return err
	}
	return os.WriteFile(GetDomainAnalysisPath(rootPath, domain), []byte(content), 0644)
}

// ClearAnalysis removes all analysis files
func ClearAnalysis(rootPath string) error {
	analysisDir := GetAnalysisDir(rootPath)
	if err := os.RemoveAll(analysisDir); err != nil {
		return fmt.Errorf("failed to clear analysis: %w", err)
	}
	return nil
}
