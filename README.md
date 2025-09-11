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


Запустите через Docker Compose (рекомендуется):
docker compose -f deployments/docker-compose.yml up --build

swagger - http://localhost:8080/swagger/index.html#/subscriptions/post_subscriptions


## API Endpoints

### Подписки

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Получить список подписок
- `GET /api/v1/subscriptions/{id}` - Получить подписку по ID
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку
- `GET /api/v1/subscriptions/summary` - Получить сумму за период

### Служебные

- `GET /health` - Проверка здоровья 



### Примеры запроса 
Пимер тела запроса для создания 

{
  "end_date": "12-2024",
  "price": 40000,
  "service_name": "Yandex Plus+6",
  "start_date": "01-2024",
  "user_id": "60601fee-2bf1-4721-ae7f-7636e79a0cba"
}

Пример Endpoint summary 
- 


### Добавление нового функционала

1. Определите доменную модель в `internal/domain/`
2. Создайте интерфейс репозитория в `internal/repository/interfaces.go`
3. Реализуйте репозиторий в `internal/repository/postgres/`
4. Создайте сервис в `internal/service/`
5. Добавьте HTTP handlers в `internal/transport/http/v1/`
6. Зарегистрируйте роуты в `internal/transport/http/router.go`


Это полная реализация REST-сервиса для подписок с соблюдением всех требований техзадания и лучших практик Go разработки. Сервис включает:

1. ✅ CRUDL операции для подписок
2. ✅ Расчет суммарной стоимости за период с фильтрацией
3. ✅ PostgreSQL с миграциями  
4. ✅ Структурированные логи
5. ✅ Конфигурация через .env/.yaml
6. ✅ Swagger документация
7. ✅ Docker Compose для запуска

Архитектура следует принципам Clean Architecture с четким разделением на слои, что обеспечивает maintainability и тестируемость кода.