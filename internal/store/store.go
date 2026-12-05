package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"fpaplanning/internal/model"

	_ "modernc.org/sqlite"
)

// Scenario is a named snapshot of inputs. Kind is "working" or "version".
type Scenario struct {
	ID      int64
	Name    string
	Note    string
	Kind    string
	Inputs  model.Inputs
	Updated time.Time
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			token TEXT PRIMARY KEY,
			csrf TEXT NOT NULL,
			expires INTEGER NOT NULL
		);
		CREATE TABLE IF NOT EXISTS scenarios (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL,
			inputs TEXT NOT NULL,
			updated INTEGER NOT NULL
		);
	`)
	return err
}

func (s *Store) CreateSession(token, csrf string, expires time.Time) error {
	_, err := s.db.Exec(`INSERT INTO sessions (token, csrf, expires) VALUES (?, ?, ?)`,
		token, csrf, expires.Unix())
	return err
}

func (s *Store) Session(token string) (csrf string, ok bool, err error) {
	if token == "" {
		return "", false, nil
	}
	var expires int64
	err = s.db.QueryRow(`SELECT csrf, expires FROM sessions WHERE token = ?`, token).Scan(&csrf, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if time.Now().Unix() > expires {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return "", false, nil
	}
	return csrf, true, nil
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

func (s *Store) EnsureWorking(in model.Inputs) error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM scenarios WHERE kind = 'working'`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return s.insert("Working", "Current assumptions", "working", in)
}

func (s *Store) Working() (Scenario, error) {
	return s.one(`SELECT id, name, note, kind, inputs, updated FROM scenarios WHERE kind = 'working' ORDER BY id LIMIT 1`)
}

func (s *Store) SaveWorking(in model.Inputs) error {
	cur, err := s.Working()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE scenarios SET inputs = ?, updated = ? WHERE id = ?`, string(raw), time.Now().Unix(), cur.ID)
	return err
}

func (s *Store) SaveVersion(name, note string, in model.Inputs) (int64, error) {
	if name == "" {
		return 0, errors.New("name required")
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return 0, err
	}
	res, err := s.db.Exec(`INSERT INTO scenarios (name, note, kind, inputs, updated) VALUES (?, ?, 'version', ?, ?)`,
		name, note, string(raw), time.Now().Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) insert(name, note, kind string, in model.Inputs) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO scenarios (name, note, kind, inputs, updated) VALUES (?, ?, ?, ?, ?)`,
		name, note, kind, string(raw), time.Now().Unix())
	return err
}

func (s *Store) List() ([]Scenario, error) {
	rows, err := s.db.Query(`SELECT id, name, note, kind, inputs, updated FROM scenarios ORDER BY CASE kind WHEN 'working' THEN 0 ELSE 1 END, updated DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Scenario
	for rows.Next() {
		sc, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

func (s *Store) Get(id int64) (Scenario, error) {
	return s.one(`SELECT id, name, note, kind, inputs, updated FROM scenarios WHERE id = ?`, id)
}

func (s *Store) one(q string, args ...any) (Scenario, error) {
	row := s.db.QueryRow(q, args...)
	return scan(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Scenario, error) {
	var sc Scenario
	var raw string
	var updated int64
	if err := row.Scan(&sc.ID, &sc.Name, &sc.Note, &sc.Kind, &raw, &updated); err != nil {
		return Scenario{}, err
	}
	if err := json.Unmarshal([]byte(raw), &sc.Inputs); err != nil {
		return Scenario{}, err
	}
	sc.Updated = time.Unix(updated, 0).UTC()
	return sc, nil
}
