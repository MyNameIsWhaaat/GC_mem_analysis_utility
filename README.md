# GC Memory Analysis Utility

Утилита на Go для анализа состояния памяти и GC рантайма.

## Что умеет

- отдает метрики в формате Prometheus через `GET /metrics`
- использует `runtime.ReadMemStats` для получения текущих значений
- настраивает агрессивность GC через `debug.SetGCPercent`
- отдает профилирование через `pprof` (`/debug/pprof/*`)
- опционально сохраняет снапшоты метрик в Postgres (фоново)

## Стек и архитектура

- Go
- Postgres (опциональная персистентность)
- Clean architecture (domain/usecase/adapters)

Структура:

- `cmd/server` — entrypoint
- `internal/domain` — доменные модели
- `internal/usecase` — сценарии/порты
- `internal/adapters/metrics` — runtime + Prometheus collector
- `internal/adapters/http` — HTTP handlers (`/metrics`, `/healthz`, `/debug/pprof/*`)
- `internal/adapters/storage/postgres` — репозиторий для снапшотов
- `migrations` — SQL миграции

## Быстрый старт

1. Установить зависимости:

```bash
go mod tidy
```

2. Запустить сервер:

```bash
go run ./cmd/server
```

3. Проверить health:

```bash
curl http://localhost:8080/healthz
```

4. Проверить метрики:

```bash
curl http://localhost:8080/metrics
```

5. Проверить pprof:

```bash
curl http://localhost:8080/debug/pprof/
```

## Переменные окружения

- `HTTP_ADDR` (по умолчанию `:8080`)
- `GC_PERCENT` (по умолчанию `100`)
- `ENABLE_PERSISTENCE` (`true/false`, по умолчанию `false`)
- `POSTGRES_DSN` (например `postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable`)
- `SNAPSHOT_INTERVAL_SEC` (по умолчанию `15`)
- `SHUTDOWN_TIMEOUT_SEC` (по умолчанию `10`)

## Запуск с Postgres

1. Применить миграцию из `migrations/001_create_gc_runtime_snapshots.sql`.
2. Запустить сервер:

```bash
$env:ENABLE_PERSISTENCE="true"
$env:POSTGRES_DSN="postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
go run ./cmd/server
```

## Примеры метрик

- `gc_runtime_memory_alloc_bytes`
- `gc_runtime_memory_total_alloc_bytes`
- `gc_runtime_memory_mallocs_total`
- `gc_runtime_memory_heap_objects`
- `gc_runtime_gc_cycles_total`
- `gc_runtime_gc_last_run_unix_seconds`
- `gc_runtime_gc_pause_total_ns`

## Что можно доработать (кооперативно)

1. Добавить бизнес-метрики по нагрузке (например, размер очередей/время обработки).
2. Реализовать endpoint для чтения исторических снапшотов из Postgres.
3. Добавить unit-тесты для `GCCollector` и use-case слоёв.
4. Подключить мигратор (goose/migrate) и Makefile.
