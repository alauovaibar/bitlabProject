# Bitlab Project - Auth Service

Реализация учебных задач:
- **LT01**: Создание Go-проекта с Docker и миграциями
- **LT02**: Создание сущностей и репозиториев с миграциями
- **LT03**: Создание DTO и сервисов для сущностей
- **LT04**: Обработка ошибок с кодами 404 и 500 в Gin
- **LT05**: Логирование с logrus: уровни и детали действий
- **LT06**: Реализация Swagger для описания всех эндпоинтов
- **LT07**: Unit-тестирование сервисов и хендлеров с Testify и Mockery

---

## Архитектура проекта

```text
bitlabProject/
├── docs/                                     # LT06: Сгенерированная Swagger-документация (OpenAPI)
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── migrations/                               # LT01, LT02: SQL-миграции
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_sessions_table.up.sql
│   └── 000002_create_sessions_table.down.sql
├── internal/
│   ├── logger/                               # LT05: Конфигурация Logrus (уровни и формат)
│   │   └── logger.go
│   ├── model/                                # LT02: Сущности (User, Session)
│   │   ├── user.go
│   │   └── session.go
│   ├── repository/                           # LT02: Репозитории PostgreSQL + Redis + мигратор
│   │   ├── user_repository.go
│   │   ├── session_repository.go
│   │   └── migrator.go
│   ├── dto/                                  # LT03: DTO запросов и ответов с примерами для Swagger
│   │   └── auth_dto.go
│   ├── service/                              # LT03, LT05, LT07: Сервисный слой и unit-тесты
│   │   ├── auth_service.go
│   │   └── auth_service_test.go
│   ├── middleware/                           # LT04, LT05: LoggerMiddleware, 404/500 ErrorHandler, AuthMiddleware
│   │   ├── logger_middleware.go
│   │   ├── error_handler.go
│   │   └── auth_middleware.go
│   ├── handler/                              # LT04-LT07: Gin-хендлеры со Swagger-аннотациями и тестами
│   │   ├── auth_handler.go
│   │   └── auth_handler_test.go
│   ├── mocks/                                # LT07: Сгенерированные Mockery моки
│   │   ├── mock_auth_service.go
│   │   ├── mock_session_repository.go
│   │   └── mock_user_repository.go
│   └── apperrors/                            # Ошибки приложения
│       └── errors.go
├── .mockery.yaml                             # LT07: Конфигурация Mockery
├── Dockerfile                                # LT01: Multi-stage Dockerfile
├── docker-compose.yml                        # LT01: Запуск Postgres + Redis + App
├── .env.example                              # Переменные окружения
├── go.mod
├── go.sum
└── main.go                                   # Точка входа с Graceful Shutdown
```

---

## Реализованные задачи

### 1. LT01 - Создание Go-проекта с Docker и миграциями
- Multi-stage сборка в [`Dockerfile`](Dockerfile) (alpine).
- [`docker-compose.yml`](docker-compose.yml) с сервисами `postgres:16-alpine`, `redis:7-alpine` и `app` с healthcheck-ами.
- Автоматический мигратор [`internal/repository/migrator.go`](internal/repository/migrator.go), накатывающий SQL-файлы из `migrations/` при старте.

### 2. LT02 - Создание сущностей и репозиториев с миграциями
- Сущности [`User`](internal/model/user.go) и [`Session`](internal/model/session.go).
- Репозитории [`UserRepository`](internal/repository/user_repository.go) (PostgreSQL) и [`SessionRepository`](internal/repository/session_repository.go) (Redis).

### 3. LT03 - Создание DTO и сервисов для сущностей
- DTO в [`internal/dto/auth_dto.go`](internal/dto/auth_dto.go).
- Сервис [`AuthService`](internal/service/auth_service.go) с регистрацией (`bcrypt`), JWT access-токенами, refresh-токенами и их ротацией.

### 4. LT04 - Обработка ошибок с кодами 404 и 500 в Gin
- `404 Not Found` для несуществующих роутов (`NoRouteHandler`) и ресурсов (`GET /api/v1/users/:id`).
- `500 Internal Server Error` при паниках (`RecoveryAndErrorHandler`) и тестовых эндпоинтах `/api/v1/debug/panic-500`, `/api/v1/debug/error-500`.

### 5. LT05 - Логирование с logrus: уровни и детали действий
- Конфигурируемый логгер [`internal/logger/logger.go`](internal/logger/logger.go) (`LOG_LEVEL`, `LOG_FORMAT`: `text`/`json`).
- HTTP-middleware [`LoggerMiddleware`](internal/middleware/logger_middleware.go) логирует `method`, `path`, `status`, `latency_ms`, `client_ip`, `user_agent`, `bytes_out`, `user_id` с выбором уровня (`Info` < 400, `Warn` >= 400, `Error` >= 500).
- Подробное структурированное логирование действий во всех слоях (`Debug`, `Info`, `Warn`, `Error`, `Fatal`).

### 6. LT06 - Реализация Swagger для описания всех эндпоинтов
- Аннотации OpenAPI в [`main.go`](main.go) и [`internal/handler/auth_handler.go`](internal/handler/auth_handler.go) для всех эндпоинтов (включая `BearerAuth`).
- Документация сгенерирована через `swag init` в папку [`docs/`](docs/).
- Swagger UI доступен по адресу: `http://localhost:8081/swagger/index.html`.

### 7. LT07 - Unit-тестирование сервисов и хендлеров с Testify и Mockery
- Конфигурация [`.mockery.yaml`](.mockery.yaml) и сгенерированные моки в [`internal/mocks/`](internal/mocks/).
- Unit-тесты сервиса [`internal/service/auth_service_test.go`](internal/service/auth_service_test.go) и хендлеров [`internal/handler/auth_handler_test.go`](internal/handler/auth_handler_test.go) на базе `stretchr/testify` (`assert`, `require`, `mock`).

---

## Запуск и команды

### Через Docker Compose
```bash
docker compose up --build
```

### Локально
```bash
go run main.go
```

### Генерация Swagger и Mockery
```bash
swag init -g main.go -o docs
mockery
```

### Запуск тестов
```bash
go test ./... -v
```
