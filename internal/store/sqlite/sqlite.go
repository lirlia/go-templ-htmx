package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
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

func (s *Store) logActivity(ctx context.Context, actor, action, entityType, entityID string, meta any) error {
	metaJSON := "{}"
	if meta != nil {
		b, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		metaJSON = string(b)
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO activity_log (id, actor, action, entity_type, entity_id, created_at, meta_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		uuid.New().String(),
		actor,
		action,
		entityType,
		entityID,
		time.Now().UTC().Format(time.RFC3339),
		metaJSON,
	)
	return err
}

func (s *Store) migrate(ctx context.Context) error {
	const schema = `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY,
  key TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_projects_key ON projects(key);

CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY,
  project_id TEXT NULL,
  title TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TEXT NOT NULL,
  FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_tasks_project ON tasks(project_id);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);

CREATE TABLE IF NOT EXISTS activity_log (
  id TEXT PRIMARY KEY,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  entity_type TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  meta_json TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS idx_activity_created ON activity_log(created_at DESC);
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
	if n > 0 {
		_ = s.logActivity(ctx, "admin", "delete", "user", id.String(), nil)
	}
	return n > 0, nil
}

func (s *Store) ListProjects(r *http.Request, q string) ([]views.ProjectRow, error) {
	ctx := r.Context()
	where := ""
	args := []any{}
	if strings.TrimSpace(q) != "" {
		where = "WHERE key LIKE ? OR name LIKE ?"
		qq := "%" + q + "%"
		args = append(args, qq, qq)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, key, name, created_at FROM projects `+where+` ORDER BY created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []views.ProjectRow
	for rows.Next() {
		var idStr, key, name, createdStr string
		if err := rows.Scan(&idStr, &key, &name, &createdStr); err != nil {
			return nil, err
		}
		tm, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, err
		}
		out = append(out, views.ProjectRow{ID: idStr, Key: key, Name: name, CreatedAt: tm})
	}
	return out, rows.Err()
}

func (s *Store) CreateProject(r *http.Request, key, name string) (views.ProjectRow, error) {
	ctx := r.Context()
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO projects (id, key, name, created_at) VALUES (?, ?, ?, ?)`,
		id.String(), key, name, now.Format(time.RFC3339),
	)
	if err != nil {
		return views.ProjectRow{}, err
	}
	_ = s.logActivity(ctx, "admin", "create", "project", id.String(), map[string]any{"key": key})
	return views.ProjectRow{ID: id.String(), Key: key, Name: name, CreatedAt: now}, nil
}

func (s *Store) DeleteProject(r *http.Request, id uuid.UUID) (bool, error) {
	ctx := r.Context()
	res, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id.String())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		_ = s.logActivity(ctx, "admin", "delete", "project", id.String(), nil)
	}
	return n > 0, nil
}

func (s *Store) ListTasks(r *http.Request, q string, status string) ([]views.TaskRow, error) {
	ctx := r.Context()
	whereParts := []string{}
	args := []any{}
	if strings.TrimSpace(q) != "" {
		whereParts = append(whereParts, "title LIKE ?")
		args = append(args, "%"+q+"%")
	}
	if strings.TrimSpace(status) != "" {
		whereParts = append(whereParts, "status = ?")
		args = append(args, status)
	}
	where := ""
	if len(whereParts) > 0 {
		where = "WHERE " + strings.Join(whereParts, " AND ")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, project_id, title, status, created_at FROM tasks `+where+` ORDER BY created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []views.TaskRow
	for rows.Next() {
		var idStr, projectIDStr, title, st, createdStr sql.NullString
		if err := rows.Scan(&idStr, &projectIDStr, &title, &st, &createdStr); err != nil {
			return nil, err
		}
		tm, err := time.Parse(time.RFC3339, createdStr.String)
		if err != nil {
			return nil, err
		}
		out = append(out, views.TaskRow{
			ID:        idStr.String,
			ProjectID: projectIDStr.String,
			Title:     title.String,
			Status:    st.String,
			CreatedAt: tm,
		})
	}
	return out, rows.Err()
}

func (s *Store) CreateTask(r *http.Request, title, status string) (views.TaskRow, error) {
	ctx := r.Context()
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO tasks (id, project_id, title, status, created_at) VALUES (?, NULL, ?, ?, ?)`,
		id.String(), title, status, now.Format(time.RFC3339),
	)
	if err != nil {
		return views.TaskRow{}, err
	}
	_ = s.logActivity(ctx, "admin", "create", "task", id.String(), map[string]any{"title": title})
	return views.TaskRow{ID: id.String(), Title: title, Status: status, CreatedAt: now}, nil
}

func (s *Store) DeleteTask(r *http.Request, id uuid.UUID) (bool, error) {
	ctx := r.Context()
	res, err := s.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id.String())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		_ = s.logActivity(ctx, "admin", "delete", "task", id.String(), nil)
	}
	return n > 0, nil
}

func (s *Store) ListActivity(r *http.Request, limit, offset int) ([]views.ActivityRow, error) {
	ctx := r.Context()
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, actor, action, entity_type, entity_id, created_at
		 FROM activity_log
		 ORDER BY created_at DESC
		 LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []views.ActivityRow
	for rows.Next() {
		var idStr, actor, action, et, eid, createdStr string
		if err := rows.Scan(&idStr, &actor, &action, &et, &eid, &createdStr); err != nil {
			return nil, err
		}
		tm, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, err
		}
		out = append(out, views.ActivityRow{
			ID:        idStr,
			Actor:     actor,
			Action:    action,
			Entity:    et,
			EntityID:  eid,
			CreatedAt: tm,
		})
	}
	return out, rows.Err()
}

// ---- API Store helpers ----

func (s *Store) APIListUsers(ctx context.Context, q string, limit, offset int) ([]apigen.User, int, error) {
	where := ""
	args := []any{}
	if strings.TrimSpace(q) != "" {
		where = "WHERE email LIKE ? OR name LIKE ?"
		qq := "%" + q + "%"
		args = append(args, qq, qq)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, email, name, created_at FROM users `+where+` ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []apigen.User
	for rows.Next() {
		var idStr, email, name, createdStr string
		if err := rows.Scan(&idStr, &email, &name, &createdStr); err != nil {
			return nil, 0, err
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, 0, err
		}
		t, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, apigen.User{ID: id, Email: email, Name: name, CreatedAt: t})
	}
	return out, total, rows.Err()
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
	_ = s.logActivity(ctx, "api", "create", "user", id.String(), map[string]any{"email": in.Email})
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
	if n > 0 {
		_ = s.logActivity(ctx, "api", "delete", "user", id.String(), nil)
	}
	return n > 0, nil
}

func (s *Store) APIListProjects(ctx context.Context, q string, limit, offset int) ([]apigen.Project, int, error) {
	where := ""
	args := []any{}
	if strings.TrimSpace(q) != "" {
		where = "WHERE key LIKE ? OR name LIKE ?"
		qq := "%" + q + "%"
		args = append(args, qq, qq)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, key, name, created_at FROM projects `+where+` ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []apigen.Project
	for rows.Next() {
		var idStr, key, name, createdStr string
		if err := rows.Scan(&idStr, &key, &name, &createdStr); err != nil {
			return nil, 0, err
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, 0, err
		}
		t, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, apigen.Project{ID: id, Key: key, Name: name, CreatedAt: t})
	}
	return out, total, rows.Err()
}

func (s *Store) APICreateProject(ctx context.Context, in *apigen.ProjectCreate) (*apigen.Project, error) {
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO projects (id, key, name, created_at) VALUES (?, ?, ?, ?)`,
		id.String(), in.Key, in.Name, now.Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	_ = s.logActivity(ctx, "api", "create", "project", id.String(), map[string]any{"key": in.Key})
	return &apigen.Project{ID: id, Key: in.Key, Name: in.Name, CreatedAt: now}, nil
}

func (s *Store) APIGetProject(ctx context.Context, id uuid.UUID) (*apigen.Project, bool, error) {
	var idStr, key, name, createdStr string
	err := s.db.QueryRowContext(ctx, `SELECT id, key, name, created_at FROM projects WHERE id = ?`, id.String()).
		Scan(&idStr, &key, &name, &createdStr)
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
	return &apigen.Project{ID: id, Key: key, Name: name, CreatedAt: createdAt}, true, nil
}

func (s *Store) APIDeleteProject(ctx context.Context, id uuid.UUID) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id.String())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		_ = s.logActivity(ctx, "api", "delete", "project", id.String(), nil)
	}
	return n > 0, nil
}

func (s *Store) APIListTasks(ctx context.Context, q string, projectID apigen.OptUUID, status apigen.OptTaskStatus, limit, offset int) ([]apigen.Task, int, error) {
	whereParts := []string{}
	args := []any{}
	if strings.TrimSpace(q) != "" {
		whereParts = append(whereParts, "(title LIKE ?)")
		args = append(args, "%"+q+"%")
	}
	if v, ok := projectID.Get(); ok {
		whereParts = append(whereParts, "project_id = ?")
		args = append(args, v.String())
	}
	if v, ok := status.Get(); ok {
		whereParts = append(whereParts, "status = ?")
		args = append(args, string(v))
	}
	where := ""
	if len(whereParts) > 0 {
		where = "WHERE " + strings.Join(whereParts, " AND ")
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, project_id, title, status, created_at FROM tasks `+where+` ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []apigen.Task
	for rows.Next() {
		var idStr, projectIDStr, title, st, createdStr sql.NullString
		if err := rows.Scan(&idStr, &projectIDStr, &title, &st, &createdStr); err != nil {
			return nil, 0, err
		}
		id, err := uuid.Parse(idStr.String)
		if err != nil {
			return nil, 0, err
		}
		var proj apigen.OptNilUUID
		if projectIDStr.Valid && strings.TrimSpace(projectIDStr.String) != "" {
			pid, err := uuid.Parse(projectIDStr.String)
			if err != nil {
				return nil, 0, err
			}
			proj.SetTo(pid)
		}
		tm, err := time.Parse(time.RFC3339, createdStr.String)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, apigen.Task{
			ID:        id,
			ProjectId: proj,
			Title:     title.String,
			Status:    apigen.TaskStatus(st.String),
			CreatedAt: tm,
		})
	}
	return out, total, rows.Err()
}

func (s *Store) APICreateTask(ctx context.Context, in *apigen.TaskCreate) (*apigen.Task, error) {
	id := uuid.New()
	now := time.Now().UTC()
	status := "todo"
	if v, ok := in.Status.Get(); ok && v != "" {
		status = string(v)
	}
	var projectID any = nil
	if v, ok := in.ProjectId.Get(); ok {
		projectID = v.String()
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO tasks (id, project_id, title, status, created_at) VALUES (?, ?, ?, ?, ?)`,
		id.String(), projectID, in.Title, status, now.Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	_ = s.logActivity(ctx, "api", "create", "task", id.String(), map[string]any{"title": in.Title})

	var proj apigen.OptNilUUID
	if v, ok := in.ProjectId.Get(); ok {
		proj.SetTo(v)
	}
	return &apigen.Task{
		ID:        id,
		ProjectId: proj,
		Title:     in.Title,
		Status:    apigen.TaskStatus(status),
		CreatedAt: now,
	}, nil
}

func (s *Store) APIGetTask(ctx context.Context, id uuid.UUID) (*apigen.Task, bool, error) {
	var idStr string
	var projectIDStr sql.NullString
	var title, st, createdStr string
	err := s.db.QueryRowContext(ctx, `SELECT id, project_id, title, status, created_at FROM tasks WHERE id = ?`, id.String()).
		Scan(&idStr, &projectIDStr, &title, &st, &createdStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	tm, err := time.Parse(time.RFC3339, createdStr)
	if err != nil {
		return nil, false, err
	}
	var proj apigen.OptNilUUID
	if projectIDStr.Valid && strings.TrimSpace(projectIDStr.String) != "" {
		pid, err := uuid.Parse(projectIDStr.String)
		if err != nil {
			return nil, false, err
		}
		proj.SetTo(pid)
	}
	return &apigen.Task{ID: id, ProjectId: proj, Title: title, Status: apigen.TaskStatus(st), CreatedAt: tm}, true, nil
}

func (s *Store) APIDeleteTask(ctx context.Context, id uuid.UUID) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id.String())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		_ = s.logActivity(ctx, "api", "delete", "task", id.String(), nil)
	}
	return n > 0, nil
}

func (s *Store) APIListActivity(ctx context.Context, limit, offset int) ([]apigen.Activity, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM activity_log`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, actor, action, entity_type, entity_id, created_at, meta_json
		 FROM activity_log
		 ORDER BY created_at DESC
		 LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []apigen.Activity
	for rows.Next() {
		var idStr, actor, action, et, eid, createdStr, metaJSON string
		if err := rows.Scan(&idStr, &actor, &action, &et, &eid, &createdStr, &metaJSON); err != nil {
			return nil, 0, err
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, 0, err
		}
		tm, err := time.Parse(time.RFC3339, createdStr)
		if err != nil {
			return nil, 0, err
		}
		act := apigen.Activity{
			ID:         id,
			Actor:      actor,
			Action:     action,
			EntityType: et,
			EntityId:   eid,
			CreatedAt:  tm,
		}
		// meta is additionalProperties -> map in generated type is interface{}? keep empty (omit)
		_ = metaJSON
		out = append(out, act)
	}
	return out, total, rows.Err()
}

