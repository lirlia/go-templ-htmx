package routes

import "github.com/google/uuid"

// HTML routes (templ + htmx)

func Login() string  { return "/login" }
func Logout() string { return "/logout" }

func AdminDashboard() string { return "/admin" }

func AdminUsers() string { return "/admin/users" }
func AdminUser(id uuid.UUID) string {
	return "/admin/users/" + id.String()
}

// AdminUserID は行IDが文字列のとき（一覧の UserRow.ID など）。
func AdminUserID(id string) string { return "/admin/users/" + id }

func AdminProjects() string { return "/admin/projects" }
func AdminProject(id uuid.UUID) string {
	return "/admin/projects/" + id.String()
}

func AdminProjectID(id string) string { return "/admin/projects/" + id }

func AdminTasks() string { return "/admin/tasks" }
func AdminTask(id uuid.UUID) string {
	return "/admin/tasks/" + id.String()
}

func AdminTaskID(id string) string { return "/admin/tasks/" + id }

func AdminActivity() string { return "/admin/activity" }

