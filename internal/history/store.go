package history

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Entry represents a query history entry
type Entry struct {
	ID        int64
	Mode      int
	Prompt    string
	Answer    string
	Sources   []string
	CreatedAt time.Time
}

// Store manages query history in SQLite
type Store struct {
	db *sql.DB
}

// NewStore creates a new history store
func NewStore(rootPath string) (*Store, error) {
	dbPath := filepath.Join(rootPath, ".architect", "history.db")

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open history db: %w", err)
	}

	store := &Store{db: db}
	if err := store.init(); err != nil {
		return nil, err
	}

	return store, nil
}

// init creates the history table if it doesn't exist
func (s *Store) init() error {
	query := `
	CREATE TABLE IF NOT EXISTS history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		mode INTEGER NOT NULL,
		prompt TEXT NOT NULL,
		answer TEXT NOT NULL,
		sources TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_history_created ON history(created_at DESC);
	`

	_, err := s.db.Exec(query)
	return err
}

// Save saves a history entry
func (s *Store) Save(entry Entry) error {
	sourcesStr := ""
	if len(entry.Sources) > 0 {
		sourcesStr = fmt.Sprintf("%v", entry.Sources)
	}

	_, err := s.db.Exec(
		"INSERT INTO history (mode, prompt, answer, sources) VALUES (?, ?, ?, ?)",
		entry.Mode, entry.Prompt, entry.Answer, sourcesStr,
	)
	return err
}

// List returns recent history entries
func (s *Store) List(limit int) ([]Entry, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := s.db.Query(
		"SELECT id, mode, prompt, answer, sources, created_at FROM history ORDER BY created_at DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		var sourcesStr string
		err := rows.Scan(&e.ID, &e.Mode, &e.Prompt, &e.Answer, &sourcesStr, &e.CreatedAt)
		if err != nil {
			continue
		}
		entries = append(entries, e)
	}

	return entries, nil
}

// Close closes the database connection
func (s *Store) Close() error {
	return s.db.Close()
}
