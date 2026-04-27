package symbols

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Index manages the symbol database
type Index struct {
	db       *sql.DB
	rootPath string
}

// NewIndex creates or opens a symbol index
func NewIndex(rootPath string) (*Index, error) {
	dbPath := filepath.Join(rootPath, ".architect", "symbols.db")

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	idx := &Index{
		db:       db,
		rootPath: rootPath,
	}

	if err := idx.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return idx, nil
}

// initSchema creates the database tables
func (idx *Index) initSchema() error {
	// Check if we need to migrate (name_lower column missing)
	var count int
	err := idx.db.QueryRow(`
		SELECT COUNT(*) FROM pragma_table_info('symbols') WHERE name='name_lower'
	`).Scan(&count)

	needsMigration := err != nil || count == 0

	if needsMigration {
		// Drop old tables and recreate
		idx.db.Exec("DROP TABLE IF EXISTS symbols")
		idx.db.Exec("DROP TABLE IF EXISTS files")
	}

	schema := `
	CREATE TABLE IF NOT EXISTS files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT UNIQUE NOT NULL,
		language TEXT,
		hash TEXT,
		indexed_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS symbols (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_id INTEGER NOT NULL,
		kind TEXT NOT NULL,
		name TEXT NOT NULL,
		name_lower TEXT NOT NULL,
		signature TEXT,
		line INTEGER,
		end_line INTEGER,
		column INTEGER,
		end_column INTEGER,
		receiver TEXT,
		return_type TEXT,
		import_path TEXT,
		parameters_json TEXT,
		fields_json TEXT,
		FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_symbols_name ON symbols(name);
	CREATE INDEX IF NOT EXISTS idx_symbols_name_lower ON symbols(name_lower);
	CREATE INDEX IF NOT EXISTS idx_symbols_kind ON symbols(kind);
	CREATE INDEX IF NOT EXISTS idx_symbols_file ON symbols(file_id);
	CREATE INDEX IF NOT EXISTS idx_files_path ON files(path);
	CREATE INDEX IF NOT EXISTS idx_files_language ON files(language);
	`

	_, err = idx.db.Exec(schema)
	return err
}

// Close closes the database connection
func (idx *Index) Close() error {
	return idx.db.Close()
}

// IndexFile indexes a single file and stores its symbols
func (idx *Index) IndexFile(fileIndex *FileIndex) error {
	tx, err := idx.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete existing file entry (cascades to symbols)
	_, err = tx.Exec("DELETE FROM files WHERE path = ?", fileIndex.FilePath)
	if err != nil {
		return err
	}

	// Insert file
	result, err := tx.Exec(
		"INSERT INTO files (path, language, hash, indexed_at) VALUES (?, ?, ?, ?)",
		fileIndex.FilePath, fileIndex.Language, fileIndex.Hash, fileIndex.LastIndexed,
	)
	if err != nil {
		return err
	}

	fileID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Insert symbols
	stmt, err := tx.Prepare(`
		INSERT INTO symbols (
			file_id, kind, name, name_lower, signature, line, end_line, column, end_column,
			receiver, return_type, import_path, parameters_json, fields_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, sym := range fileIndex.Symbols {
		paramsJSON, _ := json.Marshal(sym.Parameters)
		fieldsJSON, _ := json.Marshal(sym.Fields)

		_, err = stmt.Exec(
			fileID,
			sym.Kind.String(),
			sym.Name,
			strings.ToLower(sym.Name),
			sym.Signature,
			sym.Line,
			sym.EndLine,
			sym.Column,
			sym.EndColumn,
			sym.Receiver,
			sym.ReturnType,
			sym.ImportPath,
			string(paramsJSON),
			string(fieldsJSON),
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// RemoveFile removes a file and its symbols from the index
func (idx *Index) RemoveFile(filePath string) error {
	_, err := idx.db.Exec("DELETE FROM files WHERE path = ?", filePath)
	return err
}

// GetFileHash returns the hash of an indexed file (for change detection)
func (idx *Index) GetFileHash(filePath string) (string, error) {
	var hash string
	err := idx.db.QueryRow("SELECT hash FROM files WHERE path = ?", filePath).Scan(&hash)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return hash, err
}

// SearchResult represents a search result
type SearchResult struct {
	FilePath string
	Symbol   Symbol
	Score    float64
	Snippet  string
}

// Search searches for symbols by name using LIKE matching
func (idx *Index) Search(query string, limit int) ([]SearchResult, error) {
	if limit == 0 {
		limit = 50
	}

	queryLower := strings.ToLower(query)

	// Search for exact match first, then prefix, then contains
	rows, err := idx.db.Query(`
		SELECT
			f.path,
			s.kind,
			s.name,
			s.signature,
			s.line,
			s.end_line,
			s.column,
			s.end_column,
			s.receiver,
			s.return_type,
			s.import_path,
			s.parameters_json,
			s.fields_json,
			CASE
				WHEN s.name_lower = ? THEN 1.0
				WHEN s.name_lower LIKE ? THEN 0.8
				ELSE 0.5
			END as score
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE s.name_lower LIKE ?
		ORDER BY score DESC, s.name
		LIMIT ?
	`, queryLower, queryLower+"%", "%"+queryLower+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return idx.scanSearchResults(rows)
}

// SearchByKind searches for symbols of a specific kind
func (idx *Index) SearchByKind(kind SymbolKind, limit int) ([]SearchResult, error) {
	if limit == 0 {
		limit = 100
	}

	rows, err := idx.db.Query(`
		SELECT
			f.path,
			s.kind,
			s.name,
			s.signature,
			s.line,
			s.end_line,
			s.column,
			s.end_column,
			s.receiver,
			s.return_type,
			s.import_path,
			s.parameters_json,
			s.fields_json,
			1.0 as score
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE s.kind = ?
		ORDER BY s.name
		LIMIT ?
	`, kind.String(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return idx.scanSearchResults(rows)
}

// GetFileSymbols returns all symbols in a file
func (idx *Index) GetFileSymbols(filePath string) ([]Symbol, error) {
	rows, err := idx.db.Query(`
		SELECT
			s.kind,
			s.name,
			s.signature,
			s.line,
			s.end_line,
			s.column,
			s.end_column,
			s.receiver,
			s.return_type,
			s.import_path,
			s.parameters_json,
			s.fields_json
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE f.path = ?
		ORDER BY s.line
	`, filePath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []Symbol
	for rows.Next() {
		sym, err := idx.scanSymbol(rows)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, sym)
	}

	return symbols, rows.Err()
}

// GetImports returns all imports for a file
func (idx *Index) GetImports(filePath string) ([]Symbol, error) {
	rows, err := idx.db.Query(`
		SELECT
			s.kind,
			s.name,
			s.signature,
			s.line,
			s.end_line,
			s.column,
			s.end_column,
			s.receiver,
			s.return_type,
			s.import_path,
			s.parameters_json,
			s.fields_json
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE f.path = ? AND s.kind = 'import'
		ORDER BY s.line
	`, filePath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []Symbol
	for rows.Next() {
		sym, err := idx.scanSymbol(rows)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, sym)
	}

	return symbols, rows.Err()
}

// FindReferences finds files that import a given path
func (idx *Index) FindReferences(importPath string) ([]string, error) {
	rows, err := idx.db.Query(`
		SELECT DISTINCT f.path
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE s.kind = 'import' AND s.import_path LIKE ?
	`, "%"+importPath+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, err
		}
		files = append(files, path)
	}

	return files, rows.Err()
}

// GetStats returns statistics about the index
func (idx *Index) GetStats() (*IndexStats, error) {
	stats := &IndexStats{
		ByLanguage: make(map[string]int),
	}

	// Total files
	idx.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&stats.TotalFiles)

	// Total symbols
	idx.db.QueryRow("SELECT COUNT(*) FROM symbols").Scan(&stats.TotalSymbols)

	// Counts by kind
	idx.db.QueryRow("SELECT COUNT(*) FROM symbols WHERE kind = 'function'").Scan(&stats.FunctionCount)
	idx.db.QueryRow("SELECT COUNT(*) FROM symbols WHERE kind = 'method'").Scan(&stats.MethodCount)
	idx.db.QueryRow("SELECT COUNT(*) FROM symbols WHERE kind = 'class'").Scan(&stats.ClassCount)
	idx.db.QueryRow("SELECT COUNT(*) FROM symbols WHERE kind = 'struct'").Scan(&stats.StructCount)
	idx.db.QueryRow("SELECT COUNT(*) FROM symbols WHERE kind = 'import'").Scan(&stats.ImportCount)

	// By language
	rows, err := idx.db.Query("SELECT language, COUNT(*) FROM files GROUP BY language")
	if err != nil {
		return stats, nil
	}
	defer rows.Close()

	for rows.Next() {
		var lang string
		var count int
		if err := rows.Scan(&lang, &count); err != nil {
			continue
		}
		stats.ByLanguage[lang] = count
	}

	return stats, nil
}

// GetAllFiles returns all indexed file paths
func (idx *Index) GetAllFiles() ([]string, error) {
	rows, err := idx.db.Query("SELECT path FROM files ORDER BY path")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, err
		}
		files = append(files, path)
	}

	return files, rows.Err()
}

// GetIndexedAt returns when a file was last indexed
func (idx *Index) GetIndexedAt(filePath string) (time.Time, error) {
	var indexedAt time.Time
	err := idx.db.QueryRow("SELECT indexed_at FROM files WHERE path = ?", filePath).Scan(&indexedAt)
	if err == sql.ErrNoRows {
		return time.Time{}, nil
	}
	return indexedAt, err
}

// helper functions

func (idx *Index) scanSearchResults(rows *sql.Rows) ([]SearchResult, error) {
	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		var kindStr string
		var paramsJSON, fieldsJSON string
		var receiver, returnType, importPath sql.NullString

		err := rows.Scan(
			&r.FilePath,
			&kindStr,
			&r.Symbol.Name,
			&r.Symbol.Signature,
			&r.Symbol.Line,
			&r.Symbol.EndLine,
			&r.Symbol.Column,
			&r.Symbol.EndColumn,
			&receiver,
			&returnType,
			&importPath,
			&paramsJSON,
			&fieldsJSON,
			&r.Score,
		)
		if err != nil {
			return nil, err
		}

		r.Symbol.Kind, _ = ParseSymbolKind(kindStr)
		if receiver.Valid {
			r.Symbol.Receiver = receiver.String
		}
		if returnType.Valid {
			r.Symbol.ReturnType = returnType.String
		}
		if importPath.Valid {
			r.Symbol.ImportPath = importPath.String
		}
		json.Unmarshal([]byte(paramsJSON), &r.Symbol.Parameters)
		json.Unmarshal([]byte(fieldsJSON), &r.Symbol.Fields)

		results = append(results, r)
	}

	return results, rows.Err()
}

func (idx *Index) scanSymbol(rows *sql.Rows) (Symbol, error) {
	var sym Symbol
	var kindStr string
	var paramsJSON, fieldsJSON string
	var receiver, returnType, importPath sql.NullString

	err := rows.Scan(
		&kindStr,
		&sym.Name,
		&sym.Signature,
		&sym.Line,
		&sym.EndLine,
		&sym.Column,
		&sym.EndColumn,
		&receiver,
		&returnType,
		&importPath,
		&paramsJSON,
		&fieldsJSON,
	)
	if err != nil {
		return sym, err
	}

	sym.Kind, _ = ParseSymbolKind(kindStr)
	if receiver.Valid {
		sym.Receiver = receiver.String
	}
	if returnType.Valid {
		sym.ReturnType = returnType.String
	}
	if importPath.Valid {
		sym.ImportPath = importPath.String
	}
	json.Unmarshal([]byte(paramsJSON), &sym.Parameters)
	json.Unmarshal([]byte(fieldsJSON), &sym.Fields)

	return sym, nil
}
