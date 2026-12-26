package sqlstore

import (
	"context"
	"database/sql"

	"github.com/pursuit/pursuit/internal/domain"
)

const noteCols = `id, user_id, application_id, name, body, version, created_at, updated_at, path, hash`

func scanNote(row scanner) (domain.Note, error) {
	var n domain.Note
	var created, updated string
	if err := row.Scan(&n.ID, &n.UserID, &n.ApplicationID, &n.Name, &n.Body, &n.Version, &created, &updated, &n.Path, &n.Hash); err != nil {
		return domain.Note{}, err
	}
	var err error
	if n.CreatedAt, err = parseTime(created); err != nil {
		return domain.Note{}, err
	}
	n.UpdatedAt, err = parseTime(updated)
	n.Questions = domain.ParseRoundQuestions(n.Body)
	return n, err
}

// storedBody is what the row holds: a note in a vault keeps its text there only.
func storedBody(n domain.Note) string {
	if n.Path != "" {
		return ""
	}
	return n.Body
}

const insertNote = `INSERT INTO notes (` + noteCols + `) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

func (s *Store) CreateNote(ctx context.Context, n domain.Note) error {
	_, err := s.exec(ctx, insertNote,
		n.ID, n.UserID, n.ApplicationID, n.Name, storedBody(n), n.Version, formatTime(n.CreatedAt), formatTime(n.UpdatedAt), n.Path, n.Hash)
	return mapWriteErr(err)
}

// AdoptNote adds a note for a file found in the vault, unless another
// request already did.
func (s *Store) AdoptNote(ctx context.Context, n domain.Note) error {
	_, err := s.exec(ctx, insertNote+` ON CONFLICT DO NOTHING`,
		n.ID, n.UserID, n.ApplicationID, n.Name, storedBody(n), n.Version, formatTime(n.CreatedAt), formatTime(n.UpdatedAt), n.Path, n.Hash)
	return err
}

func (s *Store) GetNote(ctx context.Context, userID, id string) (domain.Note, error) {
	n, err := scanNote(s.queryRow(ctx, `SELECT `+noteCols+` FROM notes WHERE user_id=? AND id=?`, userID, id))
	if err == sql.ErrNoRows {
		return domain.Note{}, domain.NotFound("note")
	}
	return n, err
}

// ListNotes returns an application's notes files in the order they were made.
func (s *Store) ListNotes(ctx context.Context, userID, appID string) ([]domain.Note, error) {
	return s.notes(ctx, `user_id=? AND application_id=?`, userID, appID)
}

// AllNotes returns the user's notes files on every application.
func (s *Store) AllNotes(ctx context.Context, userID string) ([]domain.Note, error) {
	return s.notes(ctx, `user_id=?`, userID)
}

func (s *Store) notes(ctx context.Context, where string, args ...any) ([]domain.Note, error) {
	rows, err := s.query(ctx, `SELECT `+noteCols+` FROM notes WHERE `+where+` ORDER BY created_at, id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Note{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) noteVersion(ctx context.Context, userID, id string) func() (int, error) {
	return func() (int, error) {
		cur, err := s.GetNote(ctx, userID, id)
		if err != nil {
			return 0, err
		}
		return cur.Version, nil
	}
}

func (s *Store) UpdateNote(ctx context.Context, n domain.Note) error {
	res, err := s.exec(ctx, `UPDATE notes SET name=?, body=?, path=?, hash=?, version=version+1, updated_at=? WHERE id=? AND user_id=? AND version=?`,
		n.Name, storedBody(n), n.Path, n.Hash, formatTime(n.UpdatedAt), n.ID, n.UserID, n.Version)
	if err != nil {
		return mapWriteErr(err)
	}
	return changed(res, s.noteVersion(ctx, n.UserID, n.ID), "note")
}

func (s *Store) DeleteNote(ctx context.Context, userID, id string, version int) error {
	res, err := s.exec(ctx, `DELETE FROM notes WHERE id=? AND user_id=? AND version=?`, id, userID, version)
	if err != nil {
		return err
	}
	return changed(res, s.noteVersion(ctx, userID, id), "note")
}
