# Bitlab Project — Main Service (LMS)

Основной сервис управления образовательными курсами (`Course`), главами (`Chapter`) и уроками (`Lesson`).
> Реализация auth-сервиса (JWT + Redis) сохранена в отдельной ветке `feat/auth-service` для последующих этапов.

## Стек

- **Go 1.26**, **Gin**
- **GORM** (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Goose** (`github.com/pressly/goose/v3`) — SQL-миграции и начальное наполнение (seed-данные на английском языке)
- **PostgreSQL 16**
- **Logrus** — структурированное логирование (`LOG_LEVEL`, `LOG_FORMAT`)
- **Swagger / OpenAPI** (`swaggo/swag`, `gin-swagger`)
- **Testify / Mockery** — unit-тесты сервисов, хендлеров и middleware

---

## Реализованные задачи (1 спринт)

- **LT01**: Go-проект, multi-stage `Dockerfile`, `docker-compose.yml` с `image: aibaralauov/bitlab-main-service:latest`, retry-подключение к PostgreSQL (с завершением при недоступности БД) и автоматические миграции Goose.
- **LT02**: Модели `Course`, `Chapter`, `Lesson`, GORM-репозитории и Goose-миграции (`migrations/00001`–`00004`) с реальными учебными данными на английском языке.
- **LT03**: DTO и сервисы `CourseService`, `ChapterService`, `LessonService` с проверкой существования родительских сущностей.
- **LT04**: Централизованная обработка ошибок в Gin — хендлеры вызывают только `c.Error(err)`, а маппинг статусов (`400`, `404`, `500`) и формат `dto.ErrorResponse` определяет `RecoveryAndErrorHandler` (+ `NoRouteHandler` / `NoMethodHandler`).
- **LT05**: Конфигурируемый `logrus` (`text`/`json`) и `LoggerMiddleware` для HTTP-запросов.
- **LT06**: Swagger-аннотации для всех эндпоинтов и сгенерированная документация в `docs/`.
- **LT07**: Конфигурация `.mockery.yaml`, моки в `internal/mocks/` и unit-тесты сервисов и хендлеров.

---

## Эндпоинты

- `GET /health` — проверка состояния сервиса
- `GET /swagger/index.html` — Swagger UI
- `POST /api/v1/courses`, `GET /api/v1/courses`, `GET /api/v1/courses/:id`, `PUT /api/v1/courses/:id`, `DELETE /api/v1/courses/:id`
- `GET /api/v1/courses/:id/chapters`
- `POST /api/v1/chapters`, `GET /api/v1/chapters`, `GET /api/v1/chapters/:id`, `PUT /api/v1/chapters/:id`, `DELETE /api/v1/chapters/:id`
- `GET /api/v1/chapters/:id/lessons`
- `POST /api/v1/lessons`, `GET /api/v1/lessons`, `GET /api/v1/lessons/:id`, `PUT /api/v1/lessons/:id`, `DELETE /api/v1/lessons/:id`
- `GET /api/v1/debug/panic-500`, `GET /api/v1/debug/error-500`

---

## Запуск

### Через Docker Compose (одной командой)

```bash
docker compose up -d
```

### Локально

```bash
go run main.go
```

### Тесты и Swagger

```bash
go test ./... -v
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -o docs
```
