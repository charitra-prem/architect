# Architect TUI Variants - Agent Swarm Tasks

## Project Overview

Build different TUI (Terminal User Interface) variants for the Architect codebase observability tool. The tool is written in Go using Bubble Tea framework with an IPC daemon architecture.

## Core Architecture

```
┌─────────────┐     IPC      ┌──────────────┐
│   TUI App   │◄────────────►│    Daemon    │
│  (Bubbletea)│  JSON-RPC    │  (Indexer)   │
└──────┬──────┘              └──────────────┘
       │
       ▼
┌──────────────┐
│  Multiple    │
│  View Modes  │
└──────────────┘
```

## Existing Views (Working)
1. Domain View - Hierarchical domain/component structure
2. Layer View - Architecture layer organization
3. Flow View - User/data flows
4. Diff View - Git diff with multiple groupings (domain/layer/flow)

## New TUI Variants to Build

### Variant 1: Graph Topology View (Network/Graph Visualization)
**Agent**: swarm-01
**Description**: Visualize codebase as a force-directed graph showing component connections and dependencies
**Features**:
- ASCII-art graph rendering of component dependencies
- Highlight changed components in diff mode
- Show edge weights (coupling strength)
- Interactive node selection
**Key Bindings**: Arrow keys to navigate nodes, Enter to expand, +/- to zoom
**Files to Create**:
- `internal/tui/graphview.go` - Graph rendering logic
- `internal/tui/graph/layout.go` - Force-directed layout algorithm
- `internal/tui/graph/ascii.go` - ASCII canvas rendering

### Variant 2: Temporal Evolution View (Timeline)
**Agent**: swarm-02
**Description**: Show how the codebase evolved over time (git history visualization)
**Features**:
- Timeline of architectural changes
- Heat map of code churn over time
- Show when components were added/modified
- Animated playback of evolution
**Key Bindings**: h/l to navigate time, space to play/pause, +/- for speed
**Files to Create**:
- `internal/tui/temporal.go` - Timeline rendering
- `internal/git/history.go` - Git log analysis
- `internal/tui/timeline/renderer.go` - Timeline visualization

### Variant 3: Impact Blast Radius
**Agent**: swarm-03
**Description**: Show what parts of the system are affected by a change (downstream impact)
**Features**:
- Ripple effect visualization from changed files
- Show direct and transitive dependencies
- Risk scoring per affected component
- Color-coded impact levels
**Key Bindings**: Select file, press 'b' to show blast radius, 1-3 for depth
**Files to Create**:
- `internal/tui/blast.go` - Blast radius visualization
- `internal/analysis/impact.go` - Impact analysis engine
- `internal/tui/radial/ascii.go` - Radial tree rendering

### Variant 4: Dependency Tree Navigator
**Agent**: swarm-04
**Description**: Interactive tree view of all dependencies (internal and external)
**Features**:
- Collapsible tree of imports/dependencies
- Show circular dependencies
- External vs internal dependency coloring
- Version change indicators
**Key Bindings**: j/k to navigate, h/l to collapse/expand, 'e' for external only
**Files to Create**:
- `internal/tui/deptree.go` - Dependency tree view
- `internal/discover/deps.go` - Dependency extraction
- `internal/tui/tree/ascii.go` - Tree rendering utilities

### Variant 5: Risk Assessment Dashboard
**Agent**: swarm-05
**Description**: AI-powered risk scoring for current changes
**Features**:
- Risk score for current diff (0-100)
- Category breakdown (security, performance, complexity)
- Suggestions for safer changes
- Comparison to historical risk patterns
**Key Bindings**: 'r' for details, 'a' for analysis refresh, numbers for categories
**Files to Create**:
- `internal/tui/riskview.go` - Risk dashboard UI
- `internal/analysis/risk.go` - Risk calculation engine
- `internal/claude/risk.go` - AI risk prompts

### Variant 6: Code Churn Heatmap
**Agent**: swarm-06
**Description**: Heat map visualization of file change frequency
**Features**:
- Directory tree with heat coloring
- Show hot spots (frequently changed files)
- Stability indicators
- Integration with git log
**Key Bindings**: 'h' toggle heatmap, 't' for time range selection
**Files to Create**:
- `internal/tui/heatmap.go` - Heatmap visualization
- `internal/git/churn.go` - Churn calculation
- `internal/tui/colors/heatmap.go` - Heat color generation

### Variant 7: Semantic Cluster View
**Agent**: swarm-07
**Description**: Group related components by semantic similarity (AI-powered)
**Features**:
- Clusters of similar functionality
- Auto-grouping suggestions
- Inter-cluster dependency visualization
- Cluster cohesion metrics
**Key Bindings**: 'c' to recalculate, 's' for similarity threshold
**Files to Create**:
- `internal/tui/clusters.go` - Cluster visualization
- `internal/analysis/clusters.go` - Clustering algorithm
- `internal/claude/semantic.go` - AI semantic analysis

### Variant 8: Cross-Reference Navigator
**Agent**: swarm-08
**Description**: Jump between related files based on symbols, imports, and AI relationships
**Features**:
- Symbol cross-references
- Import relationship navigation
- "Files that change together" suggestions
- Back/forward navigation history
**Key Bindings**: 'x' for cross-references, 'b'/'f' for back/forward
**Files to Create**:
- `internal/tui/xref.go` - Cross-reference navigator
- `internal/index/symbols.go` - Symbol indexing
- `internal/analysis/coupling.go` - Change coupling detection

### Variant 9: Layer Violation Detector
**Agent**: swarm-09
**Description**: Highlight architecture layer violations and anti-patterns
**Features**:
- Visual indicator for layer violations
- Architecture fitness function scores
- Drift from defined architecture
- Suggestions for fixes
**Key Bindings**: 'v' toggle violations, 'f' for fitness score
**Files to Create**:
- `internal/tui/violations.go` - Violation visualization
- `internal/analysis/layers.go` - Layer rule engine
- `internal/tui/badges.go` - Violation badge rendering

### Variant 10: Coupling Strength Matrix
**Agent**: swarm-10
**Description**: Matrix view showing coupling between all components
**Features**:
- NxN matrix of component coupling
- Color-coded strength indicators
- Sort by coupling strength
- Export coupling report
**Key Bindings**: 's' to sort, 'f' to filter, 'e' to export
**Files to Create**:
- `internal/tui/matrix.go` - Matrix view (complete placeholder)
- `internal/analysis/coupling.go` - Coupling calculation
- `internal/tui/matrix/ascii.go` - Matrix ASCII rendering

### Variant 11: Test Coverage Overlay
**Agent**: swarm-11
**Description**: Show test coverage overlaid on the architecture view
**Features**:
- Coverage percentage per component
- Uncovered code highlighting
- Test-to-code ratio visualization
- Coverage trend indicators
**Key Bindings**: 'c' toggle coverage, 't' for test files
**Files to Create**:
- `internal/tui/coverage.go` - Coverage overlay view
- `internal/discover/coverage.go` - Coverage file parsing
- `internal/tui/bars.go` - Progress bar rendering

### Variant 12: Complexity Dashboard
**Agent**: swarm-12
**Description**: Code complexity metrics visualization
**Features**:
- Cyclomatic complexity heat map
- Cognitive complexity indicators
- Complexity trend over time
- Simplification suggestions
**Key Bindings**: 'm' for metrics, 't' for trends
**Files to Create**:
- `internal/tui/complexity.go` - Complexity visualization
- `internal/analysis/complexity.go` - Complexity calculation
- `internal/tui/charts/ascii.go` - ASCII chart rendering

### Variant 13: Ownership/Team View
**Agent**: swarm-13
**Description**: Show code ownership by team/developer (from CODEOWNERS or git history)
**Features**:
- Color-coded ownership
- Team boundary visualization
- Workload distribution
- Knowledge silo detection
**Key Bindings**: 'o' toggle ownership, 't' for team filter
**Files to Create**:
- `internal/tui/ownership.go` - Ownership visualization
- `internal/git/ownership.go` - Ownership extraction
- `internal/discover/codeowners.go` - CODEOWNERS parser

### Variant 14: Performance Hotspot Map
**Agent**: swarm-14
**Description**: Identify performance-critical paths and bottlenecks
**Features**:
- Hotspot indicators from profiling data
- Path visualization for critical flows
- Latency impact of changes
- Benchmark trend integration
**Key Bindings**: 'p' toggle performance view, 'b' for benchmarks
**Files to Create**:
- `internal/tui/performance.go` - Performance visualization
- `internal/discover/profiles.go` - Profile data parsing
- `internal/analysis/hotspots.go` - Hotspot analysis

### Variant 15: Security Surface Analyzer
**Agent**: swarm-15
**Description**: Highlight security-sensitive code and attack surfaces
**Features**:
- Security boundary visualization
- Exposure indicators for auth/validation code
- Secret detection warnings
- Dependency vulnerability indicators
**Key Bindings**: 's' toggle security view, 'v' for vulnerabilities
**Files to Create**:
- `internal/tui/security.go` - Security visualization
- `internal/analysis/security.go` - Security pattern detection
- `internal/claude/security.go` - AI security analysis

### Variant 16: Documentation Coverage View
**Agent**: swarm-16
**Description**: Show documentation coverage across the codebase
**Features**:
- Doc coverage per component
- README presence indicators
- API documentation status
- Doc-to-code ratio
**Key Bindings**: 'd' toggle docs, 'r' for README view
**Files to Create**:
- `internal/tui/docs.go` - Documentation view
- `internal/discover/docs.go` - Documentation detection
- `internal/tui/meters.go` - Gauge/meter rendering

### Variant 17: API Contract Diff
**Agent**: swarm-17
**Description**: Specialized diff for API endpoints and contracts
**Features**:
- Endpoint change visualization
- Request/response schema diff
- Breaking change detection
- OpenAPI spec comparison
**Key Bindings**: 'a' for API view, 'b' toggle breaking only
**Files to Create**:
- `internal/tui/apidiff.go` - API diff view
- `internal/discover/api.go` - API endpoint extraction
- `internal/analysis/apichanges.go` - API change detection

### Variant 18: Data Flow Tracker
**Agent**: swarm-18
**Description**: Trace how data moves through the system
**Features**:
- Data lineage visualization
- Source-to-sink tracking
- Transformation points highlighting
- Privacy-sensitive data indicators
**Key Bindings**: 'd' for data flow, 't' to trace specific field
**Files to Create**:
- `internal/tui/dataflow.go` - Data flow visualization
- `internal/analysis/lineage.go` - Data lineage tracking
- `internal/tui/tracer.go` - Flow tracer UI

### Variant 19: Refactoring Suggestion Panel
**Agent**: swarm-19
**Description**: AI-powered refactoring suggestions with preview
**Features**:
- Suggestion list with confidence scores
- Before/after preview
- One-click apply simulation
- Impact estimation
**Key Bindings**: 'r' for suggestions, 'p' for preview, 'a' to apply
**Files to Create**:
- `internal/tui/refactor.go` - Refactoring UI
- `internal/claude/refactor.go` - AI refactoring prompts
- `internal/tui/split.go` - Split panel rendering

### Variant 20: Files View (Complete Placeholder)
**Agent**: swarm-20
**Description**: File browser with architectural context
**Features**:
- File tree with component annotations
- Quick file preview
- Architecture-aware file search
- File-component mapping
**Key Bindings**: Standard vim bindings, 'p' for preview
**Files to Create**:
- `internal/tui/files.go` - Complete the placeholder Files view
- `internal/tui/filetree.go` - File tree component
- `internal/tui/preview.go` - File preview panel

## Shared Components to Create

### ASCII Rendering Library
- `internal/tui/canvas/canvas.go` - 2D canvas for ASCII graphics
- `internal/tui/canvas/draw.go` - Drawing primitives
- `internal/tui/canvas/text.go` - Text layout utilities

### Color and Styling
- `internal/tui/colors/palette.go` - Color definitions
- `internal/tui/colors/gradient.go` - Gradient generation
- `internal/tui/styles/common.go` - Shared lipgloss styles

### Layout Components
- `internal/tui/layout/flex.go` - Flexbox layout
- `internal/tui/layout/grid.go` - Grid layout
- `internal/tui/layout/scroll.go` - Scrollable regions

### Data Structures
- `internal/tui/types/tree.go` - Tree data structure
- `internal/tui/types/graph.go` - Graph data structure
- `internal/tui/types/matrix.go` - Matrix data structure

## Integration Points

Each view must:
1. Implement the `ViewRenderer` interface
2. Register in `internal/tui/model.go` View() switch
3. Add key bindings to keyMap struct
4. Update lineMap for cursor navigation
5. Handle IPC state updates

## Testing

Each variant must include:
- Unit tests for rendering logic
- Mock data for testing
- Keyboard navigation tests

## Style Guidelines

- Use Bubble Tea framework patterns
- Follow existing code structure
- Maintain cursor navigation consistency
- Support expand/collapse where applicable
- Color coding: Green=new, Red=deleted, Yellow=modified, Blue=info
