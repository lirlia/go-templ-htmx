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

func (h *SQLiteHandler) ListUsers(ctx context.Context, params apigen.ListUsersParams) (*apigen.UserList, error) {
	limit := params.Limit.Or(50)
	offset := params.Offset.Or(0)
	q := params.Q.Or("")

	items, total, err := h.store.APIListUsers(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	return &apigen.UserList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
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

func (h *SQLiteHandler) ListProjects(ctx context.Context, params apigen.ListProjectsParams) (*apigen.ProjectList, error) {
	limit := params.Limit.Or(50)
	offset := params.Offset.Or(0)
	q := params.Q.Or("")

	items, total, err := h.store.APIListProjects(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	return &apigen.ProjectList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

func (h *SQLiteHandler) CreateProject(ctx context.Context, req *apigen.ProjectCreate) (*apigen.Project, error) {
	return h.store.APICreateProject(ctx, req)
}

func (h *SQLiteHandler) GetProject(ctx context.Context, params apigen.GetProjectParams) (apigen.GetProjectRes, error) {
	p, ok, err := h.store.APIGetProject(ctx, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &apigen.GetProjectNotFound{}, nil
	}
	return p, nil
}

func (h *SQLiteHandler) DeleteProject(ctx context.Context, params apigen.DeleteProjectParams) (apigen.DeleteProjectRes, error) {
	ok, err := h.store.APIDeleteProject(ctx, params.ProjectId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &apigen.DeleteProjectNotFound{}, nil
	}
	return &apigen.DeleteProjectNoContent{}, nil
}

func (h *SQLiteHandler) ListTasks(ctx context.Context, params apigen.ListTasksParams) (*apigen.TaskList, error) {
	limit := params.Limit.Or(50)
	offset := params.Offset.Or(0)
	q := params.Q.Or("")

	items, total, err := h.store.APIListTasks(ctx, q, params.ProjectId, params.Status, limit, offset)
	if err != nil {
		return nil, err
	}
	return &apigen.TaskList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

func (h *SQLiteHandler) CreateTask(ctx context.Context, req *apigen.TaskCreate) (*apigen.Task, error) {
	return h.store.APICreateTask(ctx, req)
}

func (h *SQLiteHandler) GetTask(ctx context.Context, params apigen.GetTaskParams) (apigen.GetTaskRes, error) {
	t, ok, err := h.store.APIGetTask(ctx, params.TaskId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &apigen.GetTaskNotFound{}, nil
	}
	return t, nil
}

func (h *SQLiteHandler) DeleteTask(ctx context.Context, params apigen.DeleteTaskParams) (apigen.DeleteTaskRes, error) {
	ok, err := h.store.APIDeleteTask(ctx, params.TaskId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &apigen.DeleteTaskNotFound{}, nil
	}
	return &apigen.DeleteTaskNoContent{}, nil
}

func (h *SQLiteHandler) ListActivity(ctx context.Context, params apigen.ListActivityParams) (*apigen.ActivityList, error) {
	limit := params.Limit.Or(50)
	offset := params.Offset.Or(0)
	items, total, err := h.store.APIListActivity(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	return &apigen.ActivityList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

