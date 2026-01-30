# Semantic Diff Analysis - Implementation Plan

## Overview

Add AI-powered semantic analysis to the diff view that automatically generates natural language summaries when the diff view is opened, with per-domain breakdowns.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                           TUI (Bubbletea)                           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────────┐  │
│  │ Domain View │  │ Layer View  │  │ Diff View (with analysis)   │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────────┘  │
└───────────────────────────────────────┬─────────────────────────────┘
                                        │
                    ┌───────────────────▼───────────────────┐
                    │              Daemon                    │
                    │  ┌─────────────────────────────────┐  │
                    │  │ State: system, index, diff,     │  │
                    │  │        analysis (NEW)           │  │
                    │  └─────────────────────────────────┘  │
                    └───────────────────┬───────────────────┘
                                        │
         ┌──────────────────────────────┼──────────────────────────────┐
         │                              │                              │
         ▼                              ▼                              ▼
┌─────────────────┐          ┌─────────────────┐          ┌─────────────────┐
│ internal/git/   │          │ internal/claude/│          │ .architect/     │
│ diff.go         │          │ (NEW)           │          │                 │
│                 │          │ - client.go     │          │ - system.yaml   │
│ GetDiff()       │          │ - prompts.go    │          │ - index.json    │
│                 │          │ - cache.go      │          │ - analysis/     │
└─────────────────┘          │ - analyze.go    │          │   - cache.json  │
                             └─────────────────┘          │   - summary.md  │
                                        │                 │   - domains/    │
                                        │                 │     - apps.md   │
                                        ▼                 │     - crates.md │
                             ┌─────────────────┐          └─────────────────┘
                             │  Claude API /   │
                             │  Claude CLI     │
                             └─────────────────┘
```

## File Structure

```
.architect/
├── system.yaml
├── index.json
├── analysis/
│   ├── cache.json          # Tracks diff hash → analysis mapping
│   ├── summary.md          # Overall diff summary
│   └── domains/
│       ├── apps.md         # Per-domain analysis
│       ├── crates.md
│       └── ...
└── daemon.sock
```

### cache.json Schema

```json
{
  "last_diff_hash": "sha256:abc123...",
  "last_analyzed": "2024-01-29T10:30:00Z",
  "domains_analyzed": ["apps", "crates"],
  "analysis_version": 1
}
```

### summary.md Schema

```markdown
# Diff Analysis

**Generated**: 2024-01-29 10:30:00
**Comparing**: main → HEAD
**Files Changed**: 45

## Summary
[One paragraph describing the overall intent of these changes]

## Key Changes
- [Semantic bullet point 1]
- [Semantic bullet point 2]
- [Semantic bullet point 3]

## Architectural Impact
- **Domains affected**: apps
- **Layers affected**: ui
- **Flows affected**: none

## Risk Assessment
- **Breaking changes**: None detected
- **Security**: No sensitive files modified
- **Performance**: No performance-critical paths affected
```

### domains/apps.md Schema

```markdown
# Domain: apps

**Files Changed**: 45
**Components Affected**: desktop

## Summary
Removing the embedded chat feature from the desktop application.

## Changes by Component

### desktop (+13 -2847)
The chat feature is being completely removed:
- **UI Components removed**: 15 React components for chat interface
- **Backend removed**: Transport layer, message handling, tool integrations
- **Dependencies**: Removed @anthropic/sdk from package.json

### Reason
[Inferred or stated reason for changes]

## Impact on Flows
No defined flows are affected by these changes.
```

## Implementation Steps

### Step 1: Create internal/claude/ package

```go
// internal/claude/client.go
package claude

type Client struct {
    rootPath string
    apiKey   string  // Optional: for direct API calls
    useCLI   bool    // Use `claude` CLI instead of API
}

func NewClient(rootPath string) *Client
func (c *Client) Analyze(prompt string) (string, error)
```

```go
// internal/claude/cache.go
package claude

type AnalysisCache struct {
    LastDiffHash    string    `json:"last_diff_hash"`
    LastAnalyzed    time.Time `json:"last_analyzed"`
    DomainsAnalyzed []string  `json:"domains_analyzed"`
    Version         int       `json:"analysis_version"`
}

func LoadCache(rootPath string) (*AnalysisCache, error)
func (c *AnalysisCache) Save(rootPath string) error
func (c *AnalysisCache) IsStale(currentDiffHash string) bool
```

```go
// internal/claude/analyze.go
package claude

type DiffAnalysis struct {
    Summary        string
    DomainAnalyses map[string]*DomainAnalysis
}

type DomainAnalysis struct {
    Domain     string
    Summary    string
    Components map[string]string  // component -> summary
    Impact     string
}

func (c *Client) AnalyzeDiff(diff *git.DiffResult, system *model.System) (*DiffAnalysis, error)
```

### Step 2: Create prompt templates

```go
// internal/claude/prompts.go
package claude

const SummaryPrompt = `You are analyzing a git diff for architectural impact.

## Project Structure
%s

## Git Diff (staged changes only)
%s

## Files by Domain
%s

Produce a concise analysis in this exact format:

# Diff Analysis

## Summary
[One paragraph: what is the intent of these changes?]

## Key Changes
[3-5 bullet points of semantic changes, NOT file lists]

## Architectural Impact
- Domains affected: [list]
- Layers affected: [list]
- Risk level: [low/medium/high]

## Risk Assessment
[One paragraph on breaking changes, security, performance]
`

const DomainPrompt = `Analyze changes to the "%s" domain.

## Domain Structure
%s

## Changed Files in This Domain
%s

## Full Diff for These Files
%s

Produce analysis in this format:

# Domain: %s

## Summary
[What is changing in this domain and why?]

## Changes by Component
[For each affected component, describe WHAT changed semantically]

## Impact
[How does this affect the rest of the system?]
`
```

### Step 3: Add diff hashing

```go
// internal/git/diff.go - add this function

func (d *DiffResult) Hash() string {
    h := sha256.New()
    for _, change := range d.Changes {
        h.Write([]byte(change.Path))
        h.Write([]byte(change.Status))
    }
    return fmt.Sprintf("sha256:%x", h.Sum(nil))
}
```

### Step 4: Integrate into daemon

```go
// internal/daemon/daemon.go - extend State

type State struct {
    System   *model.System
    Index    *index.Index
    Diff     *git.DiffResult
    Analysis *claude.DiffAnalysis  // NEW
}

// Add analysis trigger when diff changes
func (d *Daemon) onDiffChanged(newDiff *git.DiffResult) {
    cache := claude.LoadCache(d.rootPath)
    newHash := newDiff.Hash()

    if cache.IsStale(newHash) {
        // Trigger async analysis
        go d.analyzeInBackground(newDiff)
    }
}

func (d *Daemon) analyzeInBackground(diff *git.DiffResult) {
    client := claude.NewClient(d.rootPath)
    analysis, err := client.AnalyzeDiff(diff, d.state.System)
    if err != nil {
        log.Printf("Analysis failed: %v", err)
        return
    }

    d.state.Analysis = analysis
    d.broadcastStateUpdate()
}
```

### Step 5: Update TUI diff view

```go
// internal/tui/views.go - new function

func renderSemanticDiffView(m Model) string {
    var b strings.Builder

    // Title
    b.WriteString(titleStyle.Render("Diff Analysis"))
    b.WriteString("\n\n")

    if m.analysis == nil {
        b.WriteString("Analyzing changes...\n")
        b.WriteString(spinnerStyle.Render("⣾"))
        return b.String()
    }

    // Summary section
    b.WriteString(headerStyle.Render("## Summary"))
    b.WriteString("\n")
    b.WriteString(m.analysis.Summary)
    b.WriteString("\n\n")

    // Per-domain sections
    for domain, domainAnalysis := range m.analysis.DomainAnalyses {
        b.WriteString(headerStyle.Render(fmt.Sprintf("## %s", domain)))
        b.WriteString("\n")
        b.WriteString(domainAnalysis.Summary)
        b.WriteString("\n\n")
    }

    // Footer
    b.WriteString(footerStyle.Render("r raw diff  •  a re-analyze  •  q quit"))

    return b.String()
}
```

### Step 6: Add keybindings

```go
// internal/tui/model.go - Update key handling

case msg.String() == "a":
    if m.currentView == DiffView {
        // Trigger re-analysis
        return m, triggerAnalysis(m.ipcClient)
    }

case msg.String() == "r":
    if m.currentView == DiffView && m.showingAnalysis {
        // Toggle to raw diff view
        m.showingAnalysis = false
        return m, nil
    }
```

## Data Flow

### On TUI Start (Diff View)

```
1. TUI opens → connects to daemon
2. Daemon returns state (including analysis if cached)
3. If analysis is nil OR cache is stale:
   a. TUI shows "Analyzing..." with spinner
   b. Daemon triggers background analysis
   c. Claude generates summary.md + domains/*.md
   d. Daemon broadcasts update
   e. TUI re-renders with analysis
4. If analysis is cached and fresh:
   a. TUI renders analysis immediately
```

### On Git Changes

```
1. fsnotify detects file change
2. Daemon recalculates diff
3. Daemon computes new diff hash
4. If hash changed:
   a. Invalidate analysis cache
   b. If TUI is on diff view, show "Analyzing..."
   c. Trigger background analysis
   d. Broadcast when complete
```

## Configuration

Add to `.architect/config.yaml` (optional):

```yaml
analysis:
  enabled: true
  auto_analyze: true  # Analyze on diff view open
  provider: "cli"     # "cli" or "api"
  model: "claude-sonnet-4-20250514"  # For API provider
```

## CLI Commands

```bash
# Manual analysis
architect analyze

# View current analysis
architect analysis

# Clear analysis cache
architect analyze --clear-cache
```

## Open Questions

1. **API vs CLI**:
   - CLI: Simpler, uses user's existing claude auth
   - API: Faster, can batch requests, needs API key
   - Recommendation: Start with CLI, add API option later

2. **Analysis scope**:
   - Always analyze all affected domains?
   - Or only domains with significant changes (>10 files)?

3. **Streaming**:
   - Show analysis as it streams in?
   - Or wait for complete response?

4. **Cost control**:
   - Add token/cost estimation before analysis?
   - Rate limit re-analysis?

## Implementation Order

1. `internal/claude/cache.go` - Diff hashing and cache management
2. `internal/claude/prompts.go` - Prompt templates
3. `internal/claude/client.go` - Claude CLI integration
4. `internal/claude/analyze.go` - Analysis orchestration
5. Update daemon to trigger analysis
6. Update TUI to display analysis
7. Add `architect analyze` CLI command
8. Add config options
