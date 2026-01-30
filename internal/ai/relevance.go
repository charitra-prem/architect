package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

// FileRelevance represents how relevant a file is to a specific flow
type FileRelevance struct {
	Path      string  `json:"path"`
	Score     float64 `json:"score"`     // 0.0 - 1.0
	Reasoning string  `json:"reasoning"` // Why it's relevant
}

// RelevanceCache stores computed relevance scores
type RelevanceCache struct {
	mu      sync.RWMutex
	entries map[string]*RelevanceCacheEntry
	path    string // Path to cache file
}

// RelevanceCacheEntry represents a cached relevance score
type RelevanceCacheEntry struct {
	FlowID    string          `json:"flow_id"`
	FileHash  string          `json:"file_hash"` // Hash of file path + additions + deletions
	Scores    []FileRelevance `json:"scores"`
	Timestamp time.Time       `json:"timestamp"`
}

// RelevanceScorer scores files for relevance to flows
type RelevanceScorer struct {
	bedrock      *bedrockruntime.Client
	openAIClient *Client // OpenAI client for fallback
	cache        *RelevanceCache
	threshold    float64
	maxFiles     int
}

// NewRelevanceScorer creates a new relevance scorer
func NewRelevanceScorer(cacheDir string) (*RelevanceScorer, error) {
	// Try to initialize Bedrock
	var bedrockClient *bedrockruntime.Client
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err == nil {
		bedrockClient = bedrockruntime.NewFromConfig(cfg)
	}

	// Load or create cache
	cachePath := filepath.Join(cacheDir, "relevance_cache.json")
	cache := &RelevanceCache{
		entries: make(map[string]*RelevanceCacheEntry),
		path:    cachePath,
	}
	cache.load()

	// Initialize OpenAI client for fallback
	openAIClient := NewClient()

	return &RelevanceScorer{
		bedrock:      bedrockClient,
		openAIClient: openAIClient,
		cache:        cache,
		threshold:    0.3, // Default 30% relevance threshold
		maxFiles:     20,  // Max files to show per step
	}, nil
}

// SetThreshold sets the relevance threshold
func (s *RelevanceScorer) SetThreshold(threshold float64) {
	s.threshold = threshold
}

// SetMaxFiles sets the maximum files to show
func (s *RelevanceScorer) SetMaxFiles(max int) {
	s.maxFiles = max
}

// ScoreFilesForFlow scores how relevant each file is to a specific flow
func (s *RelevanceScorer) ScoreFilesForFlow(ctx context.Context, flow model.Flow, flowID string, files []git.FileDiff) (relevant []FileRelevance, hidden int, err error) {
	if len(files) == 0 {
		return nil, 0, nil
	}

	// Check cache first
	cacheKey := s.buildCacheKey(flowID, files)
	if cached := s.cache.get(cacheKey); cached != nil {
		return s.filterByThreshold(cached.Scores)
	}

	// Score files using hybrid approach
	scores, err := s.scoreFilesHybrid(ctx, flow, files)
	if err != nil {
		// Fallback: return all files if scoring fails
		allFiles := make([]FileRelevance, len(files))
		for i, f := range files {
			allFiles[i] = FileRelevance{
				Path:      f.Path,
				Score:     1.0, // Assume relevant if we can't score
				Reasoning: "Scoring unavailable",
			}
		}
		return s.filterByThreshold(allFiles)
	}

	// Cache the results
	s.cache.set(cacheKey, &RelevanceCacheEntry{
		FlowID:    flowID,
		FileHash:  cacheKey,
		Scores:    scores,
		Timestamp: time.Now(),
	})

	return s.filterByThreshold(scores)
}

// scoreFilesHybrid uses embeddings for initial filtering, then LLM for top candidates
func (s *RelevanceScorer) scoreFilesHybrid(ctx context.Context, flow model.Flow, files []git.FileDiff) ([]FileRelevance, error) {
	// Step 1: Quick heuristic pre-filtering based on file paths
	candidates := s.preFilterByPath(flow, files)

	if len(candidates) == 0 {
		// If no candidates match heuristics, use all files
		candidates = files
	}

	// Step 2: Use LLM to score the candidates
	return s.scoreCandidatesWithLLM(ctx, flow, candidates)
}

// preFilterByPath does quick filtering based on file path heuristics
func (s *RelevanceScorer) preFilterByPath(flow model.Flow, files []git.FileDiff) []git.FileDiff {
	// Extract keywords from flow name and description
	keywords := extractKeywords(flow.Name + " " + flow.Description)

	var candidates []git.FileDiff
	for _, file := range files {
		pathLower := strings.ToLower(file.Path)

		// Check if file path contains any flow keywords
		for _, kw := range keywords {
			if strings.Contains(pathLower, kw) {
				candidates = append(candidates, file)
				break
			}
		}
	}

	return candidates
}

// extractKeywords extracts relevant keywords from text
func extractKeywords(text string) []string {
	// Normalize and split
	text = strings.ToLower(text)

	// Remove common words
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"to": true, "for": true, "of": true, "in": true, "on": true,
		"with": true, "flow": true, "user": true, "data": true,
	}

	words := strings.FieldsFunc(text, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	})

	var keywords []string
	seen := make(map[string]bool)
	for _, w := range words {
		if len(w) >= 3 && !stopWords[w] && !seen[w] {
			seen[w] = true
			keywords = append(keywords, w)
		}
	}

	return keywords
}

// scoreCandidatesWithLLM uses LLM to score file relevance
func (s *RelevanceScorer) scoreCandidatesWithLLM(ctx context.Context, flow model.Flow, files []git.FileDiff) ([]FileRelevance, error) {
	if len(files) == 0 {
		return nil, nil
	}

	// Build the prompt
	prompt := s.buildScoringPrompt(flow, files)

	// Try Bedrock first
	if s.bedrock != nil {
		scores, err := s.callBedrock(ctx, prompt)
		if err == nil {
			return scores, nil
		}
		// Log error but continue to fallback
	}

	// Fallback to OpenAI
	if s.openAIClient != nil && s.openAIClient.apiKey != "" {
		return s.callOpenAI(ctx, prompt)
	}

	// No LLM available - use heuristic scoring
	return s.heuristicScore(flow, files), nil
}

// buildScoringPrompt builds the prompt for LLM scoring
func (s *RelevanceScorer) buildScoringPrompt(flow model.Flow, files []git.FileDiff) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf(`You are analyzing code changes to determine which files are relevant to a specific feature flow.

Flow: %s
Description: %s
Steps: %s

Below are the changed files. For each file, determine if it's relevant to this flow.
A file is relevant if:
- Its path suggests it's part of this feature (e.g., "chat" files for a "Chat Flow")
- The changes appear related to this flow's functionality
- It's a utility/helper that this flow would use

Rate each file from 0.0 (not relevant) to 1.0 (highly relevant).

Changed files:
`, flow.Name, flow.Description, strings.Join(flow.Steps, " → ")))

	for i, file := range files {
		sb.WriteString(fmt.Sprintf("\n%d. %s (+%d -%d)", i+1, file.Path, file.Additions, file.Deletions))
	}

	sb.WriteString(`

Respond with a JSON array of objects, each with "path", "score" (0.0-1.0), and "reasoning" (brief).
Only include the JSON array, no other text.
Example: [{"path": "src/chat/view.tsx", "score": 0.9, "reasoning": "Core chat UI component"}]
`)

	return sb.String()
}

// callBedrock calls Bedrock Claude for scoring
func (s *RelevanceScorer) callBedrock(ctx context.Context, prompt string) ([]FileRelevance, error) {
	requestBody := map[string]interface{}{
		"anthropic_version": "bedrock-2023-05-31",
		"max_tokens":        4096,
		"messages": []map[string]interface{}{
			{"role": "user", "content": prompt},
		},
	}

	requestBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	modelID := "anthropic.claude-3-5-sonnet-20241022-v2:0"
	resp, err := s.bedrock.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     &modelID,
		Body:        requestBytes,
		ContentType: strPtr("application/json"),
		Accept:      strPtr("application/json"),
	})
	if err != nil {
		return nil, fmt.Errorf("bedrock error: %w", err)
	}

	return s.parseScoresResponse(resp.Body)
}

// callOpenAI calls OpenAI as fallback using the existing client
func (s *RelevanceScorer) callOpenAI(ctx context.Context, prompt string) ([]FileRelevance, error) {
	if s.openAIClient == nil {
		return nil, fmt.Errorf("OpenAI client not initialized")
	}

	// Use the existing OpenAI client
	response, err := s.openAIClient.Complete(ctx, TaskFast, prompt)
	if err != nil {
		return nil, fmt.Errorf("openai error: %w", err)
	}

	return s.parseJSONScores([]byte(response))
}

// heuristicScore provides fallback scoring based on file path matching
func (s *RelevanceScorer) heuristicScore(flow model.Flow, files []git.FileDiff) []FileRelevance {
	keywords := extractKeywords(flow.Name + " " + flow.Description)

	scores := make([]FileRelevance, len(files))
	for i, file := range files {
		pathLower := strings.ToLower(file.Path)

		// Count keyword matches
		matches := 0
		for _, kw := range keywords {
			if strings.Contains(pathLower, kw) {
				matches++
			}
		}

		// Calculate score based on matches
		score := 0.0
		if len(keywords) > 0 {
			score = float64(matches) / float64(len(keywords))
		}

		// Boost score for certain patterns
		if strings.Contains(pathLower, "index.") || strings.Contains(pathLower, "main.") {
			score = min(score+0.2, 1.0)
		}

		reasoning := "Heuristic scoring"
		if matches > 0 {
			reasoning = fmt.Sprintf("Matched %d keywords", matches)
		}

		scores[i] = FileRelevance{
			Path:      file.Path,
			Score:     score,
			Reasoning: reasoning,
		}
	}

	return scores
}

// parseScoresResponse parses the Bedrock response
func (s *RelevanceScorer) parseScoresResponse(body []byte) ([]FileRelevance, error) {
	var bedrockResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal(body, &bedrockResp); err != nil {
		return nil, err
	}

	for _, block := range bedrockResp.Content {
		if block.Type == "text" {
			return s.parseJSONScores([]byte(block.Text))
		}
	}

	return nil, fmt.Errorf("no text content in response")
}

// parseJSONScores parses the JSON array of scores
func (s *RelevanceScorer) parseJSONScores(data []byte) ([]FileRelevance, error) {
	// Try to find JSON array in the response
	text := string(data)
	start := strings.Index(text, "[")
	end := strings.LastIndex(text, "]")

	if start == -1 || end == -1 || end <= start {
		return nil, fmt.Errorf("no JSON array found in response")
	}

	jsonStr := text[start : end+1]

	var scores []FileRelevance
	if err := json.Unmarshal([]byte(jsonStr), &scores); err != nil {
		return nil, fmt.Errorf("failed to parse scores: %w", err)
	}

	return scores, nil
}

// filterByThreshold filters and sorts scores by threshold
func (s *RelevanceScorer) filterByThreshold(scores []FileRelevance) (relevant []FileRelevance, hidden int, err error) {
	// Sort by score descending
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	for _, score := range scores {
		if score.Score >= s.threshold {
			relevant = append(relevant, score)
		} else {
			hidden++
		}
	}

	// Cap at maxFiles
	if len(relevant) > s.maxFiles {
		hidden += len(relevant) - s.maxFiles
		relevant = relevant[:s.maxFiles]
	}

	return relevant, hidden, nil
}

// buildCacheKey creates a cache key for a flow + files combination
func (s *RelevanceScorer) buildCacheKey(flowID string, files []git.FileDiff) string {
	h := sha256.New()
	h.Write([]byte(flowID))
	for _, f := range files {
		h.Write([]byte(f.Path))
		h.Write([]byte(fmt.Sprintf("%d%d", f.Additions, f.Deletions)))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Cache methods
func (c *RelevanceCache) get(key string) *RelevanceCacheEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[key]
	if !ok {
		return nil
	}

	// Check if entry is still valid (24 hour TTL)
	if time.Since(entry.Timestamp) > 24*time.Hour {
		return nil
	}

	return entry
}

func (c *RelevanceCache) set(key string, entry *RelevanceCacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = entry

	// Async save to disk
	go c.save()
}

func (c *RelevanceCache) load() {
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}

	var entries map[string]*RelevanceCacheEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return
	}

	c.entries = entries
}

func (c *RelevanceCache) save() {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, err := json.MarshalIndent(c.entries, "", "  ")
	if err != nil {
		return
	}

	os.WriteFile(c.path, data, 0644)
}

func strPtr(s string) *string {
	return &s
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
