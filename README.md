REST API для управления подписками пользователей, реализованный на Go с использованием Clean Architecture.

## Особенности

- 🏗️ **Clean Architecture** - четкое разделение слоев (domain, service, repository, transport)
- 🚀 **High Performance** - использование Gin framework и оптимизированных SQL запросов
- 📊 **PostgreSQL** - надежная база данных с индексами для быстрых запросов
- 🔄 **Database Migrations** - автоматические миграции с golang-migrate
- 📝 **Structured Logging** - структурированные логи с zerolog
- 🔧 **Configuration Management** - гибкая конфигурация через YAML и env переменные
- 📚 **Swagger Documentation** - автогенерируемая API документация
- 🐳 **Docker Support** - готовая контейнеризация с docker-compose
- ✅ **Input Validation** - валидация входных данных
- 🛡️ **Error Handling** - централизованная обработка ошибок
- 🔄 **Graceful Shutdown** - корректное завершение работы сервиса

## Быстрый старт

### Требования

- Go 1.21+
- PostgreSQL 12+
- Docker & Docker Compose (опционально)

### Установка

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd subscriptions-service
```

2. Установите зависимости:
```bash
go mod download
```

3. Настройте переменные окружения:
```bash
cp configs/.env.example .env
# Отредактируйте .env файл
```

4. Запустите через Docker Compose (рекомендуется):
```bash
make dev-start
```

Или запустите локально:
```bash
# Запустите PostgreSQL
# Выполните миграции
make migrate-up
# Запустите сервис
make run
```

## API Endpoints

### Подписки

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Получить список подписок
- `GET /api/v1/subscriptions/{id}` - Получить подписку по ID
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку
- `GET /api/v1/subscriptions/summary` - Получить сумму за период

### Служебные

- `GET /health` - Проверка здоровья сервиса
- `GET /swagger/*` - Swagger документация

## Примеры использования

### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Получение суммы за период

```bash
curl "http://localhost:8080/api/v1/subscriptions/summary?start=07-2025&end=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

## Конфигурация

Сервис поддерживает конфигурацию через:
- YAML файл (`configs/config.yaml`)
- Переменные окружения (приоритет выше)

### Основные настройки

```yaml
environment: development  # development | production
http:
  port: "8080"
  read_timeout: "10s"
  write_timeout: "10s"
  idle_timeout: "120s"
database:
  host: "localhost"
  port: "5432"
  user: "subscriptions_user" 
  password: "subscriptions_pass"
  name: "subscriptions"
  ssl_mode: "disable"
logger:
  level: "info"  # debug | info | warn | error
```

## Разработка

### Полезные команды

```bash
# Установка инструментов разработки
make dev-setup

# Запуск тестов
make test
make test-coverage

# Генерация Swagger документации
make swagger

# Линтинг и форматирование
make lint
make fmt

# Docker
make docker-build
make docker-run
make docker-stop
```

### Архитектура

```
cmd/app/           # Точка входа приложения
internal/
├── domain/        # Бизнес-сущности и правила
├── service/       # Бизнес-логика
├── repository/    # Слой доступа к данным
├── transport/     # HTTP handlers и middleware
└── pkg/          # Общие пакеты (logger, database, etc.)
```

### Добавление нового функционала

1. Определите доменную модель в `internal/domain/`
2. Создайте интерфейс репозитория в `internal/repository/interfaces.go`
3. Реализуйте репозиторий в `internal/repository/postgres/`
4. Создайте сервис в `internal/service/`
5. Добавьте HTTP handlers в `internal/transport/http/v1/`
6. Зарегистрируйте роуты в `internal/transport/http/router.go`

## Лицензия

MIT License
```

Это полная реализация REST-сервиса для подписок с соблюдением всех требований техзадания и лучших практик Go разработки. Сервис включает:

1. ✅ CRUDL операции для подписок
2. ✅ Расчет суммарной стоимости за период с фильтрацией
3. ✅ PostgreSQL с миграциями  
4. ✅ Структурированные логи
5. ✅ Конфигурация через .env/.yaml
6. ✅ Swagger документация
7. ✅ Docker Compose для запуска

Архитектура следует принципам Clean Architecture с четким разделением на слои, что обеспечивает maintainability и тестируемость кода.