# GC Memory Analysis Utility

Утилита на Go для анализа состояния памяти и GC рантайма.

## Что умеет

- Отдает метрики в формате Prometheus через `GET /metrics`
- Использует `runtime.ReadMemStats` для получения текущих значений
- Настраивает агрессивность GC через `debug.SetGCPercent`
- Отдает профилирование через `pprof` (`/debug/pprof/*`)
- Опционально сохраняет снапшоты метрик в Postgres (фоново)

## Стек и архитектура

- Go
- Postgres
- Docker Compose (локальное окружение)
- Clean architecture (`domain/usecase/adapters`)

Структура:

- `cmd/server` - entrypoint
- `internal/domain` - доменные модели
- `internal/usecase` - сценарии/порты
- `internal/adapters/metrics` - runtime + Prometheus collector
- `internal/adapters/http` - HTTP handlers (`/metrics`, `/healthz`, `/debug/pprof/*`)
- `internal/adapters/storage/postgres` - репозиторий для снапшотов
- `migrations` - SQL миграции

## Быстрый старт (локально без Docker)

```bash
go mod tidy
go run ./cmd/server
```

Проверка:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/metrics
curl http://localhost:8080/debug/pprof/
```

## Запуск через Docker Compose (API + Postgres)

```bash
docker compose up --build
```

Сервисы:

- API: `http://localhost:8080`
- Postgres: `localhost:5432` (db `gc_mem`, user `postgres`, password `postgres`)
- Migrator: одноразовый контейнер, автоматически применяет SQL-миграции из `./migrations` перед запуском API

Проверка:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/metrics
curl http://localhost:8080/debug/pprof/
```

Остановить и удалить контейнеры:

```bash
docker compose down
```

Остановить и удалить контейнеры вместе с volume БД (чистый старт):

```bash
docker compose down -v
```

## Переменные окружения API

- `HTTP_ADDR` (по умолчанию `:8080`)
- `GC_PERCENT` (по умолчанию `100`)
- `ENABLE_PERSISTENCE` (`true/false`, по умолчанию `false`)
- `POSTGRES_DSN` (пример: `postgres://postgres:postgres@localhost:5432/gc_mem?sslmode=disable`)
- `SNAPSHOT_INTERVAL_SEC` (по умолчанию `15`)
- `SHUTDOWN_TIMEOUT_SEC` (по умолчанию `10`)

## Примеры метрик

- `gc_runtime_memory_alloc_bytes`
- `gc_runtime_memory_total_alloc_bytes`
- `gc_runtime_memory_mallocs_total`
- `gc_runtime_memory_heap_objects`
- `gc_runtime_gc_cycles_total`
- `gc_runtime_gc_last_run_unix_seconds`
- `gc_runtime_gc_pause_total_ns`

## Что можно доработать кооперативно

1. Добавить endpoint для чтения истории снапшотов из Postgres.
2. Добавить unit-тесты для `GCCollector` и use-case слоев.
3. Подключить мигратор (`goose`/`migrate`) и `Makefile`.
