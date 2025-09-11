#!/bin/bash

# Скрипт для запуска миграций

DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-subscriptions}
DB_PASSWORD=${DB_PASSWORD:-secret}
DB_NAME=${DB_NAME:-subscriptions_db}
DB_SSLMODE=${DB_SSLMODE:-disable}

DATABASE_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"

# Проверка наличия migrate
if ! command -v migrate &> /dev/null; then
    echo "migrate не найден. Установите его с помощью:"
    echo "go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    exit 1
fi

# Выполнение миграций
echo "Применение миграций..."
migrate -path ./migrations -database "${DATABASE_URL}" up

if [ $? -eq 0 ]; then
    echo "Миграции успешно применены"
else
    echo "Ошибка при применении миграций"
    exit 1
fi