package api

import (
	"context"

	"go-templ-htmx-admin/internal/store/sqlite"

	apigen "go-templ-htmx-admin/internal/api/gen"
)

type SQLiteHandler struct {
	store *sqlite.Store
}

func NewSQLiteHandler(store *sqlite.Store) *SQLiteHandler {
	return &SQLiteHandler{store: store}
}

func (h *SQLiteHandler) GetHealthz(ctx context.Context) (*apigen.Healthz, error) {
	_ = ctx
	return &apigen.Healthz{Ok: true}, nil
}

func (h *SQLiteHandler) ListUsers(ctx context.Context) (*apigen.UserList, error) {
	items, err := h.store.APIListUsers(ctx)
	if err != nil {
		return nil, err
	}
	return &apigen.UserList{Items: items}, nil
}

func (h *SQLiteHandler) CreateUser(ctx context.Context, req *apigen.UserCreate) (*apigen.User, error) {
	return h.store.APICreateUser(ctx, req)
}

func (h *SQLiteHandler) GetUser(ctx context.Context, params apigen.GetUserParams) (apigen.GetUserRes, error) {
	u, ok, err := h.store.APIGetUser(ctx, params.UserId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &apigen.GetUserNotFound{}, nil
	}
	return u, nil
}

func (h *SQLiteHandler) DeleteUser(ctx context.Context, params apigen.DeleteUserParams) (apigen.DeleteUserRes, error) {
	ok, err := h.store.APIDeleteUser(ctx, params.UserId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &apigen.DeleteUserNotFound{}, nil
	}
	return &apigen.DeleteUserNoContent{}, nil
}

