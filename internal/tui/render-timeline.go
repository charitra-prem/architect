package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/git"
)

// Timeline view styles
var (
	timelineHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("99"))

	timelineCommitStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("117"))

	timelineCommitSelectedStyle = lipgloss.NewStyle().
					Background(lipgloss.Color("240")).
					Foreground(lipgloss.Color("255"))

	timelineHashStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("141")).
				Bold(true)

	timelineMessageStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	timelineChangeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245"))

	timelineBarFilledStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("120"))

	timelineBarEmptyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240"))

	timelineNowStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("203")).
				Bold(true)
)

// TimelineData holds the data for timeline view
type TimelineData struct {
	Commits     []git.Commit
	Uncommitted []git.FileDiff
	Components  map[string][]TimelineActivity // Component -> activity across commits
}

// TimelineActivity represents when a component was touched
type TimelineActivity struct {
	CommitIndex int
	Additions   int
	Deletions   int
}

// buildTimelineData builds the timeline data structure
func (m Model) buildTimelineData() *TimelineData {
	if m.diff == nil {
		return nil
	}

	// Get commit history
	commits, err := git.GetCommitHistory(m.rootPath, m.diff.Base, m.diff.Head, m.index)
	if err != nil {
		commits = []git.Commit{}
	}

	// Get uncommitted changes
	uncommitted := git.GetUncommittedChanges(m.rootPath, m.index)

	// Build component activity map
	components := make(map[string][]TimelineActivity)

	// Add commit activities
	for i, commit := range commits {
		for _, change := range commit.Changes {
			if change.Domain != "" && change.Component != "" {
				key := change.Domain + "/" + change.Component
				components[key] = append(components[key], TimelineActivity{
					CommitIndex: i,
					Additions:   change.Additions,
					Deletions:   change.Deletions,
				})
			}
		}
	}

	// Add uncommitted activities (index = -1 for "now")
	for _, change := range uncommitted {
		if change.Domain != "" && change.Component != "" {
			key := change.Domain + "/" + change.Component
			components[key] = append(components[key], TimelineActivity{
				CommitIndex: -1, // -1 means uncommitted
				Additions:   change.Additions,
				Deletions:   change.Deletions,
			})
		}
	}

	return &TimelineData{
		Commits:     commits,
		Uncommitted: uncommitted,
		Components:  components,
	}
}

// renderTimelineView renders the timeline diff view
func renderTimelineView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Timeline View"))
	b.WriteString("\n\n")

	if m.diff == nil {
		b.WriteString("No diff data\n")
		return b.String()
	}

	data := m.buildTimelineData()
	if data == nil {
		b.WriteString("Could not build timeline\n")
		return b.String()
	}

	if len(data.Commits) == 0 && len(data.Uncommitted) == 0 {
		b.WriteString("No changes in timeline\n\n")
		b.WriteString(footerStyle.Render("d domain  •  l layer  •  t timeline  •  q quit"))
		return b.String()
	}

	// Header
	b.WriteString(timelineHeaderStyle.Render(fmt.Sprintf(
		"Compare: %s → %s  (%d commits)",
		m.diff.Base, m.diff.Head, len(data.Commits))))
	b.WriteString("\n\n")

	// Timeline visualization header
	totalSlots := len(data.Commits) + 1 // +1 for uncommitted
	if totalSlots > 50 {
		totalSlots = 50 // Cap at 50 for display
	}

	// Calculate time range
	if len(data.Commits) > 0 {
		oldest := data.Commits[len(data.Commits)-1]
		b.WriteString(statsStyle.Render(fmt.Sprintf(
			"Oldest: %s  •  Newest: now",
			formatCommitDate(oldest.Date))))
		b.WriteString("\n\n")
	}

	// Render commits
	b.WriteString(timelineHeaderStyle.Render("Commits:"))
	b.WriteString("\n")

	lineNum := 6 // Header lines

	for i, commit := range data.Commits {
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		// Format: hash "message" (domain/component +X -Y, ...)
		commitLine := fmt.Sprintf("%s%s %s \"%s\"",
			cursorPrefix,
			timelineHashStyle.Render(commit.ShortHash),
			formatCommitTimeAgo(commit.Date),
			truncateString(commit.Message, 40))

		if lineNum == m.cursor {
			b.WriteString(timelineCommitSelectedStyle.Render(commitLine))
		} else {
			b.WriteString(timelineCommitStyle.Render(commitLine))
		}
		b.WriteString("\n")
		lineNum++

		// Show changes grouped by component
		changesByComp := make(map[string]struct {
			Additions int
			Deletions int
		})
		for _, change := range commit.Changes {
			if change.Domain != "" && change.Component != "" {
				key := change.Domain + "/" + change.Component
				existing := changesByComp[key]
				existing.Additions += change.Additions
				existing.Deletions += change.Deletions
				changesByComp[key] = existing
			}
		}

		// Sort and display
		var compNames []string
		for k := range changesByComp {
			compNames = append(compNames, k)
		}
		sort.Strings(compNames)

		for _, comp := range compNames {
			stats := changesByComp[comp]
			changeLine := fmt.Sprintf("      └─ %s ", comp)
			b.WriteString(timelineChangeStyle.Render(changeLine))
			b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", stats.Additions)))
			b.WriteString(" ")
			b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", stats.Deletions)))
			b.WriteString("\n")
			lineNum++
		}

		// Add line break between commits if there are changes
		if len(changesByComp) > 0 && i < len(data.Commits)-1 {
			b.WriteString("\n")
			lineNum++
		}
	}

	// Uncommitted changes
	if len(data.Uncommitted) > 0 {
		b.WriteString("\n")
		lineNum++

		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		uncommittedLine := fmt.Sprintf("%s%s (uncommitted changes)",
			cursorPrefix,
			timelineNowStyle.Render("NOW"))

		if lineNum == m.cursor {
			b.WriteString(timelineCommitSelectedStyle.Render(uncommittedLine))
		} else {
			b.WriteString(timelineNowStyle.Render(uncommittedLine))
		}
		b.WriteString("\n")
		lineNum++

		// Group uncommitted by component
		changesByComp := make(map[string]struct {
			Additions int
			Deletions int
		})
		for _, change := range data.Uncommitted {
			if change.Domain != "" && change.Component != "" {
				key := change.Domain + "/" + change.Component
				existing := changesByComp[key]
				existing.Additions += change.Additions
				existing.Deletions += change.Deletions
				changesByComp[key] = existing
			}
		}

		var compNames []string
		for k := range changesByComp {
			compNames = append(compNames, k)
		}
		sort.Strings(compNames)

		for _, comp := range compNames {
			stats := changesByComp[comp]
			changeLine := fmt.Sprintf("      └─ %s ", comp)
			b.WriteString(timelineChangeStyle.Render(changeLine))
			b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", stats.Additions)))
			b.WriteString(" ")
			b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", stats.Deletions)))
			b.WriteString("\n")
			lineNum++
		}
	}

	b.WriteString("\n")

	// Component activity bars
	if len(data.Components) > 0 {
		b.WriteString(timelineHeaderStyle.Render("Component Activity:"))
		b.WriteString("\n")

		// Sort components by total activity
		type compActivity struct {
			Name     string
			Activity []TimelineActivity
			Total    int
		}
		var comps []compActivity
		for name, activities := range data.Components {
			total := 0
			for _, a := range activities {
				total += a.Additions + a.Deletions
			}
			comps = append(comps, compActivity{name, activities, total})
		}
		sort.Slice(comps, func(i, j int) bool {
			return comps[i].Total > comps[j].Total
		})

		// Show top 5 most active components
		maxShow := 5
		if len(comps) < maxShow {
			maxShow = len(comps)
		}

		barWidth := 30
		totalCommits := len(data.Commits) + 1 // +1 for uncommitted

		for i := 0; i < maxShow; i++ {
			comp := comps[i]

			// Truncate name
			displayName := comp.Name
			if len(displayName) > 25 {
				displayName = displayName[:22] + "..."
			}
			displayName = fmt.Sprintf("%-25s", displayName)

			// Build activity bar
			bar := make([]rune, barWidth)
			for j := range bar {
				bar[j] = '░'
			}

			// Map activities to bar positions
			for _, activity := range comp.Activity {
				pos := 0
				if activity.CommitIndex == -1 {
					// Uncommitted = last position
					pos = barWidth - 1
				} else if totalCommits > 1 {
					// Map commit index to bar position
					// Oldest commit = 0, newest = barWidth-2
					pos = (barWidth - 2) * (totalCommits - 2 - activity.CommitIndex) / (totalCommits - 1)
					if pos < 0 {
						pos = 0
					}
					if pos >= barWidth-1 {
						pos = barWidth - 2
					}
				}
				bar[pos] = '█'
			}

			barStr := string(bar)
			b.WriteString(timelineChangeStyle.Render(displayName))
			b.WriteString(" ")
			b.WriteString(timelineBarFilledStyle.Render(strings.ReplaceAll(barStr, "░", "")))
			b.WriteString(timelineBarEmptyStyle.Render(strings.ReplaceAll(barStr, "█", "")))

			// Actually render bar properly
			for _, r := range bar {
				if r == '█' {
					b.WriteString(timelineBarFilledStyle.Render("█"))
				} else {
					b.WriteString(timelineBarEmptyStyle.Render("░"))
				}
			}
			b.WriteString(fmt.Sprintf(" (%d)", len(comp.Activity)))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// Footer
	b.WriteString(footerStyle.Render("j/k navigate  •  enter show commit  •  d domain  •  t toggle timeline  •  q quit"))

	return b.String()
}

// Helper functions

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func formatCommitDate(dateStr string) string {
	// Parse git date format "2024-01-15 10:30:45 -0500"
	t, err := time.Parse("2006-01-02 15:04:05 -0700", dateStr)
	if err != nil {
		return dateStr
	}
	return t.Format("Jan 2, 15:04")
}

func formatCommitTimeAgo(dateStr string) string {
	t, err := time.Parse("2006-01-02 15:04:05 -0700", dateStr)
	if err != nil {
		return ""
	}

	d := time.Since(t)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// rebuildLineMapForTimeline rebuilds line map for timeline view
func (m Model) rebuildLineMapForTimeline(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	// Add header lines
	for i := 0; i < 6; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	data := m.buildTimelineData()
	if data == nil {
		return m
	}

	// Add commit lines
	for _, commit := range data.Commits {
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: commit.ShortHash,
		})

		// Add change lines (not selectable)
		for range commit.Changes {
			// Group changes - add description type
			m.lineMap = append(m.lineMap, LineItem{Type: "description"})
		}
	}

	// Add uncommitted line
	if len(data.Uncommitted) > 0 {
		m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: "uncommitted",
		})
		for range data.Uncommitted {
			m.lineMap = append(m.lineMap, LineItem{Type: "description"})
		}
	}

	// Find first selectable
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			m.cursor = firstSelectable
		} else if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
			m.cursor = firstSelectable
		}
	}

	return m
}
