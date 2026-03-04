# Calendar HTTP Server

HTTP-сервер календаря событий с PostgreSQL, фоновыми воркерами напоминаний (Telegram), архивацией и асинхронным логированием.

## Архитектура

```
cmd/app/main.go          — точка входа, оркестрация
internal/
  config/                — загрузка конфигурации (YAML + env)
  domain/                — доменная модель Event, ошибки
  repository/            — PostgreSQL repository (pgx)
  service/               — бизнес-логика, валидация
  transport/
    handler/             — HTTP-хендлеры (Gin)
    middleware/           — логирование запросов, request ID
    dto.go               — DTO запросов/ответов
  logger/                — асинхронный slog.Handler
  sender/                — Telegram sender
  worker/
    reminder.go          — воркер напоминаний (polling БД по тикеру)
    archiver.go          — воркер архивации старых событий (батчами)
migrations/              — SQL-миграции (goose)
```

## Как работает сервис

Сервис состоит из HTTP-сервера и двух фоновых воркеров, работающих параллельно:

- **HTTP-сервер** — CRUD событий через Gin. 
- **Reminder** — горутина с тикером (10 сек), опрашивает БД на неотправленные напоминания и шлёт их в Telegram. До 3 попыток на событие.
- **Archiver** — горутина с тикером (5 мин), переносит события старше 30 дней в `events_archive` батчами по 1000.
- **Async Logger** — обёртка над `slog.Handler`: записи уходят в буферизованный канал и пишутся в отдельной горутине. При переполнении буфера — fallback на синхронную запись, логи не теряются.


## Эндпоинты

| Метод | Путь                | Описание                |
|-------|---------------------|-------------------------|
| GET   | `/health`           | Health-check (пинг БД)  |
| POST  | `/create_event`     | Создать событие         |
| POST  | `/update_event`     | Обновить событие        |
| POST  | `/delete_event`     | Удалить событие         |
| GET   | `/events_for_day`   | События за день         |
| GET   | `/events_for_week`  | События за неделю       |
| GET   | `/events_for_month` | События за месяц        |
| GET   | `/events_archived`  | Архивные события        |

## Запуск

### Docker Compose (рекомендуется)

```bash
docker-compose up --build
```

Сервер будет доступен на `http://localhost:8080`.

### Локально

1. Запустите PostgreSQL:
```bash
docker run -d --name calendar-pg \
  -e POSTGRES_USER=calendar \
  -e POSTGRES_PASSWORD=calendar_secret \
  -e POSTGRES_DB=calendar_db \
  -p 5432:5432 \
  postgres:16-alpine
```

2. Запустите приложение:
```bash
go run ./cmd/app
```

### Taskfile

```bash
task run     # go run ./cmd/app
task test    # go test ./...
task build   # go build -o ./bin/calendar ./cmd/app
task up      # docker compose up -d --build
task down    # docker compose down
```

## Настройка Telegram

1. Создайте бота через [@BotFather](https://t.me/BotFather)
2. Получите токен бота
3. Установите переменную окружения:
```bash
export TELEGRAM_BOT_TOKEN=your_bot_token_here
```

Или добавьте в `.env`:
```
TELEGRAM_BOT_TOKEN=your_bot_token_here
```

При создании события укажите `remind_at`, и при наступлении времени воркер отправит напоминание в Telegram.

`user_id` должен быть числовым Telegram chat ID (при наличии `remind_at`).

## Примеры curl-запросов

### Health-check

```bash
curl http://localhost:8080/health
# {"status":"healthy"}
```

### Создать событие

```bash
curl -X POST http://localhost:8080/create_event \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "123456789",
    "date": "2025-03-15",
    "event": "Встреча с командой"
  }'
```

### Создать событие с напоминанием

```bash
curl -X POST http://localhost:8080/create_event \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "123456789",
    "date": "2025-03-15",
    "event": "Встреча с командой",
    "remind_at": "2025-03-15T09:00:00Z"
  }'
```

### Получить события за день

```bash
curl "http://localhost:8080/events_for_day?user_id=123456789&date=2025-03-15"
```

### Получить события за неделю

```bash
curl "http://localhost:8080/events_for_week?user_id=123456789&date=2025-03-15"
```

### Получить события за месяц

```bash
curl "http://localhost:8080/events_for_month?user_id=123456789&date=2025-03-15"
```

### Обновить событие

```bash
curl -X POST http://localhost:8080/update_event \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "user_id": "123456789",
    "date": "2025-03-15",
    "event": "Обновлённая встреча"
  }'
```

### Удалить событие

```bash
curl -X POST http://localhost:8080/delete_event \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "user_id": "123456789"
  }'
```

### Получить архивные события

```bash
curl "http://localhost:8080/events_archived?user_id=123456789"
```

## Конфигурация

Файл `config/config.yaml`:

```yaml
http:
  host: 0.0.0.0
  port: 8080
  timeout:
    read: 5s
    write: 5s
    idle: 30s

logger:
  level: info         # debug, info, warn, error
  format: json        # json или text
  buffer_size: 1024   # размер буфера async logger

database:
  host: localhost
  port: 5432
  user: calendar
  password: calendar_secret
  name: calendar_db
  sslmode: disable
  max_open_conns: 10
  max_idle_conns: 5

archiver:
  interval: 5m       # интервал проверки
  retain_age: 720h   # 30 дней

reminder:
  interval: 10s      # интервал опроса БД

telegram:
  bot_token: ""
```

Все параметры можно переопределить через переменные окружения (`HTTP_PORT`, `DB_HOST`, `LOG_LEVEL`, `TELEGRAM_BOT_TOKEN` и т.д.).

## Тесты

### Unit-тесты (без БД)

```bash
go test ./internal/service/... ./internal/logger/... ./internal/worker/...
```

### Интеграционные тесты (нужен PostgreSQL)

1. Поднимите PostgreSQL (если ещё не запущен):
```bash
docker run -d --name calendar-pg \
  -e POSTGRES_USER=calendar \
  -e POSTGRES_PASSWORD=calendar_secret \
  -e POSTGRES_DB=calendar_db \
  -p 5433:5432 \
  postgres:16-alpine
```

2. Примените миграции:
```bash
goose -dir migrations postgres \
  "postgres://calendar:calendar_secret@localhost:5433/calendar_db?sslmode=disable" up
```

3. Запустите тесты:
```bash
TEST_DATABASE_URL="postgres://calendar:calendar_secret@localhost:5433/calendar_db?sslmode=disable" \
  go test ./internal/repository/...
```
