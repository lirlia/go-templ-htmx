# go-templ-htmx-admin

go + templ のMPAに、htmxで部分更新を足した「フロントエンド専任なし」前提の管理ツールサンプルです。

## できること（最小セット）

- ログイン（cookieセッション / 単一管理者）
- ダッシュボード
- Users の簡易CRUD（MPA + htmx）
- JSON API（`/api`）は OpenAPI で定義し、生成コードを土台に実装
- UIは Bootstrap（CDN）でシンプルに構築（JSは htmx のみ）

## 依存

- Go（1.26+ 推奨）

## セットアップ

```bash
make tools
make gen
make run
```

起動後は `http://localhost:8080`。

## 設定（環境変数）

- `ADMIN_USERNAME`（default: `admin`）
- `ADMIN_PASSWORD`（default: `admin`）
- `APP_SECRET`（default: `dev-secret-change-me`）
- `DATABASE_URL`（default: `file:app.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)`）

## ディレクトリ

- `cmd/server`: エントリポイント
- `internal/api`: OpenAPI 生成コード + 実装
- `internal/app`: HTML ルート（templ/htmx）
- `internal/store`: DBアクセス（SQLite）
- `api/openapi.yaml`: OpenAPI Schema
- `internal/app/views`: templ UI

