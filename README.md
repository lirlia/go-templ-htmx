# go-templ-htmx-admin

go + templ のMPAに、htmxで部分更新を足した「フロントエンド専任なし」前提の管理ツールサンプルです。

## できること（最小セット）

- ログイン（cookieセッション / 単一管理者）
- ダッシュボード
- Users / Projects / Tasks の簡易CRUD（MPA + htmx）
- Activity（監査ログ）表示
- UIは Bootstrap（CDN）でシンプルに構築（JSは htmx のみ）

## 依存

- Go（1.26+ 推奨）

## セットアップ

```bash
make tools
make templ
make run
```

起動後は `http://localhost:8080`。

## 画面

- `http://localhost:8080/login`
- `http://localhost:8080/admin`
- `http://localhost:8080/admin/users`
- `http://localhost:8080/admin/projects`
- `http://localhost:8080/admin/tasks`
- `http://localhost:8080/admin/activity`

## 設定（環境変数）

- `ADMIN_USERNAME`（default: `admin`）
- `ADMIN_PASSWORD`（default: `admin`）
- `APP_SECRET`（default: `dev-secret-change-me`）
- `DATABASE_URL`（default: `file:app.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)`）

## ディレクトリ

- `cmd/server`: エントリポイント
- `internal/app`: HTML ルート（templ/htmx）
- `internal/store`: DBアクセス（SQLite）
- `internal/app/views`: templ UI

