package storage

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Database struct {
	DB *sql.DB
}

func NewDatabase() (*Database, error) {
	dir, _ := os.UserConfigDir()
	path := filepath.Join(dir, "PokerApp")
	os.MkdirAll(path, 0755)
	dbPath := filepath.Join(path, "data.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	database := &Database{DB: db}
	if err := database.migrate(); err != nil {
		return nil, err
	}
	return database, nil
}

func (d *Database) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT
	);
	CREATE TABLE IF NOT EXISTS players (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
	);
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		month TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS scores (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id INTEGER NOT NULL,
		player_id INTEGER NOT NULL,
		score REAL DEFAULT 0,
		FOREIGN KEY(session_id) REFERENCES sessions(id),
		FOREIGN KEY(player_id) REFERENCES players(id)
	);
	`
	_, err := d.DB.Exec(schema)
	return err
}

func (d *Database) Close() {
	d.DB.Close()
}

func (d *Database) SetSetting(key, value string) error {
	_, err := d.DB.Exec(`
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value;
	`, key, value)
	return err
}

func (d *Database) GetSetting(key string) (string, error) {
	var value string
	err := d.DB.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	return value, err
}
