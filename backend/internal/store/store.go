package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Instance struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ContainerID string    `json:"containerId"`
	ChatPort    int       `json:"chatPort"` // host port for the hermes dashboard chat UI (0 if not yet started)
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	s := &Store{db: db}
	s.migrate()
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS instances (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    container_id TEXT NOT NULL DEFAULT '',
    chat_port    INTEGER NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL,
    updated_at   DATETIME NOT NULL
);
-- Idempotent migration for instances created before chat_port existed.
-- SQLite ignores the duplicate-column error so this is safe to run every boot.
`

func (s *Store) migrate() {
	_, _ = s.db.Exec(`ALTER TABLE instances ADD COLUMN chat_port INTEGER NOT NULL DEFAULT 0`)
}

func (s *Store) List() ([]Instance, error) {
	rows, err := s.db.Query(`SELECT id, name, container_id, chat_port, created_at, updated_at
                              FROM instances ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Instance
	for rows.Next() {
		var in Instance
		if err := rows.Scan(&in.ID, &in.Name, &in.ContainerID, &in.ChatPort, &in.CreatedAt, &in.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

func (s *Store) Get(id string) (Instance, error) {
	var in Instance
	err := s.db.QueryRow(`SELECT id, name, container_id, chat_port, created_at, updated_at
                          FROM instances WHERE id = ?`, id).
		Scan(&in.ID, &in.Name, &in.ContainerID, &in.ChatPort, &in.CreatedAt, &in.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return in, ErrNotFound
	}
	return in, err
}

func (s *Store) Insert(in Instance) error {
	_, err := s.db.Exec(`INSERT INTO instances (id, name, container_id, chat_port, created_at, updated_at)
                          VALUES (?, ?, ?, ?, ?, ?)`,
		in.ID, in.Name, in.ContainerID, in.ChatPort, in.CreatedAt, in.UpdatedAt)
	return err
}

func (s *Store) UpdateContainerID(id, containerID string, chatPort int) error {
	res, err := s.db.Exec(`UPDATE instances SET container_id = ?, chat_port = ?, updated_at = ? WHERE id = ?`,
		containerID, chatPort, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UpdateName(id, name string) error {
	res, err := s.db.Exec(`UPDATE instances SET name = ?, updated_at = ? WHERE id = ?`,
		name, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UsedChatPorts returns all non-zero chat_port values currently in the DB.
// Used by the manager to pick a free port for a new instance.
func (s *Store) UsedChatPorts() ([]int, error) {
	rows, err := s.db.Query(`SELECT chat_port FROM instances WHERE chat_port > 0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Delete(id string) error {
	res, err := s.db.Exec(`DELETE FROM instances WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
