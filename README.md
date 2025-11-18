# Next.js 16 + Go JWT Authentication System

Next.js 16フロントエンドとGo言語バックエンドを使用したJWT認証システム。

## 技術スタック

### フロントエンド
- Next.js 16.0.3 (App Router)
- React 19.2.0
- React Hook Form 7.66.1
- Zod 4.1.12
- Tailwind CSS 4
- TypeScript 5

### バックエンド
- Go 1.23
- Gin (HTTPルーター)
- golang-jwt/jwt/v5 (JWT認証)
- pgx/v5 (PostgreSQLドライバ)
- bcrypt (パスワードハッシュ化)

### データベース
- PostgreSQL 18 (Dockerコンテナ)

## 環境変数の管理

**重要**: このプロジェクトでは、すべての環境変数を**プロジェクトルート**の `.env` ファイルで一元管理します。

```
next16-go/
├── .env          # ← すべての環境変数をここで管理
├── .env.example  # ← テンプレート
├── frontend/     # ← .env.local は使用しない
└── backend/      # ← .env は使用しない
```

### セットアップ

1. `.env.example` をコピーして `.env` を作成：
```bash
cp .env.example .env
```

2. `.env` ファイルを編集して適切な値を設定

## クイックスタート（Makefileを使用）

```bash
# 1. 初回セットアップ（依存関係インストール、.env作成）
make setup

# 2. .envファイルを編集して環境変数を設定
vim .env

# 3. PostgreSQL起動
make db-up

# 4. マイグレーション実行
make migrate-up

# 5. 開発サーバー起動（フロントエンド + バックエンド）
make dev
```

利用可能なコマンド一覧は `make help` で確認できます。

## 開発環境のセットアップ（手動）

### 1. 依存関係のインストール

```bash
# フロントエンド
cd frontend
npm install

# バックエンド（Goモジュール）
cd ../backend
go mod download
```

### 2. データベースの起動

```bash
# プロジェクトルートで実行
docker-compose up -d postgres
```

### 3. データベースマイグレーション

```bash
cd backend
migrate -path migrations -database "postgresql://authuser:securepassword123@localhost:5433/authdb?sslmode=disable" up
```

### 4. 開発サーバーの起動

```bash
# バックエンド（別ターミナル）
cd backend
go run cmd/api/main.go

# フロントエンド（別ターミナル）
cd frontend
npm run dev
```

## Makefileコマンド一覧

| コマンド | 説明 |
|---------|------|
| `make setup` | 初回セットアップ（依存関係インストール、.env作成） |
| `make dev` | 開発サーバー起動（フロントエンド + バックエンド） |
| `make up` | Docker環境起動（PostgreSQL + バックエンド） |
| `make down` | Docker環境停止 |
| `make db-up` | PostgreSQLのみ起動 |
| `make migrate-up` | マイグレーション実行 |
| `make migrate-down` | マイグレーションロールバック |
| `make migrate-create NAME=xxx` | 新規マイグレーション作成 |
| `make build` | バックエンドビルド |
| `make test` | 全テスト実行 |
| `make clean` | ビルド成果物削除 |
| `make logs` | Dockerログ表示 |
| `make health` | バックエンドヘルスチェック |

詳細は `make help` を実行してください。

## プロジェクト構造

```
next16-go/
├── backend/
│   ├── cmd/api/              # エントリーポイント
│   ├── internal/
│   │   ├── config/          # 環境変数設定
│   │   ├── database/        # DB接続
│   │   ├── domain/          # ドメインモデル
│   │   ├── handler/         # HTTPハンドラー
│   │   ├── middleware/      # ミドルウェア
│   │   ├── repository/      # データアクセス層
│   │   └── service/         # ビジネスロジック
│   ├── migrations/          # DBマイグレーション
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── app/
│   │   ├── (auth)/         # 認証ページ
│   │   ├── (protected)/    # 保護されたページ
│   │   ├── actions/        # Server Actions
│   │   ├── lib/            # ユーティリティ
│   │   └── middleware.ts   # ルート保護
│   └── package.json
├── docs/                    # プロジェクトドキュメント
├── docker-compose.yml
└── .env                     # 環境変数（Git管理外）
```

## 実装済み機能

### 認証機能
- ✅ ユーザー登録（メール、パスワード、名前）
- ✅ ログイン
- ✅ ログアウト
- ✅ トークンリフレッシュ
- ✅ JWT認証（アクセストークン + リフレッシュトークン）
- ✅ HTTP-Only Cookieによるトークン管理

### セキュリティ
- ✅ bcryptパスワードハッシュ化
- ✅ JWT署名検証（HMAC-SHA256）
- ✅ CORS設定
- ✅ SQLインジェクション対策
- ✅ XSS対策

## API エンドポイント

### 認証
- `POST /api/v1/auth/signup` - ユーザー登録
- `POST /api/v1/auth/login` - ログイン
- `POST /api/v1/auth/refresh` - トークンリフレッシュ
- `POST /api/v1/auth/logout` - ログアウト

### ユーザー（要認証）
- `GET /api/v1/users/me` - 現在のユーザー情報取得
- `PATCH /api/v1/users/me` - ユーザー情報更新

### ヘルスチェック
- `GET /health` - サーバー状態確認

## ドキュメント

詳細なドキュメントは `docs/` ディレクトリを参照してください：

- `01_requirements.md` - 要件定義書
- `02_architecture.md` - アーキテクチャ設計書
- `03_implementation_tasks.md` - 実装タスク一覧
- `04_tech_stack_references.md` - 技術スタックリファレンス
- `05_api_specification.md` - API仕様書

## トラブルシューティング

### ポート競合エラー
PostgreSQLのデフォルトポート（5432）が使用中の場合：
```bash
# .envファイルでポートを変更
POSTGRES_PORT=5433
```

### マイグレーションエラー
```bash
# マイグレーションをリセット
make migrate-down
make migrate-up
```

### Dockerコンテナが起動しない
```bash
# コンテナとボリュームを完全削除して再起動
make clean-all
make setup
make db-up
make migrate-up
```

## ライセンス

MIT
