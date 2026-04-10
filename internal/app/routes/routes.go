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

func AdminProjects() string { return "/admin/projects" }
func AdminProject(id uuid.UUID) string {
	return "/admin/projects/" + id.String()
}

func AdminTasks() string { return "/admin/tasks" }
func AdminTask(id uuid.UUID) string {
	return "/admin/tasks/" + id.String()
}

func AdminActivity() string { return "/admin/activity" }

