package claude

import (
	"context"
	"fmt"
	"sync"

	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

// DiffAnalysis holds the complete analysis result
type DiffAnalysis struct {
	Summary         string                     `json:"summary"`
	DomainAnalyses  map[string]*DomainAnalysis `json:"domain_analyses"`
	DiffHash        string                     `json:"diff_hash"`
	AffectedDomains []string                   `json:"affected_domains"`
}

// DomainAnalysis holds analysis for a single domain
type DomainAnalysis struct {
	Domain  string `json:"domain"`
	Content string `json:"content"`
}

// Analyzer orchestrates diff analysis
type Analyzer struct {
	client   *Client
	rootPath string
}

// NewAnalyzer creates a new analyzer
func NewAnalyzer(rootPath string) *Analyzer {
	return &Analyzer{
		client:   NewClient(rootPath),
		rootPath: rootPath,
	}
}

// AnalyzeDiff performs full analysis of a diff
// Returns cached analysis if available and fresh, otherwise generates new analysis
func (a *Analyzer) AnalyzeDiff(ctx context.Context, diff *git.DiffResult, system *model.System, forceRefresh bool) (*DiffAnalysis, error) {
	if diff == nil || len(diff.Changes) == 0 {
		return &DiffAnalysis{
			Summary:         "No changes to analyze.",
			DomainAnalyses:  make(map[string]*DomainAnalysis),
			DiffHash:        "empty",
			AffectedDomains: []string{},
		}, nil
	}

	diffHash := HashDiff(diff)

	// Check cache unless force refresh
	if !forceRefresh {
		cache, err := LoadCache(a.rootPath)
		if err == nil && !cache.IsStale(diffHash) {
			// Load cached analysis
			analysis, err := a.loadCachedAnalysis(diffHash, cache.DomainsAnalyzed)
			if err == nil && analysis != nil {
				return analysis, nil
			}
			// If loading cached analysis fails, continue to regenerate
		}
	}

	// Generate new analysis
	return a.generateAnalysis(ctx, diff, system, diffHash)
}

// loadCachedAnalysis loads analysis from disk
func (a *Analyzer) loadCachedAnalysis(diffHash string, domains []string) (*DiffAnalysis, error) {
	summary, err := LoadSummary(a.rootPath)
	if err != nil || summary == "" {
		return nil, fmt.Errorf("no cached summary")
	}

	domainAnalyses := make(map[string]*DomainAnalysis)
	for _, domain := range domains {
		content, err := LoadDomainAnalysis(a.rootPath, domain)
		if err == nil && content != "" {
			domainAnalyses[domain] = &DomainAnalysis{
				Domain:  domain,
				Content: content,
			}
		}
	}

	return &DiffAnalysis{
		Summary:         summary,
		DomainAnalyses:  domainAnalyses,
		DiffHash:        diffHash,
		AffectedDomains: domains,
	}, nil
}

// generateAnalysis generates fresh analysis using Claude
func (a *Analyzer) generateAnalysis(ctx context.Context, diff *git.DiffResult, system *model.System, diffHash string) (*DiffAnalysis, error) {
	// Check if Claude is available
	if !a.client.IsAvailable() {
		return nil, fmt.Errorf("claude CLI not available")
	}

	affectedDomains := GetAffectedDomains(diff)

	analysis := &DiffAnalysis{
		DomainAnalyses:  make(map[string]*DomainAnalysis),
		DiffHash:        diffHash,
		AffectedDomains: affectedDomains,
	}

	// Generate summary first
	summaryPrompt := BuildSummaryPrompt(system, diff)
	summary, err := a.client.AnalyzeWithContext(ctx, summaryPrompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate summary: %w", err)
	}
	analysis.Summary = summary

	// Save summary immediately
	if err := SaveSummary(a.rootPath, summary); err != nil {
		// Log but don't fail
		fmt.Printf("Warning: failed to save summary: %v\n", err)
	}

	// Generate per-domain analyses in parallel (with limit)
	if len(affectedDomains) > 0 {
		domainAnalyses, err := a.analyzeDomains(ctx, diff, system, affectedDomains)
		if err != nil {
			// Log but continue with what we have
			fmt.Printf("Warning: domain analysis partially failed: %v\n", err)
		}
		analysis.DomainAnalyses = domainAnalyses
	}

	// Update cache
	cache := &AnalysisCache{}
	cache.Update(diffHash, affectedDomains)
	if err := cache.Save(a.rootPath); err != nil {
		fmt.Printf("Warning: failed to save cache: %v\n", err)
	}

	return analysis, nil
}

// analyzeDomains analyzes multiple domains, with concurrency limit
func (a *Analyzer) analyzeDomains(ctx context.Context, diff *git.DiffResult, system *model.System, domains []string) (map[string]*DomainAnalysis, error) {
	results := make(map[string]*DomainAnalysis)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Limit concurrency to avoid overwhelming Claude
	semaphore := make(chan struct{}, 2)

	var firstErr error
	var errMu sync.Mutex

	for _, domain := range domains {
		wg.Add(1)
		go func(domain string) {
			defer wg.Done()

			// Acquire semaphore
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				return
			}

			// Generate domain analysis
			prompt := BuildDomainPrompt(system, diff, domain)
			if prompt == "" {
				return
			}

			content, err := a.client.AnalyzeWithContext(ctx, prompt)
			if err != nil {
				errMu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("domain %s: %w", domain, err)
				}
				errMu.Unlock()
				return
			}

			// Save to disk
			if err := SaveDomainAnalysis(a.rootPath, domain, content); err != nil {
				fmt.Printf("Warning: failed to save domain analysis for %s: %v\n", domain, err)
			}

			// Add to results
			mu.Lock()
			results[domain] = &DomainAnalysis{
				Domain:  domain,
				Content: content,
			}
			mu.Unlock()
		}(domain)
	}

	wg.Wait()

	return results, firstErr
}

// AnalyzeSummaryOnly generates only the summary (faster)
func (a *Analyzer) AnalyzeSummaryOnly(ctx context.Context, diff *git.DiffResult, system *model.System) (string, error) {
	if diff == nil || len(diff.Changes) == 0 {
		return "No changes to analyze.", nil
	}

	prompt := BuildSummaryPrompt(system, diff)
	return a.client.AnalyzeWithContext(ctx, prompt)
}

// AnalyzeDomain generates analysis for a single domain
func (a *Analyzer) AnalyzeDomain(ctx context.Context, diff *git.DiffResult, system *model.System, domain string) (*DomainAnalysis, error) {
	prompt := BuildDomainPrompt(system, diff, domain)
	if prompt == "" {
		return nil, fmt.Errorf("domain %s not found", domain)
	}

	content, err := a.client.AnalyzeWithContext(ctx, prompt)
	if err != nil {
		return nil, err
	}

	analysis := &DomainAnalysis{
		Domain:  domain,
		Content: content,
	}

	// Save to disk
	if err := SaveDomainAnalysis(a.rootPath, domain, content); err != nil {
		fmt.Printf("Warning: failed to save domain analysis: %v\n", err)
	}

	return analysis, nil
}

// LoadAnalysis loads existing analysis from disk (without regenerating)
func (a *Analyzer) LoadAnalysis() (*DiffAnalysis, error) {
	cache, err := LoadCache(a.rootPath)
	if err != nil {
		return nil, fmt.Errorf("no cached analysis: %w", err)
	}

	return a.loadCachedAnalysis(cache.LastDiffHash, cache.DomainsAnalyzed)
}

// InvalidateCache clears the analysis cache
func (a *Analyzer) InvalidateCache() error {
	return ClearAnalysis(a.rootPath)
}
