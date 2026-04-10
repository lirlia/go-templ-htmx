package views

import "time"

// 一覧行（DB→画面）。templ から参照するため views パッケージに置く。

type UserRow struct {
	ID        string
	Email     string
	Name      string
	CreatedAt time.Time
}

type ProjectRow struct {
	ID        string
	Key       string
	Name      string
	CreatedAt time.Time
}

type TaskRow struct {
	ID        string
	ProjectID string
	Title     string
	Status    string
	CreatedAt time.Time
}

type ActivityRow struct {
	ID        string
	Actor     string
	Action    string
	Entity    string
	EntityID  string
	CreatedAt time.Time
}
