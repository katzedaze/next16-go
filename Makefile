.PHONY: help setup dev up down clean logs migrate-up migrate-down migrate-create test build install-tools

# デフォルトターゲット
help:
	@echo "Next.js 16 + Go JWT認証システム - Makeコマンド一覧"
	@echo ""
	@echo "セットアップ:"
	@echo "  make setup          - 初回セットアップ（環境変数、依存関係インストール）"
	@echo "  make install-tools  - 開発ツールのインストール（migrate等）"
	@echo ""
	@echo "開発:"
	@echo "  make dev            - 開発サーバー起動（フロントエンド + バックエンド）"
	@echo "  make dev-frontend   - フロントエンドのみ起動"
	@echo "  make dev-backend    - バックエンドのみ起動"
	@echo ""
	@echo "Docker:"
	@echo "  make up             - Docker環境起動（PostgreSQL + バックエンド）"
	@echo "  make down           - Docker環境停止"
	@echo "  make logs           - Dockerログ表示"
	@echo "  make logs-backend   - バックエンドログのみ表示"
	@echo "  make logs-postgres  - PostgreSQLログのみ表示"
	@echo ""
	@echo "データベース:"
	@echo "  make db-up          - PostgreSQLのみ起動"
	@echo "  make migrate-up     - マイグレーション実行"
	@echo "  make migrate-down   - マイグレーションロールバック"
	@echo "  make migrate-create - 新規マイグレーション作成 (NAME=xxx)"
	@echo "  make db-shell       - PostgreSQL接続"
	@echo ""
	@echo "ビルド:"
	@echo "  make build          - バックエンドビルド"
	@echo "  make build-docker   - Dockerイメージビルド"
	@echo ""
	@echo "テスト:"
	@echo "  make test           - 全テスト実行"
	@echo "  make test-backend   - バックエンドテストのみ"
	@echo "  make test-frontend  - フロントエンドテストのみ"
	@echo ""
	@echo "クリーンアップ:"
	@echo "  make clean          - ビルド成果物削除"
	@echo "  make clean-all      - すべて削除（Docker含む）"

# 環境変数読み込み
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# 初回セットアップ
setup:
	@echo "==> 初回セットアップを開始します..."
	@if [ ! -f .env ]; then \
		echo "==> .envファイルを作成します..."; \
		cp .env.example .env; \
		echo "⚠️  .envファイルを編集して環境変数を設定してください"; \
	else \
		echo "✓ .envファイルは既に存在します"; \
	fi
	@echo "==> フロントエンド依存関係をインストール..."
	cd frontend && npm install
	@echo "==> バックエンド依存関係をインストール..."
	cd backend && go mod download
	@echo ""
	@echo "✓ セットアップ完了"
	@echo ""
	@echo "次のステップ:"
	@echo "1. .envファイルを編集して環境変数を設定"
	@echo "2. make db-up でPostgreSQLを起動"
	@echo "3. make migrate-up でマイグレーション実行"
	@echo "4. make dev で開発サーバー起動"

# 開発ツールインストール
install-tools:
	@echo "==> golang-migrateをインストール..."
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "✓ 開発ツールのインストール完了"

# 開発サーバー起動
dev:
	@echo "==> 開発サーバーを起動します..."
	@make -j2 dev-backend dev-frontend

dev-frontend:
	@echo "==> フロントエンド開発サーバー起動（http://localhost:3000）"
	cd frontend && npm run dev

dev-backend:
	@echo "==> バックエンド開発サーバー起動（http://localhost:8080）"
	cd backend && go run cmd/api/main.go

# Docker操作
up:
	@echo "==> Docker環境を起動します..."
	docker-compose up -d
	@echo "✓ Docker環境が起動しました"
	@make logs

down:
	@echo "==> Docker環境を停止します..."
	docker-compose down
	@echo "✓ Docker環境が停止しました"

logs:
	docker-compose logs -f

logs-backend:
	docker-compose logs -f backend

logs-postgres:
	docker-compose logs -f postgres

# データベース操作
db-up:
	@echo "==> PostgreSQLを起動します..."
	docker-compose up -d postgres
	@echo "==> PostgreSQLの起動を待機中..."
	@sleep 3
	@echo "✓ PostgreSQL起動完了"

db-shell:
	docker-compose exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

# マイグレーション
MIGRATE_CMD = migrate -path backend/migrations -database "postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable"

migrate-up:
	@echo "==> マイグレーションを実行します..."
	$(MIGRATE_CMD) up
	@echo "✓ マイグレーション完了"

migrate-down:
	@echo "==> マイグレーションをロールバックします..."
	$(MIGRATE_CMD) down 1
	@echo "✓ ロールバック完了"

migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "エラー: NAME変数を指定してください"; \
		echo "例: make migrate-create NAME=add_users_table"; \
		exit 1; \
	fi
	@echo "==> マイグレーションファイルを作成します: $(NAME)"
	migrate create -ext sql -dir backend/migrations -seq $(NAME)

# ビルド
build:
	@echo "==> バックエンドをビルドします..."
	cd backend && go build -o ../bin/api cmd/api/main.go
	@echo "✓ ビルド完了: bin/api"

build-docker:
	@echo "==> Dockerイメージをビルドします..."
	docker-compose build
	@echo "✓ Dockerイメージビルド完了"

# テスト
test:
	@make test-backend
	@make test-frontend

test-backend:
	@echo "==> バックエンドテストを実行..."
	cd backend && go test -v ./...

test-frontend:
	@echo "==> フロントエンドテストを実行..."
	cd frontend && npm test

# クリーンアップ
clean:
	@echo "==> ビルド成果物を削除..."
	rm -rf bin/
	rm -rf backend/tmp/
	rm -rf frontend/.next/
	rm -rf frontend/out/
	@echo "✓ クリーンアップ完了"

clean-all: clean
	@echo "==> Docker環境も含めてすべて削除..."
	docker-compose down -v
	rm -rf frontend/node_modules/
	@echo "✓ 完全クリーンアップ完了"

# バックエンド開発用のホットリロード（Air使用）
dev-hot:
	@echo "==> バックエンドホットリロード起動（Airが必要）"
	@if ! command -v air > /dev/null; then \
		echo "Airがインストールされていません。インストールしますか？ (go install github.com/air-verse/air@latest)"; \
		exit 1; \
	fi
	cd backend && air

# ヘルスチェック
health:
	@echo "==> バックエンドヘルスチェック..."
	@curl -s http://localhost:8080/health | jq . || echo "バックエンドが起動していません"

# 依存関係更新
update-deps:
	@echo "==> フロントエンド依存関係更新..."
	cd frontend && npm update
	@echo "==> バックエンド依存関係更新..."
	cd backend && go get -u ./... && go mod tidy
	@echo "✓ 依存関係更新完了"
