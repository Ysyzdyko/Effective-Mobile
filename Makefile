.PHONY: help build run test clean migrate docker-up docker-down swagger

# Переменные
APP_NAME=subscriptions
MAIN_PATH=cmd/app/main.go
DOCKER_COMPOSE=docker-compose -f deployments/docker-compose.yml

help: ## Показать помощь
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Собрать приложение
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

run: ## Запустить приложение
	go run $(MAIN_PATH)

test: ## Запустить тесты
	go test -v -cover ./...

test-coverage: ## Запустить тесты с покрытием
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: ## Очистить бинарные файлы и кэш
	rm -rf bin/
	go clean -cache

deps: ## Установить зависимости
	go mod download
	go mod tidy

migrate-up: ## Применить миграции
	@bash scripts/migrate.sh

migrate-down: ## Откатить миграции
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down

docker-build: ## Собрать Docker образ
	docker build -f deployments/Dockerfile -t $(APP_NAME):latest .

docker-up: ## Запустить приложение в Docker
	$(DOCKER_COMPOSE) up -d

docker-down: ## Остановить Docker контейнеры
	$(DOCKER_COMPOSE) down

docker-logs: ## Показать логи Docker
	$(DOCKER_COMPOSE) logs -f

swagger: ## Генерировать Swagger документацию
	swag init -g $(MAIN_PATH) -o docs

lint: ## Запустить линтер
	golangci-lint run ./...

fmt: ## Форматировать код
	go fmt ./...
	goimports -w .

.DEFAULT_GOAL := help