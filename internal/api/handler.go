package api

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	apigen "go-templ-htmx-admin/internal/api/gen"
)

type InMemoryHandler struct {
	mu    sync.RWMutex
	users map[uuid.UUID]apigen.User
}

func NewInMemoryHandler() *InMemoryHandler {
	return &InMemoryHandler{
		users: map[uuid.UUID]apigen.User{},
	}
}

func (h *InMemoryHandler) GetHealthz(ctx context.Context) (*apigen.Healthz, error) {
	_ = ctx
	return &apigen.Healthz{Ok: true}, nil
}

func (h *InMemoryHandler) ListUsers(ctx context.Context) (*apigen.UserList, error) {
	_ = ctx
	h.mu.RLock()
	defer h.mu.RUnlock()

	items := make([]apigen.User, 0, len(h.users))
	for _, u := range h.users {
		items = append(items, u)
	}
	return &apigen.UserList{Items: items}, nil
}

func (h *InMemoryHandler) CreateUser(ctx context.Context, req *apigen.UserCreate) (*apigen.User, error) {
	_ = ctx
	id := uuid.New()
	u := apigen.User{
		ID:        id,
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now().UTC(),
	}

	h.mu.Lock()
	h.users[id] = u
	h.mu.Unlock()

	return &u, nil
}

func (h *InMemoryHandler) GetUser(ctx context.Context, params apigen.GetUserParams) (apigen.GetUserRes, error) {
	_ = ctx
	h.mu.RLock()
	u, ok := h.users[params.UserId]
	h.mu.RUnlock()
	if !ok {
		return &apigen.GetUserNotFound{}, nil
	}
	return &u, nil
}

func (h *InMemoryHandler) DeleteUser(ctx context.Context, params apigen.DeleteUserParams) (apigen.DeleteUserRes, error) {
	_ = ctx
	h.mu.Lock()
	_, ok := h.users[params.UserId]
	if ok {
		delete(h.users, params.UserId)
	}
	h.mu.Unlock()

	if !ok {
		return &apigen.DeleteUserNotFound{}, nil
	}
	return &apigen.DeleteUserNoContent{}, nil
}

