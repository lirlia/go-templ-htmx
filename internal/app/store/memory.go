package store

import (
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"

	"go-templ-htmx-admin/internal/app/views"
)

type Memory struct {
	mu    sync.RWMutex
	users map[uuid.UUID]views.UserRow
}

func NewMemory() *Memory {
	return &Memory{users: map[uuid.UUID]views.UserRow{}}
}

func (m *Memory) ListUsers(r *http.Request) ([]views.UserRow, error) {
	_ = r
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]views.UserRow, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u)
	}
	return out, nil
}

func (m *Memory) CreateUser(r *http.Request, email, name string) (views.UserRow, error) {
	_ = r
	id := uuid.New()
	u := views.UserRow{
		ID:        id.String(),
		Email:     email,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	m.mu.Lock()
	m.users[id] = u
	m.mu.Unlock()
	return u, nil
}

func (m *Memory) DeleteUser(r *http.Request, id uuid.UUID) (bool, error) {
	_ = r
	m.mu.Lock()
	_, ok := m.users[id]
	if ok {
		delete(m.users, id)
	}
	m.mu.Unlock()
	return ok, nil
}

