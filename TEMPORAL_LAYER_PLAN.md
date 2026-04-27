# Temporal & Layer Detection Implementation Plan

## Current State Analysis

### Layer Detection (Working but Basic)
**Location**: `internal/discover/layers.go`

**Current approach**:
- Path-based pattern matching (keywords in directories)
- ~120 hardcoded patterns across 7 layers
- No semantic analysis of code content
- No framework-specific detection

**Limitations**:
- React components in `components/` → UI layer (correct)
- But custom hooks in `hooks/` → no detection (should be state layer)
- Redux store files not specifically detected
- No detection of state management patterns

### Temporal View (Working but Limited)
**Location**: `internal/tui/render-timeline.go`, `internal/git/diff.go`

**Current approach**:
- Git commit history with component mapping
- Activity bars showing when components changed
- Timeline of commits with change stats

**Limitations**:
- No architectural drift detection
- No coupling evolution tracking
- No "architecture snapshot" at each point in time
- Missing: "Week 1 vs Week 4: coupling increased 23%"

---

## Implementation Plan

### Phase 1: Enhanced Layer Detection (Week 1)

#### 1.1 Framework-Specific Layer Detection
Create `internal/discover/layers_framework.go`:

```go
// Frontend layer detection for specific frameworks
type FrameworkLayerDetector struct {
    Framework string // "react", "vue", "angular", "svelte"
}

func (d *FrameworkLayerDetector) DetectLayer(filePath string, ast *ParsedFile) LayerInfo {
    // React-specific detection:
    // - *.tsx with JSX → UI
    // - hooks/use*.ts → State (if uses useState/useReducer) or Domain (if business logic)
    // - store/*.ts with configureStore → State
    // - api/*.ts with RTK Query/axios → Data
    // - utils/*.ts with pure functions → Domain
}
```

**Key features**:
- Parse imports to determine dependencies
- Detect state management libraries (Redux, Zustand, Jotai, Context)
- Detect data fetching patterns (React Query, SWR, RTK Query)
- Classify hooks by their dependencies

#### 1.2 Content-Aware Layer Detection
Create `internal/discover/layers_content.go`:

```go
// Analyze file content to determine layer
func AnalyzeContentLayer(filePath string, content []byte) (string, float64) {
    // Returns layer + confidence score
    
    // UI indicators:
    // - Contains JSX/TSX syntax → UI (0.9 confidence)
    // - Imports React/Component → UI (0.8 confidence)
    // - Uses styled-components/tailwind → UI (0.7 confidence)
    
    // State indicators:
    // - Exports store/reducer/slice → State (0.9 confidence)
    // - Uses createContext/useReducer → State (0.8 confidence)
    
    // Data indicators:
    // - Exports API client/fetch function → Data (0.9 confidence)
    // - Imports axios/fetch → Data (0.6 confidence)
}
```

#### 1.3 Confidence Scoring for Layers
Extend `internal/discover/layers.go`:

```go
type LayerAssignment struct {
    Layer      string
    Confidence float64 // 0.0 - 1.0
    Reasoning  string  // Why this layer was assigned
    Method     string  // "path_pattern", "content_analysis", "framework_detection"
}

func InferLayerWithConfidence(path string, content []byte) LayerAssignment {
    // Try multiple methods and combine scores
    pathLayer := detectFromPath(path)      // Weight: 0.4
    contentLayer := detectFromContent(path, content)  // Weight: 0.6
    
    // Weighted combination
    return combineScores(pathLayer, contentLayer)
}
```

---

### Phase 2: Temporal Architecture Evolution (Week 2)

#### 2.1 Architecture Snapshots
Create `internal/temporal/snapshot.go`:

```go
// ArchitectureSnapshot captures the state at a point in time
type ArchitectureSnapshot struct {
    CommitHash    string
    Timestamp     time.Time
    Components    map[string]ComponentSnapshot
    Dependencies  map[string][]string  // component -> dependencies
    Metrics       ArchitectureMetrics
}

type ArchitectureMetrics struct {
    CouplingScore     float64 // Average dependencies per component
    LayerViolations   int
    DeadCodeCount     int     // Components with no incoming deps
    ComplexComponents []string // Components with > 10 dependencies
}

// TakeSnapshot creates an architecture snapshot at a commit
func TakeSnapshot(rootPath, commitHash string) (*ArchitectureSnapshot, error) {
    // 1. Checkout commit (or use git show)
    // 2. Parse system.yaml
    // 3. Build dependency graph
    // 4. Calculate metrics
    // 5. Store in SQLite
}
```

#### 2.2 Temporal Graph Store
Extend `internal/graph/store.go`:

```sql
-- New tables for temporal tracking
CREATE TABLE architecture_snapshots (
    commit_hash TEXT PRIMARY KEY,
    timestamp DATETIME,
    coupling_score REAL,
    layer_violations INTEGER,
    metrics_json TEXT
);

CREATE TABLE temporal_dependencies (
    commit_hash TEXT,
    source_component TEXT,
    target_component TEXT,
    FOREIGN KEY (commit_hash) REFERENCES architecture_snapshots(commit_hash)
);

CREATE TABLE component_evolution (
    component_id TEXT,
    commit_hash TEXT,
    layer TEXT,
    file_count INTEGER,
    PRIMARY KEY (component_id, commit_hash)
);
```

#### 2.3 Drift Detection
Create `internal/temporal/drift.go`:

```go
type DriftType string
const (
    DriftCouplingIncreased DriftType = "coupling_increased"
    DriftLayerViolation    DriftType = "layer_violation"
    DriftResponsibility    DriftType = "responsibility_shift"
    DriftNewAntiPattern    DriftType = "new_anti_pattern"
)

type DriftEvent struct {
    Type        DriftType
    CommitHash  string
    Description string
    Severity    string // "low", "medium", "high", "critical"
    Components  []string
}

// DetectDrift compares two snapshots and identifies architectural changes
func DetectDrift(before, after *ArchitectureSnapshot) []DriftEvent {
    var drifts []DriftEvent
    
    // Check coupling changes
    couplingDelta := after.Metrics.CouplingScore - before.Metrics.CouplingScore
    if couplingDelta > 0.2 {
        drifts = append(drifts, DriftEvent{
            Type:        DriftCouplingIncreased,
            Description: fmt.Sprintf("Coupling increased by %.0f%%", couplingDelta*100),
            Severity:    "high",
        })
    }
    
    // Check for new layer violations
    if after.Metrics.LayerViolations > before.Metrics.LayerViolations {
        // Find which components introduced violations
    }
    
    return drifts
}
```

---

### Phase 3: Enhanced Temporal View (Week 3)

#### 3.1 Timeline Scrubbing Interface
Extend `internal/tui/render-timeline.go`:

```go
// TimelineScrubber allows navigating through architecture history
type TimelineScrubber struct {
    Commits    []git.Commit
    Snapshots  map[string]*temporal.ArchitectureSnapshot
    CurrentIdx int  // Which commit we're viewing
}

// Render evolution visualization
func (t *TimelineScrubber) RenderArchitectureEvolution() string {
    // Show before/after architecture diagrams
    // Example:
    // Week 1                    Week 4
    // ┌───────┐                ┌───────┐
    // │ Auth  │                │ Auth  │───┐
    // └───┬───┘                └───┬───┘   │
    //     │                        │       │
    // ┌───▼───┐                ┌───▼───┐ ┌─▼───┐
    // │ User  │                │ User  │ │Order│
    // └───────┘                └───┬───┘ └──┬──┘
    //                              │        │
    //                         ┌────▼────┐ ┌──▼──┐
    //                         │ Shared  │←┘     │
    //                         └─────────┘       │
    //                                           ▼
    //                                      ┌─────────┐
    //                                      │ Monolith│ ⚠️
    //                                      └─────────┘
}
```

#### 3.2 Drift Alerts in Timeline
Add to timeline view:

```go
func renderDriftMarkers(commits []git.Commit, drifts []temporal.DriftEvent) string {
    // Show warning icons on commits where drift occurred
    // Allow pressing 'd' to see drift details
}
```

#### 3.3 Coupling Heatmap Over Time
Create `internal/tui/coupling_heatmap.go`:

```go
// Show how coupling has changed between components over time
func RenderCouplingHeatmap(snapshots []temporal.ArchitectureSnapshot) string {
    // Matrix view: Component x Component
    // Color intensity shows coupling strength
    // Animation shows evolution over time
}
```

---

### Phase 4: Integration & Polish (Week 4)

#### 4.1 Git Hook Integration
Create `internal/hooks/post-commit.go`:

```go
// Post-commit hook automatically creates architecture snapshot
func PostCommit(rootPath string) error {
    // Get current commit hash
    // Take architecture snapshot
    // Compare with previous snapshot
    // If drift detected, store alert
    return nil
}
```

#### 4.2 Confidence Visualization in TUI
Update all views to show confidence:

```go
// In render functions, show confidence via opacity/color
func renderComponentWithConfidence(name string, confidence float64) string {
    if confidence >= 0.8 {
        return lipgloss.NewStyle().Foreground(color.HighConfidence).Render(name)
    } else if confidence >= 0.5 {
        return lipgloss.NewStyle().Foreground(color.MediumConfidence).Render(name)
    } else {
        // Ghosted style for low confidence
        return lipgloss.NewStyle().
            Foreground(color.LowConfidence).
            Italic(true).
            Render(name + " ?")
    }
}
```

#### 4.3 Layer Violation Detection
Create `internal/analysis/layer_violations.go`:

```go
type LayerViolation struct {
    SourceComponent string
    SourceLayer     string
    TargetComponent string
    TargetLayer     string
    ViolationType   string // "upward_dependency", "layer_skip"
}

// DetectLayerViolations finds components that break layer rules
func DetectLayerViolations(system *model.System, deps map[string][]string) []LayerViolation {
    // Layer order: ui < api < service < worker < connector < data < platform
    // Lower layers should NOT depend on higher layers
}
```

---

## File Structure

```
internal/
├── discover/
│   ├── layers.go              # Existing - path-based detection
│   ├── layers_framework.go    # NEW - framework-specific detection
│   ├── layers_content.go      # NEW - content analysis detection
│   └── layers_confidence.go   # NEW - confidence scoring
├── temporal/
│   ├── snapshot.go            # NEW - architecture snapshots
│   ├── drift.go               # NEW - drift detection
│   ├── metrics.go             # NEW - architecture metrics
│   └── store.go               # NEW - temporal storage
├── analysis/
│   └── layer_violations.go    # NEW - violation detection
└── tui/
    ├── render-timeline.go     # Existing - enhance with drift
    ├── coupling_heatmap.go    # NEW - coupling visualization
    └── confidence_render.go   # NEW - confidence-aware rendering
```

---

## Implementation Order

### Week 1: Enhanced Layer Detection
1. [ ] Create `layers_content.go` with basic content analysis
2. [ ] Add React/Vue specific patterns to `layers_framework.go`
3. [ ] Integrate confidence scoring into existing layer detection
4. [ ] Update TUI to show confidence levels

### Week 2: Temporal Snapshots
1. [ ] Create snapshot data structures
2. [ ] Extend graph store with temporal tables
3. [ ] Implement snapshot creation from git history
4. [ ] Store snapshots in SQLite

### Week 3: Drift Detection & Visualization
1. [ ] Implement drift detection algorithms
2. [ ] Enhance timeline view with drift markers
3. [ ] Create coupling heatmap view
4. [ ] Add architecture evolution visualization

### Week 4: Integration
1. [ ] Git hook for automatic snapshots
2. [ ] Layer violation detection
3. [ ] Polish UI/UX
4. [ ] Testing and refinement

---

## Success Criteria

1. **Layer Detection**: 
   - [ ] Detect UI components with > 90% accuracy
   - [ ] Detect state management with > 80% accuracy
   - [ ] Show confidence scores for all layer assignments

2. **Temporal**:
   - [ ] Can view architecture at any point in git history
   - [ ] Detect coupling increases > 20%
   - [ ] Show layer violation introductions

3. **Drift Detection**:
   - [ ] Alert on architectural degradation
   - [ ] Track component responsibility shifts
   - [ ] Identify dead code (no deps for 30+ days)
