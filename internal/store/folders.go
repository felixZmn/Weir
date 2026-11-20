package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Folder is a flat per-user subscription grouping.
type Folder struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s *Store) CreateFolder(ctx context.Context, userID uuid.UUID, name string) (*Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name required")
	}
	id := uuid.New()
	var f Folder
	err := s.pool.QueryRow(ctx, `
INSERT INTO folders (id, user_id, name, created_at, updated_at)
VALUES ($1,$2,$3, NOW(), NOW())
RETURNING id, user_id, name, created_at, updated_at
`, id, userID, name).Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) ListFoldersByUser(ctx context.Context, userID uuid.UUID) ([]Folder, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, user_id, name, created_at, updated_at FROM folders
WHERE user_id = $1 ORDER BY name ASC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Folder
	for rows.Next() {
		var f Folder
		if err := rows.Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) GetFolderByIDForUser(ctx context.Context, userID, id uuid.UUID) (*Folder, error) {
	var f Folder
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, name, created_at, updated_at FROM folders
WHERE id = $1 AND user_id = $2
`, id, userID).Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// GetFolderByName returns the user's folder with the given name (exact match).
func (s *Store) GetFolderByName(ctx context.Context, userID uuid.UUID, name string) (*Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var f Folder
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, name, created_at, updated_at FROM folders
WHERE user_id = $1 AND name = $2
`, userID, name).Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// EnsureFolderByName returns an existing folder or creates one.
func (s *Store) EnsureFolderByName(ctx context.Context, userID uuid.UUID, name string) (*Folder, error) {
	f, err := s.GetFolderByName(ctx, userID, name)
	if err != nil || f != nil {
		return f, err
	}
	return s.CreateFolder(ctx, userID, name)
}

func (s *Store) RenameFolder(ctx context.Context, userID, id uuid.UUID, name string) (*Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name required")
	}
	var f Folder
	err := s.pool.QueryRow(ctx, `
UPDATE folders SET name = $3, updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, name, created_at, updated_at
`, id, userID, name).Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errors.New("name already used")
		}
		return nil, err
	}
	return &f, nil
}

// DeleteFolder removes the folder; subscriptions.folder_id is SET NULL via FK.
func (s *Store) DeleteFolder(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM folders WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) CountFoldersByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM folders WHERE user_id = $1`, userID).Scan(&n)
	return n, err
}
