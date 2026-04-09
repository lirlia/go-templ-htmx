package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"go-templ-htmx-admin/internal/app/views"
	apigen "go-templ-htmx-admin/internal/api/gen"
)

type Store struct {
	db *sql.DB
}

func Open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
`
	_, err := s.db.ExecContext(ctx, schema)
	return err
}

// ---- UI Store (internal/app) ----

func (s *Store) ListUsers(r *http.Request) ([]views.UserRow, error) {
	ctx := r.Context()
	rows, err := s.db.QueryContext(ctx, `SELECT id, email, name, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []views.UserRow
	for rows.Next() {
		var idStr, email, name, createdStr string
		if err := rows.Scan(&idStr, &email, &name, &createdStr); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, err
		}
		out = append(out, views.UserRow{
			ID:        idStr,
			Email:     email,
			Name:      name,
			CreatedAt: t,
		})
	}
	return out, rows.Err()
}

func (s *Store) CreateUser(r *http.Request, email, name string) (views.UserRow, error) {
	ctx := r.Context()
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, email, name, created_at) VALUES (?, ?, ?, ?)`,
		id.String(), email, name, now.Format(time.RFC3339),
	)
	if err != nil {
		return views.UserRow{}, err
	}
	return views.UserRow{ID: id.String(), Email: email, Name: name, CreatedAt: now}, nil
}

func (s *Store) DeleteUser(r *http.Request, id uuid.UUID) (bool, error) {
	ctx := r.Context()
	res, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id.String())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ---- API Store helpers ----

func (s *Store) APIListUsers(ctx context.Context) ([]apigen.User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, email, name, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []apigen.User
	for rows.Next() {
		var idStr, email, name, createdStr string
		if err := rows.Scan(&idStr, &email, &name, &createdStr); err != nil {
			return nil, err
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, err
		}
		out = append(out, apigen.User{ID: id, Email: email, Name: name, CreatedAt: t})
	}
	return out, rows.Err()
}

func (s *Store) APICreateUser(ctx context.Context, in *apigen.UserCreate) (*apigen.User, error) {
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, email, name, created_at) VALUES (?, ?, ?, ?)`,
		id.String(), in.Email, in.Name, now.Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	return &apigen.User{ID: id, Email: in.Email, Name: in.Name, CreatedAt: now}, nil
}

func (s *Store) APIGetUser(ctx context.Context, id uuid.UUID) (*apigen.User, bool, error) {
	var idStr, email, name, createdStr string
	err := s.db.QueryRowContext(ctx, `SELECT id, email, name, created_at FROM users WHERE id = ?`, id.String()).
		Scan(&idStr, &email, &name, &createdStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	createdAt, err := time.Parse(time.RFC3339, createdStr)
	if err != nil {
		return nil, false, err
	}
	return &apigen.User{ID: id, Email: email, Name: name, CreatedAt: createdAt}, true, nil
}

func (s *Store) APIDeleteUser(ctx context.Context, id uuid.UUID) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id.String())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

