# Architect Specification Document

**Version:** 0.1.0  
**Status:** Draft  
**Last Updated:** 2026-02-05

---

## Table of Contents

1. [Overview](#1-overview)
2. [Goals & Non-Goals](#2-goals--non-goals)
3. [Architecture Overview](#3-architecture-overview)
4. [Data Models](#4-data-models)
5. [Component Specifications](#5-component-specifications)
6. [API Specifications](#6-api-specifications)
7. [Interface Specifications](#7-interface-specifications)
8. [Implementation Phases](#8-implementation-phases)
9. [Appendices](#9-appendices)

---

## 1. Overview

### 1.1 What is Architect?

Architect is a **system cognition layer** for software development. It replaces (or augments) the traditional "code view" with an "architecture view" that shows:

- What the system is made of (components, services, resources)
- How parts depend on each other (dependency graph)
- What changed over time (temporal evolution)
- Blast radius of proposed changes (impact analysis)
- Confidence scores for all assertions

### 1.2 Core Philosophy

> **Architecture is emergent, not prescribed.**

Instead of enforcing a predefined structure, Architect observes the codebase and converges on architectural truth through three information sources:

1. **Static Mirror:** Code structure, imports, types
2. **Social Mirror:** Team patterns, PR history, author attribution
3. **Runtime Mirror:** Observed behavior in production

### 1.3 Key Differentiators

| Traditional Tools | Architect |
|-------------------|-----------|
| File-centric | System-centric |
| Text diffs | Architecture diffs |
| Static analysis only | Three-mirror convergence |
| Rules-based | Confidence-based |
| Enforce | Illuminate |

---

## 2. Goals & Non-Goals

### 2.1 Goals

**P0 (Must Have):**
- [ ] Parse TypeScript/React, Go, Python codebases automatically
- [ ] Build import/export dependency graph
- [ ] Detect architectural layers with confidence scoring
- [ ] Show architecture map in TUI
- [ ] Work with zero configuration

**P1 (Should Have):**
- [ ] Mine git history for co-change patterns
- [ ] Show blast radius before commit
- [ ] Runtime observation mode (SDK + analysis)
- [ ] Cross-repo architecture view

**P2 (Nice to Have):**
- [ ] Natural language queries
- [ ] Architecture "weather forecasting"
- [ ] Predictive suggestions
- [ ] IDE integration (Neovim via LSP)

### 2.2 Non-Goals

- **Code generation:** We don't write code, we illuminate it
- **Linting:** We don't enforce style, we show patterns
- **CI/CD integration:** Not in Phase 1 (though hooks are prepared)
- **Multi-tenant SaaS:** Self-hosted only for now
- **Full IDE suite:** Neovim support only (via LSP), VS Code/IntelliJ deferred to P3

---

## 3. Architecture Overview

### 3.1 High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLIENT LAYER                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  TUI (Go)   │  │  VS Code    │  │  IntelliJ   │  │   Neovim    │        │
│  │  Bubble Tea │  │  Extension  │  │   Plugin    │  │   Plugin    │        │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘        │
│         │                │                │                │               │
│         └────────────────┴────────────────┴────────────────┘               │
│                                    │                                        │
│                              LSP / WebSocket                               │
└────────────────────────────────────┬────────────────────────────────────────┘
                                     │
┌────────────────────────────────────┼────────────────────────────────────────┐
│                         DAEMON LAYER                                        │
├────────────────────────────────────┼────────────────────────────────────────┤
│                                    │                                        │
│  ┌─────────────────────────────────┴─────────────────────────────────────┐  │
│  │                         GraphQL API Server                            │  │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │  │
│  │  │   Query      │  │  Mutation    │  │ Subscription │  │  Health   │ │  │
│  │  │   Engine     │  │   Engine     │  │   Engine     │  │  Check    │ │  │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └───────────┘ │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
│                                    │                                        │
│  ┌─────────────────────────────────┴─────────────────────────────────────┐  │
│  │                      Three Mirrors Engine                             │  │
│  │                                                                       │  │
│  │   ┌──────────────┐    ┌──────────────┐    ┌──────────────┐           │  │
│  │   │    Static    │───▶│  Convergence │◀───│    Social    │           │  │
│  │   │    Mirror    │    │    Engine    │    │    Mirror    │           │  │
│  │   └──────────────┘    └──────────────┘    └──────────────┘           │  │
│  │          │                   │                   │                    │  │
│  │          └───────────────────┴───────────────────┘                    │  │
│  │                              │                                        │  │
│  │                         ┌────┴────┐                                   │  │
│  │                         │ Runtime │ (Phase 3)                         │  │
│  │                         │ Mirror  │                                   │  │
│  │                         └────┬────┘                                   │  │
│  │                              │                                        │  │
│  └──────────────────────────────┼────────────────────────────────────────┘  │
│                                 │                                           │
└─────────────────────────────────┼───────────────────────────────────────────┘
                                  │
┌─────────────────────────────────┼───────────────────────────────────────────┐
│                         STORAGE LAYER                                       │
├─────────────────────────────────┼───────────────────────────────────────────┤
│                                 │                                           │
│  ┌──────────────────────────────┼────────────────────────────────────────┐  │
│  │                       Graph Database                                   │  │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌──────────────┐  │  │
│  │  │    Node     │  │    Edge     │  │  Property   │  │  Embeddings  │  │  │
│  │  │    Store    │  │    Store    │  │    Store    │  │   (pgvector) │  │  │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └──────────────┘  │  │
│  │  (Neo4j/Dgraph)   (Neo4j/Dgraph)   (Neo4j/Dgraph)   (PostgreSQL)      │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                     Time-Series Database                               │  │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌──────────────┐  │  │
│  │  │   Commit    │  │   Change    │  │   Metric    │  │   Event      │  │  │
│  │  │   History   │  │    Log      │  │   Series    │  │   Log        │  │  │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └──────────────┘  │  │
│  │                    (TimescaleDB / ClickHouse)                         │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 3.2 Data Flow

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Git Hook  │    │  File Watch │    │   PR Hook   │    │   Runtime   │
│  (pre-commit)│   │   (fsnotify)│    │  (webhook)  │    │   (SDK)     │
└──────┬──────┘    └──────┬──────┘    └──────┬──────┘    └──────┬──────┘
       │                  │                  │                  │
       └──────────────────┴──────────────────┴──────────────────┘
                          │
                          ▼
       ┌─────────────────────────────────────────────────────┐
       │              Ingestion Pipeline                      │
       │  ┌──────────┐  ┌──────────┐  ┌──────────┐          │
       │  │  Parse   │──▶│ Normalize│──▶│  Enrich  │          │
       │  └──────────┘  └──────────┘  └──────────┘          │
       └─────────────────────────────────────────────────────┘
                          │
                          ▼
       ┌─────────────────────────────────────────────────────┐
       │           Convergence Engine                         │
       │                                                      │
       │   ┌────────┐  ┌────────┐  ┌────────┐  ┌────────┐   │
       │   │Static  │  │Social  │  │Runtime │  │Merged  │   │
       │   │Graph   │──▶│Graph   │──▶│Graph   │──▶│Graph   │   │
       │   │(0.6)   │  │(0.3)   │  │(0.1)   │  │(1.0)   │   │
       │   └────────┘  └────────┘  └────────┘  └────────┘   │
       └─────────────────────────────────────────────────────┘
                          │
                          ▼
       ┌─────────────────────────────────────────────────────┐
       │              Storage Layer                           │
       │                                                      │
       │   ┌───────────────────────────────────────────────┐ │
       │   │  Graph DB: Nodes, Edges, Properties           │ │
       │   │  Time-series: Historical evolution            │ │
       │   │  Vector DB: Semantic embeddings               │ │
       │   └───────────────────────────────────────────────┘ │
       └─────────────────────────────────────────────────────┘
                          │
                          ▼
       ┌─────────────────────────────────────────────────────┐
       │              Query Engine                            │
       │                                                      │
       │   ┌────────┐  ┌────────┐  ┌────────┐  ┌────────┐   │
       │   │ Graph  │  │Temporal│  │Semantic│  │ Impact │   │
       │   │ Query  │  │ Query  │  │ Search │  │ Analysis│   │
       │   └────────┘  └────────┘  └────────┘  └────────┘   │
       └─────────────────────────────────────────────────────┘
```

---

## 4. Data Models

### 4.1 Core Graph Model

```protobuf
// Unified graph representation - all languages compile to this

syntax = "proto3";

package architect.v1;

// ==================== NODES ====================

enum NodeType {
  NODE_TYPE_UNSPECIFIED = 0;
  
  // Code entities
  NODE_TYPE_FILE = 1;
  NODE_TYPE_MODULE = 2;
  NODE_TYPE_PACKAGE = 3;
  NODE_TYPE_CLASS = 4;
  NODE_TYPE_INTERFACE = 5;
  NODE_TYPE_FUNCTION = 6;
  NODE_TYPE_METHOD = 7;
  NODE_TYPE_VARIABLE = 8;
  NODE_TYPE_CONSTANT = 9;
  
  // Architecture entities
  NODE_TYPE_COMPONENT = 10;
  NODE_TYPE_SERVICE = 11;
  NODE_TYPE_DOMAIN = 12;
  NODE_TYPE_LAYER = 13;
  
  // Infrastructure entities
  NODE_TYPE_RESOURCE = 20;
  NODE_TYPE_DATABASE = 21;
  NODE_TYPE_API = 22;
  NODE_TYPE_QUEUE = 23;
  NODE_TYPE_CACHE = 24;
}

message Node {
  string id = 1;
  NodeType type = 2;
  string name = 3;
  string display_name = 4;
  
  // Source location
  Location location = 5;
  
  // Architecture classification
  ArchitectureMetadata architecture = 6;
  
  // Language-specific metadata
  oneof metadata {
    TypeScriptMetadata ts = 10;
    GoMetadata go = 11;
    PythonMetadata python = 12;
    TerraformMetadata terraform = 13;
  }
  
  // Temporal tracking
  TemporalMetadata temporal = 20;
  
  // Confidence scoring
  Confidence confidence = 21;
}

message Location {
  string file_path = 1;
  int32 start_line = 2;
  int32 start_column = 3;
  int32 end_line = 4;
  int32 end_column = 5;
  string git_commit = 6;
}

message ArchitectureMetadata {
  string layer = 1;        // ui, api, service, data, etc.
  string domain = 2;       // auth, payment, user, etc.
  string component = 3;    // Button, AuthService, etc.
  repeated string tags = 4;
  bool is_public = 5;      // Exported API
  bool is_entry_point = 6; // Main, index, etc.
}

message Confidence {
  float score = 1;         // 0.0 - 1.0
  MirrorSource source = 2;
  repeated MirrorContribution contributions = 3;
  string reasoning = 4;    // Human-readable explanation
}

enum MirrorSource {
  MIRROR_UNSPECIFIED = 0;
  MIRROR_STATIC = 1;
  MIRROR_SOCIAL = 2;
  MIRROR_RUNTIME = 3;
  MIRROR_MERGED = 4;
}

message MirrorContribution {
  MirrorSource mirror = 1;
  float weight = 2;
  float raw_score = 3;
  string evidence = 4;     // Why this mirror thinks this
}

message TemporalMetadata {
  string created_at = 1;
  string modified_at = 2;
  int32 commit_count = 3;
  repeated string authors = 4;
  ChangeFrequency change_frequency = 5;
}

message ChangeFrequency {
  int32 changes_7d = 1;
  int32 changes_30d = 2;
  int32 changes_90d = 3;
  float trend = 4;         // -1.0 to 1.0 (decreasing to increasing)
}

// ==================== EDGES ====================

enum EdgeType {
  EDGE_TYPE_UNSPECIFIED = 0;
  
  // Static relationships
  EDGE_TYPE_IMPORTS = 1;
  EDGE_TYPE_EXPORTS = 2;
  EDGE_TYPE_CALLS = 3;
  EDGE_TYPE_EXTENDS = 4;
  EDGE_TYPE_IMPLEMENTS = 5;
  EDGE_TYPE_CONTAINS = 6;
  EDGE_TYPE_DEPENDS_ON = 7;
  
  // Architecture relationships
  EDGE_TYPE_PART_OF = 10;
  EDGE_TYPE_BELONGS_TO = 11;
  EDGE_TYPE_DEPLOYS_TO = 12;
  
  // Temporal relationships
  EDGE_TYPE_CO_CHANGED = 20;  // Changed together in git
  EDGE_TYPE_REPLACES = 21;
  EDGE_TYPE_EVOLVES_TO = 22;
}

message Edge {
  string id = 1;
  string source_id = 2;
  string target_id = 3;
  EdgeType type = 4;
  
  // Edge metadata
  bool is_direct = 5;      // Direct vs transitive
  int32 distance = 6;      // For transitive edges (hops)
  
  // Confidence (same as Node)
  Confidence confidence = 7;
  
  // Temporal tracking
  TemporalMetadata temporal = 8;
  
  // Runtime data (Phase 3)
  RuntimeMetadata runtime = 9;
}

message RuntimeMetadata {
  int32 call_count_24h = 1;
  float avg_latency_ms = 2;
  float error_rate = 3;
  bool is_active = 4;
}
```

### 4.2 Language-Specific Metadata

```protobuf
// TypeScript/React specific
message TypeScriptMetadata {
  enum Framework {
    FRAMEWORK_UNSPECIFIED = 0;
    FRAMEWORK_REACT = 1;
    FRAMEWORK_VUE = 2;
    FRAMEWORK_ANGULAR = 3;
    FRAMEWORK_SVELTE = 4;
    FRAMEWORK_NEXTJS = 5;
  }
  
  Framework framework = 1;
  bool is_component = 2;
  bool is_hook = 3;
  bool is_server_component = 4;  // React Server Component
  repeated string props = 5;
  repeated string hooks_used = 6;
  string package_name = 7;
}

// Go specific
message GoMetadata {
  string package_path = 1;
  string module_path = 2;
  bool is_interface = 3;
  bool is_struct = 4;
  repeated string methods = 5;
  repeated string interfaces_implemented = 6;
}

// Python specific
message PythonMetadata {
  string module_path = 1;
  string package_name = 2;
  bool is_class = 3;
  bool is_function = 4;
  bool is_async = 5;
  repeated string decorators = 6;
  string type_hints = 7;
}

// Terraform specific
message TerraformMetadata {
  string resource_type = 1;
  string provider = 2;
  map<string, string> attributes = 3;
  repeated string dependencies = 4;
}
```

### 4.3 Graph Database Schema

```cypher
// Neo4j schema

// Nodes
CREATE CONSTRAINT node_id IF NOT EXISTS
FOR (n:Node) REQUIRE n.id IS UNIQUE;

CREATE INDEX node_type IF NOT EXISTS
FOR (n:Node) ON (n.type);

CREATE INDEX node_layer IF NOT EXISTS
FOR (n:Node) ON (n.layer);

CREATE INDEX node_domain IF NOT EXISTS
FOR (n:Node) ON (n.domain);

// Edges
CREATE INDEX edge_type IF NOT EXISTS
FOR ()-[r:DEPENDS_ON]-() ON (r.type);

// Full-text search
CALL db.index.fulltext.createNodeIndex('nodeSearch', ['Node'], ['name', 'display_name']);
```

### 4.4 Time-Series Schema (TimescaleDB)

```sql
-- Commit history table
CREATE TABLE commits (
    id SERIAL PRIMARY KEY,
    hash TEXT UNIQUE NOT NULL,
    message TEXT,
    author TEXT,
    author_email TEXT,
    timestamp TIMESTAMPTZ NOT NULL,
    files_changed INTEGER,
    insertions INTEGER,
    deletions INTEGER
);

SELECT create_hypertable('commits', 'timestamp');

-- Change events table
CREATE TABLE change_events (
    time TIMESTAMPTZ NOT NULL,
    node_id TEXT NOT NULL,
    commit_hash TEXT REFERENCES commits(hash),
    change_type TEXT,  -- 'added', 'modified', 'deleted'
    lines_changed INTEGER
);

SELECT create_hypertable('change_events', 'time');

-- Metrics table
CREATE TABLE metrics (
    time TIMESTAMPTZ NOT NULL,
    node_id TEXT NOT NULL,
    metric_name TEXT,
    metric_value DOUBLE PRECISION,
    tags JSONB
);

SELECT create_hypertable('metrics', 'time');

-- Continuous aggregates for fast queries
CREATE MATERIALIZED VIEW daily_changes
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 day', time) AS bucket,
    node_id,
    COUNT(*) as change_count,
    SUM(lines_changed) as lines_changed
FROM change_events
GROUP BY bucket, node_id;
```

---

## 5. Component Specifications

### 5.1 Parser Pipeline

```go
// Parser interface - all language parsers implement this
type Parser interface {
    // Identity
    Name() string
    SupportedLanguages() []string
    
    // Detection
    DetectFramework(root string) (Framework, float64)
    
    // Parsing
    Parse(ctx context.Context, file File) (*ParseResult, error)
    ParseBatch(ctx context.Context, files []File) ([]*ParseResult, error)
    
    // Incremental parsing support
    ParseIncremental(ctx context.Context, file File, previous *ParseResult) (*ParseResult, error)
}

// Parse result
type ParseResult struct {
    Language     string
    Framework    string
    Nodes        []Node
    Edges        []Edge
    Diagnostics  []Diagnostic
    Dependencies []string // External package dependencies
}

// Parser registry
type Registry struct {
    parsers map[string]Parser
}

func (r *Registry) Register(p Parser) {
    for _, lang := range p.SupportedLanguages() {
        r.parsers[lang] = p
    }
}

func (r *Registry) GetParser(language string) (Parser, error) {
    p, ok := r.parsers[language]
    if !ok {
        return nil, fmt.Errorf("no parser for language: %s", language)
    }
    return p, nil
}
```

### 5.2 Three Mirrors Engine

```go
// Mirror interface
type Mirror interface {
    Name() string
    Weight() float64  // Default weight in convergence
    
    // Analyze returns graph fragment from this mirror's perspective
    Analyze(ctx context.Context, scope Scope) (*MirrorResult, error)
    
    // Health check
    Health() HealthStatus
}

type MirrorResult struct {
    Nodes []Node
    Edges []Edge
    ConfidenceBase float64  // This mirror's base confidence level
    Timestamp time.Time
}

// Convergence engine
type ConvergenceEngine struct {
    mirrors []Mirror
    strategy ConvergenceStrategy
}

type ConvergenceStrategy struct {
    Weights map[string]float64  // Mirror name -> weight
    MinConfidence float64        // Minimum to include
    ConflictResolution string   // "highest", "average", "recency"
}

func (e *ConvergenceEngine) Converge(ctx context.Context, scope Scope) (*Graph, error) {
    // Collect results from all mirrors
    results := make(map[string]*MirrorResult)
    for _, mirror := range e.mirrors {
        result, err := mirror.Analyze(ctx, scope)
        if err != nil {
            log.Printf("Mirror %s failed: %v", mirror.Name(), err)
            continue
        }
        results[mirror.Name()] = result
    }
    
    // Merge graphs with confidence weighting
    return e.merge(results)
}

func (e *ConvergenceEngine) merge(results map[string]*MirrorResult) (*Graph, error) {
    // Implementation: weighted union of nodes/edges
    // Higher confidence from any mirror boosts overall confidence
    // Conflicts resolved based on strategy
}
```

### 5.3 Query Engine

```go
// Query types
type Query interface {
    Type() QueryType
    Validate() error
}

type GraphQuery struct {
    StartNodeID string
    EdgeTypes   []EdgeType
    MaxDepth    int
    Direction   Direction
    Filters     []Filter
}

type ImpactQuery struct {
    ChangedNodes []string
    Scope        ImpactScope  // direct, transitive, full
    IncludeTests bool
}

type TemporalQuery struct {
    NodeID    string
    StartTime time.Time
    EndTime   time.Time
    Granularity string  // commit, day, week, month
}

type SemanticQuery struct {
    QueryText string
    Embedding []float32
    TopK      int
}

// Query engine
type QueryEngine struct {
    graphDB      GraphDB
    timeSeriesDB TimeSeriesDB
    vectorDB     VectorDB
}

func (qe *QueryEngine) Execute(ctx context.Context, q Query) (Result, error) {
    switch query := q.(type) {
    case *GraphQuery:
        return qe.executeGraphQuery(ctx, query)
    case *ImpactQuery:
        return qe.executeImpactQuery(ctx, query)
    case *TemporalQuery:
        return qe.executeTemporalQuery(ctx, query)
    case *SemanticQuery:
        return qe.executeSemanticQuery(ctx, query)
    default:
        return nil, fmt.Errorf("unknown query type: %T", q)
    }
}
```

### 5.4 Storage Layer

```go
// Graph database interface
type GraphDB interface {
    // Nodes
    CreateNode(ctx context.Context, node Node) error
    GetNode(ctx context.Context, id string) (*Node, error)
    UpdateNode(ctx context.Context, node Node) error
    DeleteNode(ctx context.Context, id string) error
    
    // Edges
    CreateEdge(ctx context.Context, edge Edge) error
    GetEdges(ctx context.Context, nodeID string, opts EdgeOptions) ([]Edge, error)
    
    // Queries
    Traverse(ctx context.Context, start string, opts TraverseOptions) (*Path, error)
    FindPaths(ctx context.Context, from, to string, opts PathOptions) ([]Path, error)
    Search(ctx context.Context, query string, opts SearchOptions) ([]Node, error)
    
    // Batch operations
    BulkInsert(ctx context.Context, nodes []Node, edges []Edge) error
}

// Time-series database interface
type TimeSeriesDB interface {
    // Writes
    WriteCommit(ctx context.Context, commit Commit) error
    WriteEvent(ctx context.Context, event ChangeEvent) error
    WriteMetric(ctx context.Context, metric Metric) error
    
    // Reads
    GetCommits(ctx context.Context, opts CommitQueryOptions) ([]Commit, error)
    GetChanges(ctx context.Context, nodeID string, opts ChangeQueryOptions) ([]ChangeEvent, error)
    GetMetrics(ctx context.Context, opts MetricQueryOptions) ([]Metric, error)
    
    // Aggregations
    Aggregate(ctx context.Context, opts AggregationOptions) (AggregationResult, error)
}

// Vector database interface (for semantic search)
type VectorDB interface {
    // Embeddings
    Insert(ctx context.Context, id string, embedding []float32, metadata map[string]interface{}) error
    Search(ctx context.Context, embedding []float32, topK int) ([]SearchResult, error)
    Delete(ctx context.Context, id string) error
}
```

---

## 6. API Specifications

### 6.1 GraphQL Schema

```graphql
schema {
  query: Query
  mutation: Mutation
  subscription: Subscription
}

# ==================== QUERIES ====================

type Query {
  # Node queries
  node(id: ID!): Node
  nodes(filter: NodeFilter, first: Int, after: String): NodeConnection
  
  # Graph traversal
  neighbors(nodeId: ID!, edgeTypes: [EdgeType!], depth: Int): NeighborConnection
  path(from: ID!, to: ID!, maxDepth: Int): Path
  
  # Impact analysis
  impactAnalysis(changedNodes: [ID!]!, scope: ImpactScope!): ImpactResult
  
  # Temporal queries
  history(nodeId: ID!, since: DateTime): [HistoricalNode!]!
  timeline(nodeIds: [ID!]!, granularity: TimeGranularity): Timeline
  
  # Search
  search(query: String!, type: SearchType, limit: Int): SearchResult
  semanticSearch(text: String!, limit: Int): [SemanticResult!]!
  
  # Architecture
  architecture: ArchitectureView
  layers: [Layer!]!
  domains: [Domain!]!
}

# ==================== MUTATIONS ====================

type Mutation {
  # Indexing
  indexFile(path: String!, content: String!): IndexResult
  indexBatch(files: [FileInput!]!): BatchIndexResult
  
  # Manual overrides
  setLayer(nodeId: ID!, layer: String!): Node
  setDomain(nodeId: ID!, domain: String!): Node
  setConfidenceOverride(nodeId: ID!, confidence: Float!, reason: String!): Node
  
  # Runtime (Phase 3)
  recordObservation(input: ObservationInput!): ObservationResult
}

# ==================== SUBSCRIPTIONS ====================

type Subscription {
  # Real-time updates
  nodeChanged(nodeId: ID!): NodeChangedEvent
  graphUpdated: GraphUpdateEvent
  
  # Background operations
  indexingProgress: IndexingProgressEvent
}

# ==================== TYPES ====================

type Node {
  id: ID!
  type: NodeType!
  name: String!
  displayName: String!
  
  location: Location!
  architecture: ArchitectureMetadata!
  confidence: Confidence!
  
  # Relationships
  incomingEdges(type: EdgeType): [Edge!]!
  outgoingEdges(type: EdgeType): [Edge!]!
  neighbors(type: EdgeType, depth: Int): [Node!]!
  
  # Temporal
  createdAt: DateTime!
  modifiedAt: DateTime!
  commitCount: Int!
  authors: [String!]!
  
  # Computed
  isHot: Boolean!  # High change frequency
  isStale: Boolean!  # No changes recently
}

type Edge {
  id: ID!
  source: Node!
  target: Node!
  type: EdgeType!
  isDirect: Boolean!
  confidence: Confidence!
}

type Confidence {
  score: Float!
  source: MirrorSource!
  reasoning: String!
  contributions: [MirrorContribution!]!
}

type ImpactResult {
  directImpact: [Node!]!
  transitiveImpact: [Node!]!
  runtimeImpact: [RuntimeImpact!]!
  riskScore: Float!
  warnings: [ImpactWarning!]!
}

type ArchitectureView {
  layers: [LayerView!]!
  domains: [DomainView!]!
  summary: ArchitectureSummary!
  health: ArchitectureHealth!
}

type LayerView {
  name: String!
  nodes: [Node!]!
  inboundDependencies: Int!
  outboundDependencies: Int!
  cohesion: Float!  # 0-1, how tightly coupled internally
  coupling: Float!  # 0-1, how coupled to other layers
}

# ==================== ENUMS ====================

enum NodeType {
  FILE
  MODULE
  COMPONENT
  SERVICE
  DOMAIN
  LAYER
  RESOURCE
  # ... etc
}

enum EdgeType {
  IMPORTS
  EXPORTS
  CALLS
  EXTENDS
  IMPLEMENTS
  CONTAINS
  DEPENDS_ON
  PART_OF
  CO_CHANGED
}

enum MirrorSource {
  STATIC
  SOCIAL
  RUNTIME
  MERGED
}

enum ImpactScope {
  DIRECT
  TRANSITIVE
  FULL
}

enum SearchType {
  EXACT
  PREFIX
  FUZZY
  SEMANTIC
}

enum TimeGranularity {
  COMMIT
  HOUR
  DAY
  WEEK
  MONTH
}
```

### 6.2 REST API (Alternative/Complement)

For simpler integrations and health checks:

```yaml
openapi: 3.0.0
info:
  title: Architect API
  version: 0.1.0

paths:
  /health:
    get:
      summary: Health check
      responses:
        200:
          description: Healthy
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/HealthStatus'

  /v1/nodes/{id}:
    get:
      summary: Get node by ID
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      responses:
        200:
          description: Node found
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Node'

  /v1/impact:
    post:
      summary: Calculate impact of changes
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              properties:
                changed_nodes:
                  type: array
                  items:
                    type: string
                scope:
                  type: string
                  enum: [direct, transitive, full]
      responses:
        200:
          description: Impact analysis
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ImpactResult'

  /v1/index:
    post:
      summary: Index files
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              properties:
                files:
                  type: array
                  items:
                    type: string
                    format: binary
      responses:
        202:
          description: Indexing started
          content:
            application/json:
              schema:
                type: object
                properties:
                  job_id:
                    type: string

components:
  schemas:
    Node:
      type: object
      properties:
        id:
          type: string
        type:
          type: string
        name:
          type: string
        confidence:
          type: number
          minimum: 0
          maximum: 1
    
    ImpactResult:
      type: object
      properties:
        direct_impact:
          type: array
          items:
            $ref: '#/components/schemas/Node'
        risk_score:
          type: number
          minimum: 0
          maximum: 1
        warnings:
          type: array
          items:
            type: string
```

---

## 7. Interface Specifications

### 7.1 Terminal User Interface (TUI)

**Framework:** Bubble Tea (Go)
**Architecture:** Model-Update-View pattern

```go
// Model definition
type Model struct {
    // Core state
    graph      *Graph
    viewState  ViewState
    
    // Navigation
    cursor     Cursor
    viewport   Viewport
    breadcrumbs []string
    
    // Views
    layerView     LayerViewModel
    domainView    DomainViewModel
    graphView     GraphViewModel
    timelineView  TimelineViewModel
    matrixView    MatrixViewModel
    flowView      FlowViewModel
    
    // Async
    client     *GraphQLClient
    spinner    spinner.Model
    err        error
}

type ViewState int

const (
    ViewLayers ViewState = iota
    ViewDomains
    ViewGraph
    ViewTimeline
    ViewMatrix
    ViewFlow
    ViewDetail
)

// Update loop
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        return m.handleKey(msg)
    case GraphUpdatedMsg:
        return m.handleGraphUpdate(msg)
    case QueryResultMsg:
        return m.handleQueryResult(msg)
    case ErrorMsg:
        return m.handleError(msg)
    }
    return m, nil
}

// View rendering
func (m Model) View() string {
    switch m.viewState {
    case ViewLayers:
        return m.layerView.View()
    case ViewDomains:
        return m.domainView.View()
    case ViewGraph:
        return m.graphView.View()
    // ... etc
    }
}
```

**Key Views:**

1. **Layer View** - Hierarchical layer breakdown
2. **Domain View** - Business domain organization
3. **Graph View** - Force-directed dependency graph
4. **Timeline View** - Temporal evolution
5. **Matrix View** - Dependency matrix (who depends on whom)
6. **Flow View** - Data/information flow visualization
7. **Detail View** - Single node inspection

### 7.2 IDE Integration (Neovim via LSP)

**Status:** P2 (Phase 3) - TUI is primary interface

**Rationale:**
- TUI provides full architecture view (layers, domains, graphs, timeline)
- Neovim users can use LSP for lightweight integration
- VS Code/IntelliJ extensions deferred due to complexity

**Neovim Integration:**

```lua
-- ~/.config/nvim/lua/plugins/architect.lua
return {
  'architect/nvim',
  config = function()
    require('architect').setup({
      -- Connect to local daemon
      daemon_socket = '/tmp/architect.sock',
      
      -- LSP configuration
      lsp = {
        enabled = true,
        on_attach = function(client, bufnr)
          -- Standard LSP mappings
          vim.keymap.set('n', 'K', vim.lsp.buf.hover, { buffer = bufnr })
          vim.keymap.set('n', 'gd', vim.lsp.buf.definition, { buffer = bufnr })
          vim.keymap.set('n', 'gr', vim.lsp.buf.references, { buffer = bufnr })
          
          -- Architect-specific
          vim.keymap.set('n', '<leader>ai', ':ArchitectImpact<CR>', { buffer = bufnr })
          vim.keymap.set('n', '<leader>at', ':ArchitectTimeline<CR>', { buffer = bufnr })
          vim.keymap.set('n', '<leader>ag', ':ArchitectGraph<CR>', { buffer = bufnr })
        end
      },
      
      -- Telescope integration
      telescope = {
        enabled = true,
        -- Search architecture: :Telescope architect
      }
    })
  end
}
```

**LSP Server (Go):**

```go
// Minimal LSP implementation for Neovim
type ArchitectLanguageServer struct {
    client *GraphQLClient
}

// Only essential handlers
func (s *ArchitectLanguageServer) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
    return &protocol.InitializeResult{
        Capabilities: protocol.ServerCapabilities{
            TextDocumentSync: &protocol.TextDocumentSyncOptions{
                Change:    protocol.TextDocumentSyncKindIncremental,
                OpenClose: true,
            },
            HoverProvider:      true,
            DefinitionProvider: true,
            ReferencesProvider: true,
        },
    }, nil
}

// Hover: Show architecture context + confidence
func (s *ArchitectLanguageServer) Hover(ctx context.Context, params *protocol.HoverParams) (*protocol.Hover, error) {
    node, err := s.client.GetNodeAtPosition(params.TextDocument.URI, params.Position)
    if err != nil {
        return nil, err
    }
    
    content := formatNodeHover(node) // Includes layer, domain, confidence
    return &protocol.Hover{
        Contents: protocol.MarkupContent{
            Kind:  protocol.Markdown,
            Value: content,
        },
    }, nil
}
```

**TUI remains primary:** Run `:Architect` or `architect` in terminal for full experience.
```

### 7.3 Runtime SDK

For Phase 2 (Social + Runtime Mirror):

```typescript
// TypeScript SDK
interface ArchitectSDK {
  // Observation
  observeComponent(componentName: string, metadata?: ComponentMetadata): void;
  observeAPI(endpoint: string, method: string, metadata?: APIMetadata): void;
  observeDatabase(query: string, metadata?: DatabaseMetadata): void;
  
  // Context
  setContext(key: string, value: any): void;
  getTraceId(): string;
  
  // Control
  start(options?: ObservationOptions): void;
  stop(): Promise<void>;
  flush(): Promise<void>;
}

// React integration
const ArchitectProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  useEffect(() => {
    architect.start({
      sampleRate: 0.1,  // 10% of renders
      includeProps: false,  // Privacy
    });
    return () => architect.stop();
  }, []);
  
  return (
    <ArchitectContext.Provider value={architect}>
      {children}
    </ArchitectContext.Provider>
  );
};

// Component decorator
function withArchitectTracking<P extends object>(
  Component: React.ComponentType<P>,
  name?: string
): React.FC<P> {
  return (props: P) => {
    useEffect(() => {
      architect.observeComponent(name || Component.name, {
        props: Object.keys(props),
      });
    });
    
    return <Component {...props} />;
  };
}
```

---

## 8. Implementation Phases

### Phase 1: Static Mirror (Weeks 1-8)

**Sprint 1-2: Foundation**
- [ ] Set up project structure (Go modules, testing)
- [ ] Implement parser interface and registry
-- [ ] Tree-sitter integration for TypeScript
- [ ] Basic Node/Edge models

**Sprint 3-4: Graph Construction**
- [ ] Import/export extraction
- [ ] Dependency graph builder
- [ ] Neo4j integration
- [ ] GraphQL API scaffold

**Sprint 5-6: Layer Detection**
- [ ] Path-based layer inference
- [ ] Import-based layer detection
- [ ] Confidence scoring (basic)
- [ ] Merge strategy

**Sprint 7-8: TUI**
- [ ] Bubble Tea setup
- [ ] Layer view implementation
- [ ] Basic navigation
- [ ] Git integration (commit history)

**Deliverable:** Developer can run `architect` and see architecture map

### Phase 2: Social + Runtime Mirror (Weeks 9-16)

**Sprint 9-10: Git Mining**
- [ ] Co-change pattern detection
- [ ] Author attribution
- [ ] TimescaleDB integration
- [ ] Timeline view

**Sprint 11-12: Runtime SDK**
- [ ] TypeScript SDK
- [ ] React integration
- [ ] Opt-in observation protocol

**Sprint 13-14: Runtime Observation**
- [ ] Component render tracking
- [ ] API call tracing
- [ ] Database query observation

**Sprint 15-16: Convergence**
- [ ] Three-mirror confidence merging
- [ ] Runtime-validated dead code detection
- [ ] Ground truth confidence scores

**Deliverable:** Runtime-validated architecture with dead code detection

### Phase 3: Intelligence + IDE (Weeks 17-24)

**Sprint 17-18: Intelligence**
- [ ] Pattern matching engine
- [ ] Suggestion generation
- [ ] Confidence from social proof

**Sprint 19-20: Impact Analysis**
- [ ] Blast radius calculation
- [ ] Risk scoring
- [ ] Pre-commit warnings

**Sprint 21-22: Neovim LSP**
- [ ] LSP server implementation
- [ ] Hover/definition providers
- [ ] Telescope integration

**Sprint 23-24: Polish**
- [ ] Performance optimization
- [ ] Documentation
- [ ] Onboarding flow

**Deliverable:** Full architecture tool with TUI + Neovim support

---

## 9. Appendices

### Appendix A: Configuration Schema

```yaml
# .architect/config.yaml
version: "1.0"

# Project metadata
project:
  name: "my-app"
  type: "monorepo"  # or polyrepo
  languages: ["typescript", "go"]

# Auto-detection overrides (optional)
detection:
  layers:
    ui:
      patterns: ["**/*.tsx", "**/*.jsx"]
      exclude: ["**/*.test.tsx"]
    api:
      patterns: ["**/api/**"]
  
  domains:
    auth:
      patterns: ["**/auth/**", "**/authentication/**"]
    payment:
      patterns: ["**/payment/**", "**/billing/**"]

# Mirrors configuration
mirrors:
  static:
    enabled: true
    parsers:
      typescript:
        framework_detection: true
      go:
        module_analysis: true
  
  social:
    enabled: true
    lookback_days: 90
    min_pattern_occurrences: 3
  
  runtime:
    enabled: false  # Opt-in
    sample_rate: 0.1

# Storage
storage:
  graph:
    type: "neo4j"
    uri: "bolt://localhost:7687"
  time_series:
    type: "timescaledb"
    uri: "postgres://localhost:5432/architect"

# IDE integration
ide:
  suggestions:
    enabled: true
    min_confidence: 0.6
  impact_preview:
    enabled: true
    scope: "transitive"
```

### Appendix B: Error Codes

```go
const (
    // Parser errors
    ErrParseFailed      = "PARSE_001"
    ErrUnsupportedLang  = "PARSE_002"
    ErrIncrementalFail  = "PARSE_003"
    
    // Graph errors
    ErrNodeNotFound     = "GRAPH_001"
    ErrCycleDetected    = "GRAPH_002"
    ErrInvalidEdge      = "GRAPH_003"
    
    // Storage errors
    ErrDBConnection     = "STORE_001"
    ErrQueryFailed      = "STORE_002"
    ErrConstraintViol   = "STORE_003"
    
    // API errors
    ErrInvalidQuery     = "API_001"
    ErrRateLimited      = "API_002"
    ErrAuthFailed       = "API_003"
)
```

### Appendix C: Glossary

| Term | Definition |
|------|------------|
| **Architecture View** | System-level visualization of components and dependencies |
| **Blast Radius** | Set of components affected by a proposed change |
| **Confidence Score** | 0-1 score indicating certainty of an architectural assertion |
| **Convergence** | Process of combining multiple mirror sources into unified graph |
| **Layer** | Architectural stratum (ui, api, service, data, etc.) |
| **Mirror** | Information source (Static, Social, Runtime) |
| **Node** | Entity in the architecture graph (component, service, etc.) |
| **Social Proof** | Evidence from team patterns ("12 teammates do it this way") |
| **Static Mirror** | Information derived from code structure |
| **Three Mirrors** | Combined Static + Social + Runtime observation model |

---

**End of Specification Document**
