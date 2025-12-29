package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

type DrawResult struct {
	ID       int    `json:"id"`
	Date     string `json:"date"`
	Result   string `json:"result"`
	Username string `json:"username"`
}

// InitDB initializes the SQLite database and creates table if not exists
func InitDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS draw_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL,
		result TEXT NOT NULL,
		username TEXT NOT NULL
	);`

	_, err = conn.Exec(createTableSQL)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &DB{conn: conn}, nil
}

// SaveResult saves a draw result to the database
func (d *DB) SaveResult(result, username string) error {
	date := time.Now().Format("2006-01-02")

	insertSQL := `INSERT INTO draw_results (date, result, username) VALUES (?, ?, ?)`
	_, err := d.conn.Exec(insertSQL, date, result, username)
	if err != nil {
		return fmt.Errorf("failed to save result: %w", err)
	}

	return nil
}

// GetResults retrieves all draw results from the database
func (d *DB) GetResults() ([]DrawResult, error) {
	rows, err := d.conn.Query("SELECT id, date, result, username FROM draw_results ORDER BY id DESC")
	if err != nil {
		return nil, fmt.Errorf("failed to query results: %w", err)
	}
	defer rows.Close()

	var results []DrawResult
	for rows.Next() {
		var r DrawResult
		if err := rows.Scan(&r.ID, &r.Date, &r.Result, &r.Username); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		results = append(results, r)
	}

	return results, nil
}

// GetResultsByUsername retrieves draw results for a specific user
func (d *DB) GetResultsByUsername(username string) ([]DrawResult, error) {
	rows, err := d.conn.Query("SELECT id, date, result, username FROM draw_results WHERE username = ? ORDER BY id DESC", username)
	if err != nil {
		return nil, fmt.Errorf("failed to query results: %w", err)
	}
	defer rows.Close()

	var results []DrawResult
	for rows.Next() {
		var r DrawResult
		if err := rows.Scan(&r.ID, &r.Date, &r.Result, &r.Username); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		results = append(results, r)
	}

	return results, nil
}

// Close closes the database connection
func (d *DB) Close() error {
	return d.conn.Close()
}
