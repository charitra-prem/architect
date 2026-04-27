# Architect: Next-Generation Coding Tool - Handoff Document

**Created:** 2026-02-05  
**Context:** This document consolidates research, analysis, and design decisions for building a next-generation coding tool focused on architecture observability rather than line-by-line code editing.

---

## 1. Executive Summary

### The Vision
Build a **System Cognition Layer for Software** - not a code assistant, not a diagram tool, but a thinking layer that sits above the codebase and answers:
- What is this system made of?
- How do parts depend on each other?
- What changed over time?
- If I touch this, what explodes?
- How does code relate to deployment reality?

**The core goal:** Replace "code view" with "architecture view" as the primary development interface.

### Key Differentiator
Existing tools show files and diffs. This shows **system changes** - architectural impact, not just text changes.

**Old:** "Line 42 changed from foo() to bar()"  
**New:** "This PR modified Auth Flow, touched Session Lifecycle, increased Redis dependency, and introduced a new async boundary that affects Checkout latency"

---

## 2. The Three Mirrors Architecture

The ideal system uses three converging information sources:

### Mirror 1: Static (What the code says)
- AST parsing (imports, exports, types)
- Import graph analysis
- Git history mining (co-change patterns)
- **Confidence:** "Based on structure"

### Mirror 2: Social (What the team does)
- Recent PR patterns
- Author attribution ("@sarah does it this way")
- Review comment analysis
- Emerging convention detection
- **Confidence:** "Based on 12 recent PRs"

### Mirror 3: Runtime (What actually happens)
- Opt-in observation mode
- Component render tracking (frontend)
- API call tracing (backend)
- Database query observation
- **Confidence:** "Observed 2,847 times in production"

### Convergence
All three mirrors contribute to "ground truth" with weighted confidence:
- High confidence (90-100%): All three mirrors agree
- Medium confidence (50-90%): Two mirrors agree
- Low confidence (<50%): Single mirror, or conflicting

---

## 3. User Experience by Persona

### Junior Developer
**Pain point:** "I don't know where my code goes"  
**Solution:** Contextual guidance with social proof

```
You're adding a login feature...

┌─ Pattern detected ──────────────────────────────┐
│  12 similar UI components import from:          │
│  • @/domains/auth (8 uses) ← Most common        │
│  • @/hooks/useAuth (3 uses)                     │
│                                                 │
│  💬 @sarah chose @/domains/auth in #234:        │
│     "Abstracts API changes from UI"             │
│                                                 │
│  [Import @/domains/auth] [See examples]         │
└─────────────────────────────────────────────────┘
```

### Senior Frontend Engineer
**Pain point:** "What's the blast radius of my change?"  
**Solution:** Impact preview with runtime correlation

```
// You modified: auth/AuthService.ts
// Line 23: Added refreshToken parameter

┌─ Impact Preview ────────────────────────────────┐
│                                                  │
│  This change affects 8 files across 3 services: │
│                                                  │
│  Direct (4 files):        Transitive (4 files): │
│  • LoginForm.tsx          • UserDashboard.tsx   │
│  • useAuth.ts             • PaymentFlow.tsx     │
│  • AuthGuard.tsx                                │
│  • auth-middleware.ts                           │
│                                                  │
│  ⚠️  Runtime verification needed:               │
│     auth-middleware.ts is in critical path      │
│     (observed 2k req/min in production)         │
│                                                  │
│  📊 Historical: Similar changes caused:         │
│     • INCIDENT-2024-001 (token rotation bug)    │
│                                                  │
└─────────────────────────────────────────────────┘
```

### Tech Lead
**Pain point:** "Architecture drift across 20 engineers"  
**Solution:** Architecture weather report with trends

```
┌─ Architecture Weather Report: Week of Feb 5 ────┐
│                                                  │
│  🌤️  Overall: Healthy with scattered drift      │
│                                                  │
│  Trends:                                         │
│  ├── Coupling: 32 → 28 (▼ 12%)  ✅ Improving    │
│  ├── New Patterns: 2                             │
│  │   ├── ✅ React Query (emerging standard)     │
│  │   └── ⚠️  Direct DB access (3 occurrences)   │
│  └── Team Velocity: Arch score ↑, PR size ↓    │
│                                                  │
│  🚨 Anomaly: PaymentService imported 3 new      │
│     dependencies this week (usually stable)     │
│                                                  │
│  🌱 Emerging Convention:                        │
│     4 PRs co-located tests with components      │
│     [Create ADR] [Mark as noise]                │
│                                                  │
└─────────────────────────────────────────────────┘
```

### Backend Systems Engineer
**Pain point:** "Distributed system coupling nightmares"  
**Solution:** Cross-service impact with runtime validation

```
Proposed change: Modify Auth Response Schema

┌─ Blast Radius Analysis ─────────────────────────┐
│                                                  │
│  Direct Impact:                                  │
│  ● AuthAPI (protobuf: auth/v2/auth.proto)       │
│  ● LoginUseCase                                 │
│                                                  │
│  Indirect Impact (from runtime traces):         │
│  ● AuthStore (React)                            │
│  ● LoginScreen (React)                          │
│  ● SessionManager                               │
│                                                  │
│  Cross-Service Impact:                          │
│  ● order-service (consumer of auth events)      │
│  ● payment-service (validates auth tokens)      │
│                                                  │
│  Breaking Change Risk: 🔴 HIGH                  │
│  Reason: Auth response used by 4 services       │
│          Event schema not versioned             │
│                                                  │
│  [View OpenAPI diff] [Check consumers]          │
└─────────────────────────────────────────────────┘
```

### Platform Engineer
**Pain point:** "Code/infra drift, ghost resources"  
**Solution:** Self-discovering, self-validating infrastructure mapping

```
┌─ Infrastructure Reality Check ──────────────────┐
│                                                  │
│  Auto-discovered from 3 sources:                │
│  ✓ Terraform state (47 resources)               │
│  ✓ AWS API (46 resources, 1 orphan)             │
│  ✓ X-Ray traces (42 resources active)           │
│                                                  │
│  Orphan Detected:                               │
│  • old-auth-prod-lambda exists in TF, not AWS  │
│  • Likely: Manually deleted during incident     │
│  [Clean up TF]                                  │
│                                                  │
│  Unmapped Resources:                            │
│  • emergency-hotfix-lambda (AWS only)          │
│  • Created: 3 days ago during INCIDENT-2024-003 │
│  [Add to TF] [Schedule deletion]                │
│                                                  │
│  Data Flow Validation:                          │
│  Static: auth-service → user-db                 │
│ Runtime: auth-service → user-service API ✓      │
│                                                   │
└─────────────────────────────────────────────────┘
```

---

## 4. Persona Feedback Summary

| Persona | Rating | Key Concern | What They Want |
|---------|--------|-------------|----------------|
| **Senior Frontend** | 3→5/10 | "Solving wrong problem" | Pattern matching from recent code, not rules. Escape from layer enforcement. |
| **Backend Systems** | 6→7/10 | "Catches easy, misses hard" | Runtime validation, transitive dependency detection, event contract tracking. |
| **Tech Lead** | 7→8.5/10 | "Adoption risk" | Trends not violations. No upfront YAML. Git-native. |
| **Junior Dev** | 8→7/10 | "Could become stale docs" | Contextual, proactive, "Sarah explained it" not "read the docs". |
| **Platform** | 6→7.5/10 | "Meta-drift" | Auto-discovery, self-testing, health checks, gradual rollout. |

**Key insight:** The average moved from 6/10 to 7/10. The biggest wins are auto-discovery and confidence transparency.

---

## 5. Technical Architecture

### Data Pipeline

```
┌───────────────────────────────────────────────────────────────────────┐
│                         DATA PIPELINE                                  │
├───────────────────────────────────────────────────────────────────────┤
│                                                                        │
│  LAYER 1: INGESTION                                                    │
│  ├── Git hooks (on every commit)                                      │
│  │   └── Parse changed files → extract imports, exports              │
│  ├── PR webhooks (on open/merge)                                      │
│  │   └── Extract patterns, authors, review comments                   │
│  └── Runtime SDK (opt-in observation)                                 │
│      └── Capture traces, renders, API calls                           │
│                                                                        │
│  LAYER 2: NORMALIZATION                                                │
│  └── Language parsers → Unified graph primitives                      │
│                                                                        │
│  LAYER 3: CONVERGENCE                                                  │
│  └── Three Mirrors merge with weighted confidence                     │
│                                                                        │
│  LAYER 4: STORAGE                                                      │
│  ├── Graph DB: Neo4j/Dgraph (relationships)                           │
│  ├── Time-series: TimescaleDB (temporal evolution)                    │
│  └── Embeddings: pgvector (semantic search)                           │
│                                                                        │
│  LAYER 5: INTERFACES                                                   │
│  ├── TUI: Bubble Tea (Go)                                             │
│  ├── IDE: LSP + TypeScript (VS Code, IntelliJ, Vim)                   │
│  └── API: GraphQL + WebSocket                                         │
│                                                                        │
└───────────────────────────────────────────────────────────────────────┘
```

### Tech Stack

| Component | Technology | Justification |
|-----------|------------|---------------|
| **Parsers** | Tree-sitter | Fast, incremental, multi-language |
| **Graph DB** | Dgraph or Neo4j | Native graph queries, relationships |
| **Time-series** | TimescaleDB | Git history, temporal evolution |
| **Embeddings** | pgvector + OpenAI | Semantic similarity, natural language |
| **API Server** | Go + GraphQL | Type-safe, efficient, concurrent |
| **TUI** | Bubble Tea | Native terminal feel, fast |
| **IDE Extension** | TypeScript LSP | VS Code, IntelliJ, Neovim |
| **Runtime SDK** | OpenTelemetry | Vendor-neutral, standard |

### Language Support Strategy

```go
// Unified graph model - all languages compile to this
type Node struct {
    ID       string
    Type     NodeType    // Component, Service, Function, Resource
    Language Language    // React, Go, Python, Terraform
    Location Location    // File, line, column
    Metadata interface{} // Language-specific
}

type Edge struct {
    Source   string
    Target   string
    Type     EdgeType    // Imports, Calls, Renders, Deploys
    Strength float64     // Confidence 0-1
    Mirrors  []Mirror    // Which mirrors observed
}

// Each parser implements
interface LanguageParser {
    Parse(filePath string, content []byte) ([]Node, []Edge, error)
    DetectFramework(projectRoot string) (Framework, float64)
}
```

---

## 6. Implementation Phases

### Phase 1: Static Mirror (Month 1-2)
**Goal:** Immediate value from code analysis

**Features:**
- [ ] Tree-sitter parsers for React, Go, Python
- [ ] Import/export graph construction
- [ ] Layer detection with confidence scoring
- [ ] Git history mining (co-change patterns)
- [ ] TUI showing architecture map
- [ ] Pre-trained patterns for common frameworks

**Success metric:** Developer can see architecture of any repo in < 30 seconds

### Phase 2: Social Mirror (Month 3-4)
**Goal:** Team pattern awareness

**Features:**
- [ ] PR analysis (who changes what together)
- [ ] Author attribution ("@sarah's pattern")
- [ ] Review comment extraction
- [ ] Emerging pattern detection
- [ ] "Similar to recent PRs" suggestions

**Success metric:** Suggestion acceptance rate > 70%

### Phase 3: Runtime Mirror (Month 5-6)
**Goal:** Ground truth from observation

**Features:**
- [ ] Opt-in observation SDK (`architect observe`)
- [ ] Component render tracking
- [ ] API call tracing
- [ ] Dead code detection
- [ ] Confidence boost from runtime

**Success metric:** Dead code detection recall > 80%

### Phase 4: Intelligence (Month 7-9)
**Goal:** Full three-mirror convergence

**Features:**
- [ ] Confidence convergence algorithm
- [ ] Predictive suggestions
- [ ] Architecture "weather forecasting"
- [ ] Natural language queries
- [ ] Cross-repo analysis

**Success metric:** Developer NPS > 8/10

---

## 7. Key Design Decisions

### 1. Zero Configuration
**Decision:** System requires no setup. Auto-detects everything.

**Rationale:** Configuration files become stale. Auto-discovery from git + code is always fresh.

**Implementation:**
- Detect framework from file structure
- Pre-trained embeddings for common patterns
- Learn from first 100 commits

### 2. Opt-In Runtime Observation
**Decision:** Runtime data only collected when developer explicitly enables.

**Rationale:** Performance matters. Trust matters. No always-on surveillance.

**Implementation:**
```bash
$ architect observe start  # Begin recording
$ npm run dev              # Work normally  
$ architect observe stop   # Analyze and update
```

### 3. Confidence Over Enforcement
**Decision:** Show confidence scores, never block.

**Rationale:** Architecture is emergent, not prescriptive. Developers make final decisions.

**Implementation:**
```
Layer: UI (Confidence: 85%)
Reasoning: JSX detected, React imports, Component export
Alternatives: State (15% - uses useState internally)
```

### 4. Social Proof Over Rules
**Decision:** "12 teammates do it this way" not "You must do it this way"

**Rationale:** Rules create rebellion. Social proof creates adoption.

### 5. Temporal Everything
**Decision:** Every architectural element has history.

**Rationale:** Architecture is evolutionary. Context matters.

**Implementation:** Timeline scrubber, architecture diffs, drift detection.

---

## 8. Critical Challenges & Solutions

### Challenge 1: Cold Start
**Problem:** New codebase has no history.

**Solution:** Pre-trained architecture embeddings from open source.

```yaml
pretrained_patterns:
  react_clean_architecture:
    source: "github.com/vercel/commerce"
    confidence: 0.6  # Lower than observed
    
  go_hexagonal:
    source: "github.com/go-kit/kit"
    confidence: 0.6
```

### Challenge 2: Polyglot Codebases
**Problem:** React + Go + Python + Terraform mixed.

**Solution:** Unified graph model with language-specific parsers.

### Challenge 3: Monorepo vs Polyrepo
**Problem:** Architecture spans repositories.

**Solution:** Hierarchical views with cross-repo linking.

```yaml
# .architect/config.yaml
scope:
  type: polyrepo
  linked_repos:
    - url: github.com/company/auth-service
      relationship: dependency
      via: api-contract
```

### Challenge 4: Meta-Drift
**Problem:** The system itself becomes stale.

**Solution:** Self-testing components with health checks.

```yaml
health_checks:
  coverage:
    minimum_ratio: 0.8
    alert_if_below: true
  freshness:
    max_age: "24h"
```

---

## 9. Success Metrics

| Phase | Metric | Target |
|-------|--------|--------|
| Phase 1 | Time to first architecture view | < 30 seconds |
| Phase 1 | Layer detection accuracy | > 80% |
| Phase 2 | Suggestion acceptance rate | > 70% |
| Phase 2 | False positive rate | < 15% |
| Phase 3 | Dead code detection recall | > 80% |
| Phase 3 | Architecture drift detection | > 90% recall |
| Phase 4 | Developer NPS | > 8/10 |
| Phase 4 | Architecture health correlation | Coupling ↓, Velocity ↑ |

---

## 10. Immediate Next Steps (For New Agent)

### Priority 1: Validate Phase 1 Scope
1. Implement Tree-sitter parser for React/TypeScript
2. Build import graph constructor
3. Create basic layer detection (path-based + imports)
4. Build TUI with Bubble Tea showing architecture map
5. Test on 3 real codebases

### Priority 2: Decision Points
- **Graph DB:** Neo4j vs Dgraph? (Dgraph for scale, Neo4j for ease)
- **Embedding storage:** pgvector vs dedicated vector DB?
- **Parser extensibility:** How to add new languages quickly?

### Priority 3: Open Questions
1. How to handle framework evolution (RSC breaks old patterns)?
2. What's the right confidence threshold for "high confidence"?
3. How much runtime overhead is acceptable?

---

## 11. Reference Documents

- `con.md` - Original vision and context
- `con2.md` - Accuracy challenge and observation mode design
- `context.md` - Current implementation status
- `SWARM_TASKS.md` - 20 TUI view variants planned
- `ARCHITECT_ASCII_VISION.md` - Detailed ASCII mockups of all screens
- `TEMPORAL_LAYER_PLAN.md` - Original implementation plan (superseded by this doc)

---

## 12. Key Quotes (For Inspiration)

> "You're not building AI that writes code. You're building AI that understands software systems as living structures over time." - con.md

> "Google Maps for software architecture, with an AI copilot that warns you before you drive off a cliff." - con.md

> "The fundamental shift: From 'writing code' to 'designing systems'—where computers handle mechanical translation, and you maintain situational awareness." - Analysis synthesis

> "Architecture is emergent, not prescribed." - Senior Frontend feedback

> "Static analysis guesses. Runtime knows." - Backend Systems feedback

> "Guidance not gates." - Junior Developer feedback

---

## 13. Contact / Context

This document was created after extensive analysis including:
- 5 persona evaluations
- 3 design iterations (plan-first → skills-based → Three Mirrors)
- Review of existing codebase (internal/discover/, internal/tui/, internal/git/)
- Comparison with existing tools (CodeScene, Sourcegraph, etc.)

**Key decision maker:** User wants to "look at architecture instead of code" as primary workflow.

**Constraint:** Must work from scratch (not just for existing projects with history).

**Success criteria:** Developer uses this daily instead of (or alongside) traditional code view.

---

*End of Handoff Document*
