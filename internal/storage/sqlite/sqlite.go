package sqlite

import (
	"UrlShortener/internal/storage"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mattn/go-sqlite3"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to open db: %w", op, err)
	}

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS urls (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	alias TEXT UNIQUE NOT NULL, 
    	url TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS idx_alias ON urls (alias);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to prepare table creation statement: %w", op, err)
	}

	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create table: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveURL(urlToSave string, alias string) (int64, error) {
	const op = "storage.sqlite.SaveURL"

	if urlToSave == "" || alias == "" {
		return 0, fmt.Errorf("%s: url and alias cannot be empty", op)
	}
	stmt, err := s.db.Prepare(`INSERT INTO urls (url, alias) VALUES (?, ?)`)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to prepare insert statement: %w", op, err)
	}

	res, err := stmt.Exec(urlToSave, alias)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && errors.Is(sqliteErr.ExtendedCode, sqlite3.ErrConstraintUnique) {
			return 0, storage.ErrUrlExists
		}

		return 0, fmt.Errorf("%s: failed to insert url: %w", op, err)
	}
	return res.LastInsertId()
}

func (s *Storage) GetURL(alias string) (string, error) {
	const op = "storage.sqlite.GetUrl"

	if alias == "" {
		return "", fmt.Errorf("%s: alias cannot be empty", op)
	}

	stmt, err := s.db.Prepare(`SELECT url FROM urls WHERE alias = ? LIMIT 1`)
	if err != nil {
		return "", fmt.Errorf("%s: failed to prepare select statement: %w", op, err)
	}

	var resUrl string
	err = stmt.QueryRow(alias).Scan(&resUrl)
	if errors.Is(err, sql.ErrNoRows) {
		return "", storage.ErrUrlNotFound
	}
	if err != nil {
		return "", fmt.Errorf("%s: failed to query url: %w", op, err)
	}

	return resUrl, nil
}
