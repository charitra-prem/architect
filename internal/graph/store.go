package graph

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Store persists the code graph and AI annotations
type Store struct {
	db   *sql.DB
	path string
}

// Entity represents a code entity (function, class, module)
type Entity struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // function, class, module, file
	FilePath  string    `json:"file_path"`
	Line      int       `json:"line"`
	Domain    string    `json:"domain,omitempty"`
	Component string    `json:"component,omitempty"`
	Layer     string    `json:"layer,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Edge represents a relationship between entities
type Edge struct {
	ID       string `json:"id"`
	SourceID string `json:"source_id"`
	TargetID string `json:"target_id"`
	Type     string `json:"type"` // calls, imports, extends, implements
}

// Annotation holds AI-generated metadata
type Annotation struct {
	EntityID   string   `json:"entity_id"`
	Summary    string   `json:"summary"`
	Tags       []string `json:"tags"`
	Complexity string   `json:"complexity"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// NewStore creates or opens a graph store
func NewStore(rootPath string) (*Store, error) {
	dir := filepath.Join(rootPath, ".architect")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	dbPath := filepath.Join(dir, "graph.db")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	s := &Store{db: db, path: dbPath}
	if err := s.init(); err != nil {
		db.Close()
		return nil, err
	}

	return s, nil
}

func (s *Store) init() error {
	schema := `
	CREATE TABLE IF NOT EXISTS entities (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		file_path TEXT,
		line INTEGER,
		domain TEXT,
		component TEXT,
		layer TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_entities_file ON entities(file_path);
	CREATE INDEX IF NOT EXISTS idx_entities_domain ON entities(domain);

	CREATE TABLE IF NOT EXISTS edges (
		id TEXT PRIMARY KEY,
		source_id TEXT NOT NULL,
		target_id TEXT NOT NULL,
		type TEXT NOT NULL,
		FOREIGN KEY (source_id) REFERENCES entities(id),
		FOREIGN KEY (target_id) REFERENCES entities(id)
	);
	CREATE INDEX IF NOT EXISTS idx_edges_source ON edges(source_id);
	CREATE INDEX IF NOT EXISTS idx_edges_target ON edges(target_id);

	CREATE TABLE IF NOT EXISTS annotations (
		entity_id TEXT PRIMARY KEY,
		summary TEXT,
		tags TEXT,
		complexity TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (entity_id) REFERENCES entities(id)
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

// UpsertEntity inserts or updates an entity
func (s *Store) UpsertEntity(e *Entity) error {
	_, err := s.db.Exec(`
		INSERT INTO entities (id, name, type, file_path, line, domain, component, layer, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, type=excluded.type, file_path=excluded.file_path,
			line=excluded.line, domain=excluded.domain, component=excluded.component,
			layer=excluded.layer, updated_at=excluded.updated_at`,
		e.ID, e.Name, e.Type, e.FilePath, e.Line, e.Domain, e.Component, e.Layer, time.Now())
	return err
}

// UpsertEdge inserts or updates an edge
func (s *Store) UpsertEdge(e *Edge) error {
	_, err := s.db.Exec(`
		INSERT INTO edges (id, source_id, target_id, type)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			source_id=excluded.source_id, target_id=excluded.target_id, type=excluded.type`,
		e.ID, e.SourceID, e.TargetID, e.Type)
	return err
}

// UpsertAnnotation inserts or updates an AI annotation
func (s *Store) UpsertAnnotation(a *Annotation) error {
	tags, _ := json.Marshal(a.Tags)
	_, err := s.db.Exec(`
		INSERT INTO annotations (entity_id, summary, tags, complexity, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(entity_id) DO UPDATE SET
			summary=excluded.summary, tags=excluded.tags, complexity=excluded.complexity, updated_at=excluded.updated_at`,
		a.EntityID, a.Summary, string(tags), a.Complexity, time.Now())
	return err
}

// GetEntity retrieves an entity by ID
func (s *Store) GetEntity(id string) (*Entity, error) {
	var e Entity
	err := s.db.QueryRow(`SELECT id, name, type, file_path, line, domain, component, layer, updated_at FROM entities WHERE id = ?`, id).
		Scan(&e.ID, &e.Name, &e.Type, &e.FilePath, &e.Line, &e.Domain, &e.Component, &e.Layer, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// GetEntitiesByFile returns all entities in a file
func (s *Store) GetEntitiesByFile(filePath string) ([]*Entity, error) {
	rows, err := s.db.Query(`SELECT id, name, type, file_path, line, domain, component, layer, updated_at FROM entities WHERE file_path = ?`, filePath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []*Entity
	for rows.Next() {
		var e Entity
		if err := rows.Scan(&e.ID, &e.Name, &e.Type, &e.FilePath, &e.Line, &e.Domain, &e.Component, &e.Layer, &e.UpdatedAt); err != nil {
			continue
		}
		entities = append(entities, &e)
	}
	return entities, nil
}

// GetAnnotation retrieves annotation for an entity
func (s *Store) GetAnnotation(entityID string) (*Annotation, error) {
	var a Annotation
	var tagsJSON string
	err := s.db.QueryRow(`SELECT entity_id, summary, tags, complexity, updated_at FROM annotations WHERE entity_id = ?`, entityID).
		Scan(&a.EntityID, &a.Summary, &tagsJSON, &a.Complexity, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(tagsJSON), &a.Tags)
	return &a, nil
}

// GetEdgesFrom returns all edges originating from an entity
func (s *Store) GetEdgesFrom(entityID string) ([]*Edge, error) {
	rows, err := s.db.Query(`SELECT id, source_id, target_id, type FROM edges WHERE source_id = ?`, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []*Edge
	for rows.Next() {
		var e Edge
		if err := rows.Scan(&e.ID, &e.SourceID, &e.TargetID, &e.Type); err != nil {
			continue
		}
		edges = append(edges, &e)
	}
	return edges, nil
}

// DeleteByFile removes all entities and their edges for a file
func (s *Store) DeleteByFile(filePath string) error {
	_, err := s.db.Exec(`
		DELETE FROM annotations WHERE entity_id IN (SELECT id FROM entities WHERE file_path = ?);
		DELETE FROM edges WHERE source_id IN (SELECT id FROM entities WHERE file_path = ?) OR target_id IN (SELECT id FROM entities WHERE file_path = ?);
		DELETE FROM entities WHERE file_path = ?`,
		filePath, filePath, filePath, filePath)
	return err
}

// Stats returns graph statistics
func (s *Store) Stats() (entities, edges, annotations int, err error) {
	s.db.QueryRow(`SELECT COUNT(*) FROM entities`).Scan(&entities)
	s.db.QueryRow(`SELECT COUNT(*) FROM edges`).Scan(&edges)
	s.db.QueryRow(`SELECT COUNT(*) FROM annotations`).Scan(&annotations)
	return
}

// Close closes the database
func (s *Store) Close() error {
	return s.db.Close()
}
