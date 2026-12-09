// Package store persists drafts and their provenance in SQLite. The state
// machine is enforced here so no code path can publish an unapproved draft:
// new → edited → approved → published (approving directly from new is
// allowed; publishing anything else is not).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Draft states.
const (
	StateNew       = "new"
	StateEdited    = "edited"
	StateApproved  = "approved"
	StatePublished = "published"
)

var ErrInvalidTransition = errors.New("store: invalid state transition")

// Draft is one candidate post plus its provenance: what generated it, with
// which model, against which rules version.
type Draft struct {
	ID           int64
	CreatedAt    time.Time
	State        string
	Body         string
	Source       string
	Model        string
	RulesVersion string
	PostID       string
}

type Store struct {
	db *sql.DB
}

// Open creates the database (and its parent directory) and migrates it.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("store: creating directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("store: opening %s: %w", path, err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.migrateArticles(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS drafts (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	created_at    TEXT NOT NULL,
	state         TEXT NOT NULL CHECK (state IN ('new','edited','approved','published')),
	body          TEXT NOT NULL,
	source        TEXT NOT NULL DEFAULT '',
	model         TEXT NOT NULL DEFAULT '',
	rules_version TEXT NOT NULL DEFAULT '',
	post_id       TEXT NOT NULL DEFAULT ''
)`)
	if err != nil {
		return fmt.Errorf("store: migrating: %w", err)
	}
	return nil
}

// SeenArticles tracks which feed URLs already produced drafts, so a feed
// poll never drafts the same article twice.
func (s *Store) migrateArticles() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS seen_articles (
	url        TEXT PRIMARY KEY,
	first_seen TEXT NOT NULL
)`)
	if err != nil {
		return fmt.Errorf("store: migrating seen_articles: %w", err)
	}
	return nil
}

// SeenArticle reports whether the url was already drafted from.
func (s *Store) SeenArticle(url string) (bool, error) {
	var one int
	err := s.db.QueryRow(`SELECT 1 FROM seen_articles WHERE url = ?`, url).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: checking seen article: %w", err)
	}
	return true, nil
}

// MarkArticle records a url as drafted from. Re-marking is a no-op.
func (s *Store) MarkArticle(url string) error {
	_, err := s.db.Exec(`
INSERT OR IGNORE INTO seen_articles (url, first_seen) VALUES (?, ?)`,
		url, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("store: marking article: %w", err)
	}
	return nil
}

func (s *Store) Close() error { return s.db.Close() }

// InsertDraft saves a candidate in state new and returns its id.
func (s *Store) InsertDraft(body, source, model, rulesVersion string) (int64, error) {
	res, err := s.db.Exec(`
INSERT INTO drafts (created_at, state, body, source, model, rules_version)
VALUES (?, ?, ?, ?, ?, ?)`,
		time.Now().UTC().Format(time.RFC3339), StateNew, body, source, model, rulesVersion)
	if err != nil {
		return 0, fmt.Errorf("store: inserting draft: %w", err)
	}
	return res.LastInsertId()
}

// ListDrafts returns drafts newest first.
func (s *Store) ListDrafts() ([]Draft, error) {
	return s.query(`SELECT id, created_at, state, body, source, model, rules_version, post_id
FROM drafts ORDER BY id DESC`)
}

func (s *Store) GetDraft(id int64) (Draft, error) {
	d, err := s.query(`SELECT id, created_at, state, body, source, model, rules_version, post_id
FROM drafts WHERE id = ?`, id)
	if err != nil {
		return Draft{}, err
	}
	if len(d) == 0 {
		return Draft{}, fmt.Errorf("store: draft %d not found", id)
	}
	return d[0], nil
}

// SetBody updates the text and marks the draft edited. Published drafts are
// immutable — they already exist on LinkedIn.
func (s *Store) SetBody(id int64, body string) error {
	d, err := s.GetDraft(id)
	if err != nil {
		return err
	}
	if d.State == StatePublished {
		return fmt.Errorf("%w: draft %d is published", ErrInvalidTransition, id)
	}
	if _, err := s.db.Exec(`UPDATE drafts SET body = ?, state = ? WHERE id = ?`,
		body, StateEdited, id); err != nil {
		return fmt.Errorf("store: saving edited body: %w", err)
	}
	return nil
}

// Approve moves a draft to approved, the only state publish accepts.
func (s *Store) Approve(id int64) error {
	d, err := s.GetDraft(id)
	if err != nil {
		return err
	}
	if d.State != StateNew && d.State != StateEdited {
		return fmt.Errorf("%w: draft %d is %s", ErrInvalidTransition, id, d.State)
	}
	return s.setState(id, StateApproved, d.State)
}

// Reopen returns a published draft to approved, clearing the post id. It is
// for the case where the post was deleted on LinkedIn: the draft is the only
// remaining copy and can be edited and published again.
func (s *Store) Reopen(id int64) error {
	d, err := s.GetDraft(id)
	if err != nil {
		return err
	}
	if d.State != StatePublished {
		return fmt.Errorf("%w: draft %d is %s, only published drafts reopen", ErrInvalidTransition, id, d.State)
	}
	if _, err := s.db.Exec(`UPDATE drafts SET state = ?, post_id = '' WHERE id = ?`,
		StateApproved, id); err != nil {
		return fmt.Errorf("store: reopening draft: %w", err)
	}
	return nil
}

// MarkPublished records the LinkedIn post id on an approved draft.
func (s *Store) MarkPublished(id int64, postID string) error {
	d, err := s.GetDraft(id)
	if err != nil {
		return err
	}
	if d.State != StateApproved {
		return fmt.Errorf("%w: draft %d is %s, only approved drafts publish", ErrInvalidTransition, id, d.State)
	}
	if _, err := s.db.Exec(`UPDATE drafts SET state = ?, post_id = ? WHERE id = ?`,
		StatePublished, postID, id); err != nil {
		return fmt.Errorf("store: marking published: %w", err)
	}
	return nil
}

func (s *Store) setState(id int64, to, _ string) error {
	if _, err := s.db.Exec(`UPDATE drafts SET state = ? WHERE id = ?`, to, id); err != nil {
		return fmt.Errorf("store: updating state: %w", err)
	}
	return nil
}

func (s *Store) query(q string, args ...any) ([]Draft, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: query: %w", err)
	}
	defer rows.Close()

	var out []Draft
	for rows.Next() {
		var d Draft
		var createdAt string
		if err := rows.Scan(&d.ID, &createdAt, &d.State, &d.Body, &d.Source, &d.Model, &d.RulesVersion, &d.PostID); err != nil {
			return nil, fmt.Errorf("store: scanning draft: %w", err)
		}
		d.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		out = append(out, d)
	}
	return out, rows.Err()
}
