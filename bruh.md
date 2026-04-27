# Architect Project Handoff - Phase 1 Complete

**Date:** 2026-02-05  
**Status:** Phase 1 (Static Mirror) Complete - Ready for Phase 2  
**Next:** Social + Runtime Mirror (Sprints 9-16)

---

## TL;DR

Built the foundation of a "System Cognition Layer" that replaces code view with architecture view. TypeScript parser, in-memory graph storage, import resolution, and interactive TUI all working. 14 nodes, 2 edges from 3 test files. Ready to add git history mining and runtime observation.

---

## What Was Built

### 1. Core Data Models (`pkg/types/`)

```go
// The unified graph model - everything compiles to this
Node {
    ID, Type, Name
    Location { FilePath, Line, Column }
    Architecture { Layer, Domain, Component }
    Confidence { Score, Source, Reasoning }
    Temporal { CreatedAt, ModifiedAt, Authors }
    Runtime { CallCount, Latency, ErrorRate } // Phase 3
}

Edge {
    SourceID, TargetID, Type
    Confidence, IsDirect
}
```

**Key insight:** Confidence scoring from day 1. Every architectural assertion carries a confidence score (0-1) and reasoning ("Detected via static analysis").

### 2. Parser Pipeline (`internal/parser/typescript/`)

**Decision:** MVP uses regex-based parsing, not Tree-sitter.

**Why:** Tree-sitter bindings were painful, regex works for 80% of cases, we can upgrade later without changing interfaces.

**What it parses:**
- Import statements (named, default, namespace)
- Export statements (functions, classes, interfaces, variables)
- Function declarations
- Class declarations
- Interface declarations
- Variable declarations (including React components)

**Layer detection:** Path-based heuristics
```
src/components/ -> ui
src/api/        -> api
src/services/   -> service
src/db/         -> data
src/utils/      -> platform
```

### 3. Graph Storage (`internal/storage/memory/`)

**Decision:** In-memory store for MVP, Neo4j for production later.

**Features:**
- Thread-safe (sync.RWMutex)
- Indexed by layer, domain, file path
- Graph traversal (BFS with depth limit)
- Search by name
- Stats (nodes, edges, layers, domains)

**Interface:** `types.GraphStore` - swap implementations without changing callers.

### 4. Graph Builder (`internal/graph/`)

**Two-phase build process:**
1. Parse all files, collect nodes, index exports
2. Resolve imports, create edges between imports and exports

**Import resolution:**
- Relative paths: `../utils/helpers` → `src/utils/helpers.ts`
- Index files: `../utils` → `src/utils/index.ts`
- Extensions tried: `.ts`, `.tsx`, `.js`, `/index.ts`, etc.

**Cycle detection:** DFS with recursion stack - finds circular dependencies.

### 5. HTTP API (`internal/api/`)

Endpoints:
```
GET  /health              → Health check
GET  /v1/nodes           → List/search nodes
GET  /v1/nodes/{id}      → Get node by ID
GET  /v1/edges/{nodeId}  → Get edges for node
GET  /v1/search?q=foo    → Search nodes
GET  /v1/layers          → List layers
GET  /v1/layers/{layer} → Nodes in layer
POST /v1/impact          → Impact analysis (transitive deps)
POST /v1/index           → Index new files
```

### 6. CLI Tools

**architect-analyze** (`cmd/architect-analyze/`):
```bash
$ architect-analyze /path/to/project
📁 Found 3 TypeScript/JavaScript files
✅ Built graph: 14 nodes, 2 edges
📊 Architecture Statistics:
   Nodes:   14
   Edges:   2
   Layers:  3
   Domains: 0
🏗️  Layers:
   ui: 6 nodes
   service: 5 nodes
   platform: 3 nodes
✅ No circular dependencies found
```

**architect-tui** (`cmd/architect-tui/`):
- Interactive Bubble Tea interface
- Filter by layer (keys 1-5)
- View node details
- Search/filter nodes
- Confidence visualization

---

## Architecture Decisions

### 1. Regex > Tree-sitter (for now)
Tree-sitter Go bindings were problematic. Regex handles 80% of cases. Interface is abstracted so we can swap later.

### 2. In-Memory > Neo4j (for now)
Zero setup for users. Fast iteration. Interface allows swapping to Neo4j when we need persistence.

### 3. Confidence Scoring from Day 1
Every node has `Confidence { Score, Source, Reasoning }`. Sets us up for Three Mirrors convergence.

### 4. Zero Config
No YAML files required. Auto-detects project type, layer from paths. Convention over configuration.

### 5. Layer Detection from Paths
Simple, fast, works for most projects. Future: use imports + ML for ambiguous cases.

---

## Code Organization

```
.
├── pkg/types/              # Core types (Node, Edge, GraphStore interface)
├── internal/
│   ├── parser/
│   │   └── typescript/     # TypeScript parser (regex-based)
│   ├── storage/
│   │   └── memory/         # In-memory graph store
│   ├── graph/
│   │   └── builder.go      # Graph construction, import resolution
│   └── api/
│       └── server.go       # HTTP REST API
├── cmd/
│   ├── architect-analyze/  # CLI analysis tool
│   └── architect-tui/      # Interactive TUI
└── SPEC.md                 # Full specification
```

---

## What's Working

| Feature | Status | Notes |
|---------|--------|-------|
| TypeScript parsing | ✅ | Regex-based, 80% coverage |
| Import extraction | ✅ | Named, default, namespace imports |
| Export detection | ✅ | Functions, classes, interfaces, vars |
| Layer detection | ✅ | Path-based heuristics |
| Graph construction | ✅ | Import → export edge resolution |
| Cycle detection | ✅ | DFS-based |
| In-memory storage | ✅ | Thread-safe, indexed |
| HTTP API | ✅ | REST endpoints |
| CLI analyze | ✅ | Static analysis output |
| TUI viewer | ✅ | Interactive, layer filters |

---

## Phase 2: Social + Runtime Mirror (Next)

### Sprint 9-10: Git Mining

**Goal:** Extract patterns from git history

**Tasks:**
- [ ] Parse git log (commits, authors, timestamps)
- [ ] Co-change detection (files changed together)
- [ ] Author attribution (who owns what)
- [ ] Change frequency tracking
- [ ] TimescaleDB integration (temporal storage)

**Output:**
```go
TemporalMetadata {
    CommitCount: 47
    Authors: ["alice", "bob", "charlie"]
    ChangeFrequency: {7d: 3, 30d: 12, 90d: 47}
    Trend: 0.3  // Increasing
}
```

### Sprint 11-12: Runtime SDK

**Goal:** Opt-in observation of running applications

**TypeScript SDK:**
```typescript
import { architect } from '@architect/sdk';

// Start observation
architect.start({
  sampleRate: 0.1,
  includeProps: false
});

// Automatic tracking
const Button = () => {
  // Tracks: Component rendered, props, parent
  return <button>Click</button>;
};
```

**Tasks:**
- [ ] TypeScript SDK package
- [ ] React component tracking
- [ ] API call tracing
- [ ] Database query observation
- [ ] OpenTelemetry compatibility

### Sprint 13-14: Runtime Observation

**Goal:** Collect runtime data and validate static analysis

**Dead code detection:**
- Static says: "This function exists"
- Runtime says: "Never called in 30 days"
- Result: Low confidence, suggest deletion

**Tasks:**
- [ ] Runtime data ingestion
- [ ] Static vs runtime comparison
- [ ] Dead code detection
- [ ] Hot path identification

### Sprint 15-16: Convergence

**Goal:** Merge Static + Social + Runtime into unified confidence

**Three Mirrors Convergence:**
```go
func Converge(static, social, runtime Confidence) Confidence {
    // Weight by recency and source reliability
    weights := map[Mirror]float64{
        Static:  0.4,  // Structure
        Social:  0.3,  // Team patterns
        Runtime: 0.3,  // Ground truth
    }
    
    // Weighted average
    score = static*0.4 + social*0.3 + runtime*0.3
    
    // Boost for agreement
    if static > 0.8 && runtime > 0.8 {
        score = min(score * 1.2, 1.0)
    }
    
    return Confidence{
        Score: score,
        Source: Merged,
        Contributions: [...],
        Reasoning: "Static + Runtime agree",
    }
}
```

**Deliverable:** Runtime-validated architecture with dead code detection

---

## Key Interfaces to Implement

### 1. GitStore (temporal data)
```go
type GitStore interface {
    WriteCommit(ctx, Commit) error
    WriteChangeEvent(ctx, ChangeEvent) error
    GetCommits(ctx, opts) ([]Commit, error)
    GetChangeFrequency(ctx, nodeID) (ChangeFrequency, error)
    GetAuthors(ctx, nodeID) ([]string, error)
}
```

### 2. RuntimeStore (observation data)
```go
type RuntimeStore interface {
    WriteObservation(ctx, Observation) error
    GetCallCount(ctx, nodeID, timeRange) (int, error)
    GetLatency(ctx, nodeID) (float64, error)
    IsActive(ctx, nodeID) (bool, error)
}
```

### 3. Mirror interface (for convergence)
```go
type Mirror interface {
    Name() string
    Analyze(ctx, scope) (*MirrorResult, error)
    Weight() float64
}
```

---

## Testing Strategy

Current state:
- Parser tests: ✅
- Storage tests: ✅
- Builder tests: ✅

Add for Phase 2:
- Git mining tests (use temp git repo)
- Runtime SDK tests (mock observations)
- Convergence tests (test weight calculations)

---

## Known Issues / Technical Debt

1. **Duplicate nodes:** Parser creates duplicates for imports/exports. Need deduplication logic in builder.

2. **Import resolution:** Only handles relative imports. Absolute imports (aliases) need tsconfig.json parsing.

3. **Layer confidence:** Always 100% from path detection. Should be confidence-based ("probably UI layer").

4. **No persistence:** In-memory only. Need Neo4j for production.

5. **Regex parser:** Will fail on complex TypeScript. Plan to migrate to Tree-sitter.

---

## Running the Project

```bash
# Build
make build

# Analyze a project
./bin/architect-analyze /path/to/project

# Interactive TUI
./bin/architect-tui /path/to/project

# Run tests
go test ./...

# Test on sample project
mkdir -p /tmp/test/src/{components,services,utils}
# ... create some .ts files ...
./bin/architect-analyze /tmp/test
```

---

## Resources

- **SPEC.md** - Full specification with GraphQL schemas, data models, phases
- **ARCHITECT_HANDOFF.md** - Original vision document
- **SWARM_TASKS.md** - 20 TUI view variants (future work)

---

## Contact

This handoff was generated after completing Phase 1. Next agent should start with Sprint 9 (Git Mining).

**Key files to read first:**
1. `SPEC.md` - Full spec
2. `pkg/types/node.go` - Core types
3. `internal/graph/builder.go` - Graph construction
4. This file (`bruh.md`) - Project status

---

*"Architecture is emergent, not prescribed."*
