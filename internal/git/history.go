package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/chati/architect/internal/index"
)

// ChangeType represents the type of change to a component
type ChangeType int

const (
	ChangeAdded ChangeType = iota
	ChangeModified
	ChangeRemoved
)

func (ct ChangeType) String() string {
	switch ct {
	case ChangeAdded:
		return "Added"
	case ChangeModified:
		return "Modified"
	case ChangeRemoved:
		return "Removed"
	default:
		return "Unknown"
	}
}

// ComponentChange represents a change to a specific component
type ComponentChange struct {
	ComponentID  string   `json:"component_id"`
	Domain       string   `json:"domain"`
	ChangeType   ChangeType `json:"change_type"`
	FilesChanged []string `json:"files_changed"`
	Additions    int      `json:"additions"`
	Deletions    int      `json:"deletions"`
}

// TimelineEvent represents a point in the evolution of the codebase
type TimelineEvent struct {
	CommitHash        string            `json:"commit_hash"`
	ShortHash         string            `json:"short_hash"`
	Timestamp         time.Time         `json:"timestamp"`
	Author            string            `json:"author"`
	Email             string            `json:"email"`
	Message           string            `json:"message"`
	ComponentsChanged []ComponentChange `json:"components_changed"`
	TotalAdditions    int               `json:"total_additions"`
	TotalDeletions    int               `json:"total_deletions"`
	FilesChanged      int               `json:"files_changed"`
}

// ChurnData represents code churn statistics for a component
type ChurnData struct {
	ComponentID   string    `json:"component_id"`
	Domain        string    `json:"domain"`
	ChangeCount   int       `json:"change_count"`
	TotalChanges  int       `json:"total_changes"` // Additions + Deletions
	LastChanged   time.Time `json:"last_changed"`
	FirstAppeared time.Time `json:"first_appeared"`
}

// GetTimeline returns a timeline of events from git history
func GetTimeline(repoPath string, since time.Time, idx *index.Index) ([]TimelineEvent, error) {
	// Get commits since the specified time
	var cmd *exec.Cmd
	if since.IsZero() {
		// Get last 100 commits if no since specified
		cmd = exec.Command("git", "log", "-100", "--format=%H|%h|%an|%ae|%ci|%s")
	} else {
		// Get commits since specified date
		sinceStr := since.Format("2006-01-02")
		cmd = exec.Command("git", "log", "--since="+sinceStr, "--format=%H|%h|%an|%ae|%ci|%s")
	}
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get git log: %w", err)
	}

	var events []TimelineEvent
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "|", 6)
		if len(parts) != 6 {
			continue
		}

		timestamp, err := time.Parse("2006-01-02 15:04:05 -0700", parts[4])
		if err != nil {
			continue
		}

		event := TimelineEvent{
			CommitHash: parts[0],
			ShortHash:  parts[1],
			Author:     parts[2],
			Email:      parts[3],
			Timestamp:  timestamp,
			Message:    parts[5],
		}

		// Get detailed changes for this commit
		changes := getCommitTimelineChanges(repoPath, event.CommitHash, idx)
		event.ComponentsChanged = changes

		// Calculate totals
		for _, change := range changes {
			event.TotalAdditions += change.Additions
			event.TotalDeletions += change.Deletions
			event.FilesChanged += len(change.FilesChanged)
		}

		events = append(events, event)
	}

	return events, nil
}

// getCommitTimelineChanges gets component-level changes for a commit
func getCommitTimelineChanges(repoPath, hash string, idx *index.Index) []ComponentChange {
	// Get file changes for this commit
	cmd := exec.Command("git", "diff-tree", "--no-commit-id", "--name-status", "-r", hash)
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	// Group changes by component
	componentMap := make(map[string]*ComponentChange)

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

		// Get stats for this file
		additions, deletions := getCommitFileStats(repoPath, hash, path)

		// Determine change type
		var changeType ChangeType
		switch status {
		case "A":
			changeType = ChangeAdded
		case "D":
			changeType = ChangeRemoved
		default:
			changeType = ChangeModified
		}

		// Map to component
		var componentID, domain string
		if idx != nil {
			if fileInfo, ok := idx.Files[path]; ok {
				componentID = fileInfo.Component
				domain = fileInfo.Domain
			}
		}

		// Skip if can't map to component
		if componentID == "" || domain == "" {
			continue
		}

		key := domain + "/" + componentID
		if existing, ok := componentMap[key]; ok {
			existing.FilesChanged = append(existing.FilesChanged, path)
			existing.Additions += additions
			existing.Deletions += deletions
			// Upgrade change type if needed (Added > Modified > Removed)
			if changeType > existing.ChangeType {
				existing.ChangeType = changeType
			}
		} else {
			componentMap[key] = &ComponentChange{
				ComponentID:  componentID,
				Domain:       domain,
				ChangeType:   changeType,
				FilesChanged: []string{path},
				Additions:    additions,
				Deletions:    deletions,
			}
		}
	}

	// Convert map to slice
	var changes []ComponentChange
	for _, change := range componentMap {
		changes = append(changes, *change)
	}

	return changes
}

// GetComponentChurn calculates change frequency per component over time
func GetComponentChurn(repoPath string, since time.Time, idx *index.Index) (map[string]*ChurnData, error) {
	timeline, err := GetTimeline(repoPath, since, idx)
	if err != nil {
		return nil, err
	}

	churnMap := make(map[string]*ChurnData)

	// Process events from oldest to newest
	for i := len(timeline) - 1; i >= 0; i-- {
		event := timeline[i]

		for _, change := range event.ComponentsChanged {
			key := change.Domain + "/" + change.ComponentID
			if existing, ok := churnMap[key]; ok {
				existing.ChangeCount++
				existing.TotalChanges += change.Additions + change.Deletions
				if event.Timestamp.After(existing.LastChanged) {
					existing.LastChanged = event.Timestamp
				}
			} else {
				churnMap[key] = &ChurnData{
					ComponentID:   change.ComponentID,
					Domain:        change.Domain,
					ChangeCount:   1,
					TotalChanges:  change.Additions + change.Deletions,
					LastChanged:   event.Timestamp,
					FirstAppeared: event.Timestamp,
				}
			}
		}
	}

	return churnMap, nil
}

// GetTimelineForRange returns timeline events within a specific date range
func GetTimelineForRange(repoPath string, start, end time.Time, idx *index.Index) ([]TimelineEvent, error) {
	allEvents, err := GetTimeline(repoPath, start, idx)
	if err != nil {
		return nil, err
	}

	var filtered []TimelineEvent
	for _, event := range allEvents {
		if !event.Timestamp.After(end) && !event.Timestamp.Before(start) {
			filtered = append(filtered, event)
		}
	}

	return filtered, nil
}

// GetComponentHistory returns the history of changes for a specific component
func GetComponentHistory(repoPath, domain, component string, since time.Time, idx *index.Index) ([]TimelineEvent, error) {
	allEvents, err := GetTimeline(repoPath, since, idx)
	if err != nil {
		return nil, err
	}

	var componentEvents []TimelineEvent
	for _, event := range allEvents {
		for _, change := range event.ComponentsChanged {
			if change.Domain == domain && change.ComponentID == component {
				// Only include this component's changes in the event
				filteredEvent := event
				filteredEvent.ComponentsChanged = []ComponentChange{change}
				filteredEvent.TotalAdditions = change.Additions
				filteredEvent.TotalDeletions = change.Deletions
				filteredEvent.FilesChanged = len(change.FilesChanged)
				componentEvents = append(componentEvents, filteredEvent)
				break
			}
		}
	}

	return componentEvents, nil
}

// GetDailyStats returns statistics aggregated by day
func GetDailyStats(repoPath string, days int, idx *index.Index) (map[string]*DailyStat, error) {
	since := time.Now().AddDate(0, 0, -days)
	timeline, err := GetTimeline(repoPath, since, idx)
	if err != nil {
		return nil, err
	}

	stats := make(map[string]*DailyStat)

	for _, event := range timeline {
		dateKey := event.Timestamp.Format("2006-01-02")

		if _, ok := stats[dateKey]; !ok {
			stats[dateKey] = &DailyStat{
				Date:       dateKey,
				Components: make(map[string]int),
			}
		}

		dayStat := stats[dateKey]
		dayStat.CommitCount++
		dayStat.TotalAdditions += event.TotalAdditions
		dayStat.TotalDeletions += event.TotalDeletions

		for _, change := range event.ComponentsChanged {
			key := change.Domain + "/" + change.ComponentID
			dayStat.Components[key]++
		}
	}

	return stats, nil
}

// DailyStat represents statistics for a single day
type DailyStat struct {
	Date           string         `json:"date"`
	CommitCount    int            `json:"commit_count"`
	TotalAdditions int            `json:"total_additions"`
	TotalDeletions int            `json:"total_deletions"`
	Components     map[string]int `json:"components"`
}

// GetTopContributors returns the top contributors by commit count
func GetTopContributors(repoPath string, since time.Time, limit int) ([]Contributor, error) {
	timeline, err := GetTimeline(repoPath, since, nil)
	if err != nil {
		return nil, err
	}

	contributorMap := make(map[string]*Contributor)

	for _, event := range timeline {
		if _, ok := contributorMap[event.Author]; !ok {
			contributorMap[event.Author] = &Contributor{
				Name:  event.Author,
				Email: event.Email,
			}
		}

		c := contributorMap[event.Author]
		c.CommitCount++
		c.TotalAdditions += event.TotalAdditions
		c.TotalDeletions += event.TotalDeletions
	}

	// Convert to slice and sort
	var contributors []Contributor
	for _, c := range contributorMap {
		contributors = append(contributors, *c)
	}

	// Sort by commit count (descending)
	for i := 0; i < len(contributors); i++ {
		for j := i + 1; j < len(contributors); j++ {
			if contributors[j].CommitCount > contributors[i].CommitCount {
				contributors[i], contributors[j] = contributors[j], contributors[i]
			}
		}
	}

	// Limit results
	if limit > 0 && len(contributors) > limit {
		contributors = contributors[:limit]
	}

	return contributors, nil
}

// Contributor represents a code contributor
type Contributor struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	CommitCount    int    `json:"commit_count"`
	TotalAdditions int    `json:"total_additions"`
	TotalDeletions int    `json:"total_deletions"`
}

// ParseHeatMapIntensity converts a churn value to an intensity level (0-5)
func ParseHeatMapIntensity(value, max int) int {
	if max == 0 {
		return 0
	}
	intensity := (value * 5) / max
	if intensity > 5 {
		intensity = 5
	}
	return intensity
}

// FormatHeatMapBar creates an ASCII bar for heat map visualization
func FormatHeatMapBar(intensity int, width int) string {
	if width <= 0 {
		width = 20
	}

	filled := (intensity * width) / 5
	if filled > width {
		filled = width
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return bar
}

// GetCommitDetails retrieves detailed information about a specific commit
func GetCommitDetails(repoPath, hash string, idx *index.Index) (*TimelineEvent, error) {
	// Get commit info
	cmd := exec.Command("git", "show", "-s", "--format=%H|%h|%an|%ae|%ci|%s|%b", hash)
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get commit details: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty commit output")
	}

	parts := strings.SplitN(lines[0], "|", 7)
	if len(parts) < 6 {
		return nil, fmt.Errorf("invalid commit format")
	}

	timestamp, err := time.Parse("2006-01-02 15:04:05 -0700", parts[4])
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp: %w", err)
	}

	event := &TimelineEvent{
		CommitHash: parts[0],
		ShortHash:  parts[1],
		Author:     parts[2],
		Email:      parts[3],
		Timestamp:  timestamp,
		Message:    parts[5],
	}

	// Get full message body if present
	if len(parts) > 6 {
		event.Message = strings.TrimSpace(parts[5] + "\n\n" + parts[6])
	}

	// Get changes
	changes := getCommitTimelineChanges(repoPath, hash, idx)
	event.ComponentsChanged = changes

	for _, change := range changes {
		event.TotalAdditions += change.Additions
		event.TotalDeletions += change.Deletions
		event.FilesChanged += len(change.FilesChanged)
	}

	return event, nil
}

// PlaybackSpeed represents the speed of timeline playback
type PlaybackSpeed int

const (
	PlaybackSlow PlaybackSpeed = iota
	PlaybackNormal
	PlaybackFast
	PlaybackVeryFast
)

func (ps PlaybackSpeed) String() string {
	switch ps {
	case PlaybackSlow:
		return "0.5x"
	case PlaybackNormal:
		return "1x"
	case PlaybackFast:
		return "2x"
	case PlaybackVeryFast:
		return "4x"
	default:
		return "1x"
	}
}

func (ps PlaybackSpeed) Delay() time.Duration {
	switch ps {
	case PlaybackSlow:
		return 2 * time.Second
	case PlaybackNormal:
		return 1 * time.Second
	case PlaybackFast:
		return 500 * time.Millisecond
	case PlaybackVeryFast:
		return 250 * time.Millisecond
	default:
		return 1 * time.Second
	}
}

// Next returns the next playback speed
func (ps PlaybackSpeed) Next() PlaybackSpeed {
	switch ps {
	case PlaybackSlow:
		return PlaybackNormal
	case PlaybackNormal:
		return PlaybackFast
	case PlaybackFast:
		return PlaybackVeryFast
	default:
		return PlaybackSlow
	}
}

// Prev returns the previous playback speed
func (ps PlaybackSpeed) Prev() PlaybackSpeed {
	switch ps {
	case PlaybackNormal:
		return PlaybackSlow
	case PlaybackFast:
		return PlaybackNormal
	case PlaybackVeryFast:
		return PlaybackFast
	default:
		return PlaybackVeryFast
	}
}

// GetFileCreationCommit finds the commit that first added a file
func GetFileCreationCommit(repoPath, filePath string) (string, error) {
	cmd := exec.Command("git", "log", "--diff-filter=A", "--format=%H", "--", filePath)
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get file creation: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return "", fmt.Errorf("file not found in history")
	}

	return lines[0], nil
}

// GetComponentCreationTime finds when a component was first added
func GetComponentCreationTime(repoPath, domain, component string, idx *index.Index) (time.Time, error) {
	// Get all files for this component from index
	if idx == nil {
		return time.Time{}, fmt.Errorf("index required")
	}

	var earliest time.Time
	found := false

	for path, info := range idx.Files {
		if info.Domain == domain && info.Component == component {
			hash, err := GetFileCreationCommit(repoPath, path)
			if err != nil {
				continue
			}

			// Get commit date
			cmd := exec.Command("git", "show", "-s", "--format=%ci", hash)
			cmd.Dir = repoPath
			output, err := cmd.Output()
			if err != nil {
				continue
			}

			commitTime, err := time.Parse("2006-01-02 15:04:05 -0700", strings.TrimSpace(string(output)))
			if err != nil {
				continue
			}

			if !found || commitTime.Before(earliest) {
				earliest = commitTime
				found = true
			}
		}
	}

	if !found {
		return time.Time{}, fmt.Errorf("component creation time not found")
	}

	return earliest, nil
}

// TimelineFilter provides options for filtering timeline events
type TimelineFilter struct {
	Author     string
	Component  string
	Domain     string
	ChangeType ChangeType
	MinChanges int
}

// FilterTimeline filters timeline events based on criteria
func FilterTimeline(events []TimelineEvent, filter TimelineFilter) []TimelineEvent {
	var filtered []TimelineEvent

	for _, event := range events {
		// Filter by author
		if filter.Author != "" && event.Author != filter.Author {
			continue
		}

		// Filter by minimum changes
		if event.FilesChanged < filter.MinChanges {
			continue
		}

		// Filter by component/domain/change type
		if filter.Component != "" || filter.Domain != "" || filter.ChangeType >= 0 {
			matches := false
			for _, change := range event.ComponentsChanged {
				if filter.Component != "" && change.ComponentID != filter.Component {
					continue
				}
				if filter.Domain != "" && change.Domain != filter.Domain {
					continue
				}
				if filter.ChangeType >= 0 && change.ChangeType != filter.ChangeType {
					continue
				}
				matches = true
				break
			}
			if !matches {
				continue
			}
		}

		filtered = append(filtered, event)
	}

	return filtered
}

// GetStatsSummary returns a summary of timeline statistics
func GetStatsSummary(repoPath string, since time.Time, idx *index.Index) (*TimelineStats, error) {
	timeline, err := GetTimeline(repoPath, since, idx)
	if err != nil {
		return nil, err
	}

	stats := &TimelineStats{
		TotalCommits: len(timeline),
	}

	if len(timeline) == 0 {
		return stats, nil
	}

	// Time range
	stats.OldestCommit = timeline[len(timeline)-1].Timestamp
	stats.NewestCommit = timeline[0].Timestamp

	// Calculate totals
	componentSet := make(map[string]bool)
	authorSet := make(map[string]bool)

	for _, event := range timeline {
		stats.TotalAdditions += event.TotalAdditions
		stats.TotalDeletions += event.TotalDeletions
		authorSet[event.Author] = true

		for _, change := range event.ComponentsChanged {
			key := change.Domain + "/" + change.ComponentID
			componentSet[key] = true
		}
	}

	stats.UniqueComponents = len(componentSet)
	stats.UniqueAuthors = len(authorSet)

	return stats, nil
}

// TimelineStats holds summary statistics for a timeline
type TimelineStats struct {
	TotalCommits     int       `json:"total_commits"`
	TotalAdditions   int       `json:"total_additions"`
	TotalDeletions   int       `json:"total_deletions"`
	UniqueComponents int       `json:"unique_components"`
	UniqueAuthors    int       `json:"unique_authors"`
	OldestCommit     time.Time `json:"oldest_commit"`
	NewestCommit     time.Time `json:"newest_commit"`
}

// AggregateChurnByDomain aggregates churn data by domain
func AggregateChurnByDomain(churnMap map[string]*ChurnData) map[string]*DomainChurn {
	domainMap := make(map[string]*DomainChurn)

	for _, churn := range churnMap {
		if _, ok := domainMap[churn.Domain]; !ok {
			domainMap[churn.Domain] = &DomainChurn{
				Domain:     churn.Domain,
				Components: make([]string, 0),
			}
		}

		dc := domainMap[churn.Domain]
		dc.TotalChanges += churn.TotalChanges
		dc.ChangeCount += churn.ChangeCount
		dc.Components = append(dc.Components, churn.ComponentID)
	}

	return domainMap
}

// DomainChurn represents churn aggregated at the domain level
type DomainChurn struct {
	Domain       string   `json:"domain"`
	TotalChanges int      `json:"total_changes"`
	ChangeCount  int      `json:"change_count"`
	Components   []string `json:"components"`
}
