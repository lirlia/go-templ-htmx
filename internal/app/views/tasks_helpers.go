package views

// TaskStatusBadgeClass は Bootstrap badge 用クラス（tasks.templ から利用）。
func TaskStatusBadgeClass(st string) string {
	base := "badge"
	switch st {
	case "todo":
		return base + " text-bg-secondary"
	case "doing":
		return base + " text-bg-warning"
	case "done":
		return base + " text-bg-success"
	case "archived":
		return base + " text-bg-dark"
	default:
		return base + " text-bg-secondary"
	}
}
