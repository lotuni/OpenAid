.DEFAULT_GOAL := help

COMPOSE_FILE := backend/compose.yaml
FRONTEND_DIR := frontend
API_URL      := http://127.0.0.1:8080

.PHONY: help up up-backend up-frontend up-mock demo down clean

help: ## 使えるコマンドを表示
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

up: ## バックエンドとフロントエンドを起動（デモデータ投入も実行）
	@$(MAKE) up-backend
	@$(MAKE) demo
	@$(MAKE) up-frontend

up-backend: ## PostgreSQL と API を起動し、疎通確認まで待機
	docker compose -f $(COMPOSE_FILE) up --build -d
	@./scripts/demo.sh wait-api "$(API_URL)"

demo: ## デモの洪水を登録
	@./scripts/demo.sh replay-flood "$(API_URL)"

up-frontend: ## フロントエンドを起動（必要に応じて npm ci を実行）
	@./scripts/demo.sh start-frontend "$(FRONTEND_DIR)"

up-mock: ## バックエンドなしでモック画面を起動
	@./scripts/demo.sh start-frontend "$(FRONTEND_DIR)" mock

down: ## コンテナを停止
	docker compose -f $(COMPOSE_FILE) down

clean: ## コンテナとボリューム（DBデータ）を削除
	docker compose -f $(COMPOSE_FILE) down -v