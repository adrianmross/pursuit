package sqlstore

import (
	"context"
	"database/sql"
)

// NotesProvider is where the user keeps their notes files, "" when they have
// never picked.
func (s *Store) NotesProvider(ctx context.Context, userID string) (string, error) {
	var p string
	err := s.queryRow(ctx, `SELECT provider FROM note_settings WHERE user_id=?`, userID).Scan(&p)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return p, err
}

func (s *Store) SetNotesProvider(ctx context.Context, userID, provider string) error {
	_, err := s.exec(ctx, `INSERT INTO note_settings (user_id, provider) VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET provider=excluded.provider`, userID, provider)
	return err
}

// NoteFolders is the vault folder of each application that has one, by
// application id.
func (s *Store) NoteFolders(ctx context.Context, userID string) (map[string]string, error) {
	rows, err := s.query(ctx, `SELECT application_id, path FROM note_folders WHERE user_id=?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var app, path string
		if err := rows.Scan(&app, &path); err != nil {
			return nil, err
		}
		out[app] = path
	}
	return out, rows.Err()
}

func (s *Store) SetNoteFolder(ctx context.Context, userID, appID, path string) error {
	_, err := s.exec(ctx, `INSERT INTO note_folders (application_id, user_id, path) VALUES (?, ?, ?)
		ON CONFLICT(application_id) DO NOTHING`, appID, userID, path)
	return mapWriteErr(err)
}
