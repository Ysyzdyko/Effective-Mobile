.PHONY: help build run test clean migrate docker-up docker-down swagger

APP_NAME=subscriptions
MAIN_PATH=cmd/app/main.go
DOCKER_COMPOSE=docker-compose -f deployments/docker-compose.yml

help: 
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: 
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

run: 
	go run $(MAIN_PATH)

test: 
	go test -v -cover ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: 
	rm -rf bin/
	go clean -cache

deps: 
	go mod download
	go mod tidy

migrate-up:
	@bash scripts/migrate.sh

migrate-down:
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down

docker-build: 
	docker build -f deployments/Dockerfile -t $(APP_NAME):latest .

docker-up:
	$(DOCKER_COMPOSE) up -d

docker-down: 
	$(DOCKER_COMPOSE) down

docker-logs:
	$(DOCKER_COMPOSE) logs -f

swagger: 
	swag init -g $(MAIN_PATH) -o docs

lint: 
	golangci-lint run ./...

fmt: 
	go fmt ./...
	goimports -w .

.DEFAULT_GOAL := help