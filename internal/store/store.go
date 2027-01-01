// Package store keeps immutable, filtered session records in local SQLite.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/DaniilEvdokimov/trace-quokka/internal/session"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

type Entry struct {
	ID, Status, Imported string
}

func Open(dir string) (*Store, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(abs, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(abs, "sessions.db")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = file.Close(); err != nil {
		return nil, err
	}
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	uri := url.URL{Scheme: "file", Path: p, RawQuery: "_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS runs (
seq INTEGER PRIMARY KEY,
id TEXT NOT NULL UNIQUE,
status TEXT NOT NULL,
imported TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
version INTEGER NOT NULL,
facts BLOB NOT NULL
)`); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize session database: %w", err)
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Save(run session.Run) (bool, error) {
	data, err := json.Marshal(run)
	if err != nil {
		return false, err
	}
	res, err := s.db.Exec("INSERT INTO runs(id,status,version,facts) VALUES(?,?,1,?) ON CONFLICT(id) DO NOTHING", run.ID, run.Status, data)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) List(limit int) ([]Entry, error) {
	rows, err := s.db.Query("SELECT id,status,imported FROM runs ORDER BY seq DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Status, &e.Imported); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (s *Store) Get(id string) (session.Run, error) {
	var r session.Run
	var data []byte
	var version int
	err := s.db.QueryRow("SELECT version,facts FROM runs WHERE id=? OR ?='last' ORDER BY seq DESC LIMIT 1", id, id).Scan(&version, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errors.New("session not found")
	}
	if err != nil {
		return r, err
	}
	if version != 1 {
		return r, errors.New("unsupported session version")
	}
	if err = json.Unmarshal(data, &r); err != nil {
		return r, errors.New("invalid stored session")
	}
	return r, nil
}

func (s *Store) Delete(id string) error {
	res, err := s.db.Exec("DELETE FROM runs WHERE id=?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return errors.New("session not found")
	}
	return err
}
