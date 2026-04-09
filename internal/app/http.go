package app

import (
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"go-templ-htmx-admin/internal/app/auth"
	"go-templ-htmx-admin/internal/app/views"
)

type Store interface {
	ListUsers(r *http.Request) ([]views.UserRow, error)
	CreateUser(r *http.Request, email, name string) (views.UserRow, error)
	DeleteUser(r *http.Request, id uuid.UUID) (bool, error)

	ListProjects(r *http.Request, q string) ([]views.ProjectRow, error)
	CreateProject(r *http.Request, key, name string) (views.ProjectRow, error)
	DeleteProject(r *http.Request, id uuid.UUID) (bool, error)

	ListTasks(r *http.Request, q string, status string) ([]views.TaskRow, error)
	CreateTask(r *http.Request, title, status string) (views.TaskRow, error)
	DeleteTask(r *http.Request, id uuid.UUID) (bool, error)

	ListActivity(r *http.Request, limit, offset int) ([]views.ActivityRow, error)
}

type Server struct {
	secret []byte
	store  Store
}

func NewServer(store Store, secret []byte) *Server {
	return &Server{store: store, secret: secret}
}

func (s *Server) RegisterRoutes(r chi.Router) {
	r.Get("/login", s.getLogin)
	r.Post("/login", s.postLogin)
	r.Post("/logout", s.postLogout)

	r.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler { return auth.RequireSession(s.secret, next) })
		r.Get("/admin", s.getDashboard)
		r.Get("/admin/users", s.getUsers)
		r.Post("/admin/users", s.postUsers)
		r.Delete("/admin/users/{id}", s.deleteUser)

		r.Get("/admin/projects", s.getProjects)
		r.Post("/admin/projects", s.postProjects)
		r.Delete("/admin/projects/{id}", s.deleteProject)

		r.Get("/admin/tasks", s.getTasks)
		r.Post("/admin/tasks", s.postTasks)
		r.Delete("/admin/tasks/{id}", s.deleteTask)

		r.Get("/admin/activity", s.getActivity)
	})
}

func (s *Server) getLogin(w http.ResponseWriter, r *http.Request) {
	views.LoginPage("").Render(r.Context(), w)
}

func (s *Server) postLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		views.LoginPage("フォームが不正です").Render(r.Context(), w)
		return
	}
	u := r.FormValue("username")
	p := r.FormValue("password")
	if u != env("ADMIN_USERNAME", "admin") || p != env("ADMIN_PASSWORD", "admin") {
		w.WriteHeader(http.StatusUnauthorized)
		views.LoginPage("ユーザー名またはパスワードが違います").Render(r.Context(), w)
		return
	}
	_ = auth.SetSession(w, s.secret, u, 12*time.Hour)
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (s *Server) postLogout(w http.ResponseWriter, r *http.Request) {
	auth.ClearSession(w)
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (s *Server) getDashboard(w http.ResponseWriter, r *http.Request) {
	views.DashboardPage().Render(r.Context(), w)
}

func (s *Server) getUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		views.UsersPage(nil, "取得に失敗しました").Render(r.Context(), w)
		return
	}
	views.UsersPage(users, "").Render(r.Context(), w)
}

func (s *Server) postUsers(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	email := r.FormValue("email")
	name := r.FormValue("name")
	if email == "" || name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	u, err := s.store.CreateUser(r, email, name)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// htmx: 行だけ返す（usersページのtbodyにappendされる）
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.UserTr(u).Render(r.Context(), w)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ok, err := s.store.DeleteUser(r, id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	// htmx: 対象行を空にして消す
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getProjects(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	items, err := s.store.ListProjects(r, q)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		views.ProjectsPage(nil, q, "取得に失敗しました").Render(r.Context(), w)
		return
	}
	views.ProjectsPage(items, q, "").Render(r.Context(), w)
}

func (s *Server) postProjects(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	key := r.FormValue("key")
	name := r.FormValue("name")
	if key == "" || name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	p, err := s.store.CreateProject(r, key, name)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ProjectTr(p).Render(r.Context(), w)
}

func (s *Server) deleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ok, err := s.store.DeleteProject(r, id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	status := r.URL.Query().Get("status")
	items, err := s.store.ListTasks(r, q, status)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		views.TasksPage(nil, q, status, "取得に失敗しました").Render(r.Context(), w)
		return
	}
	views.TasksPage(items, q, status, "").Render(r.Context(), w)
}

func (s *Server) postTasks(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	title := r.FormValue("title")
	status := r.FormValue("status")
	if title == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if status == "" {
		status = "todo"
	}
	t, err := s.store.CreateTask(r, title, status)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.TaskTr(t).Render(r.Context(), w)
}

func (s *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ok, err := s.store.DeleteTask(r, id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getActivity(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListActivity(r, 50, 0)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		views.ActivityPage(nil, "取得に失敗しました").Render(r.Context(), w)
		return
	}
	views.ActivityPage(items, "").Render(r.Context(), w)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

