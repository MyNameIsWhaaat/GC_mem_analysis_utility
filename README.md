# GC Memory Analysis Utility

Приложение на Go, которое публикует текущие метрики памяти и GC через HTTP в формате Prometheus.

## Что реализовано

- Сбор runtime-метрик через `runtime.ReadMemStats`
- Настройка GC через `debug.SetGCPercent` (env: `GC_PERCENT`)
- Prometheus endpoint: `GET /metrics`
- Профилирование через `pprof`: `GET /debug/pprof/*`
- Healthcheck: `GET /healthz`
- История снапшотов из Postgres: `GET /api/snapshots?limit=50`
- Простая web UI для ручной проверки: `GET /`

## Примеры метрик

- `gc_runtime_memory_mallocs_total` (количество аллокаций)
- `gc_runtime_gc_cycles_total` (количество сборок мусора)
- `gc_runtime_memory_alloc_bytes` (используемая память)
- `gc_runtime_gc_last_run_unix_seconds` (последнее время GC)
- Дополнительно: `gc_runtime_memory_heap_objects`, `gc_runtime_gc_pause_total_ns`, `gc_runtime_memory_total_alloc_bytes`

## Быстрый запуск (Docker Compose)

```bash
docker compose up --build
```

Поднимаются сервисы:

- `postgres` - база данных
- `migrator` - применяет SQL-миграцию перед стартом API
- `api` - Go-сервис

Остановка:

```bash
docker compose down
```

Чистый перезапуск БД (удалить volume):

```bash
docker compose down -v
```

## Проверка работы

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/metrics
curl http://localhost:8080/debug/pprof/
curl "http://localhost:8080/api/snapshots?limit=20"
```

Открыть UI:

```bash
http://localhost:8080/
```

## Переменные окружения API

- `HTTP_ADDR` (по умолчанию `:8080`)
- `GC_PERCENT` (по умолчанию `100`)
- `ENABLE_PERSISTENCE` (по умолчанию `false`)
- `POSTGRES_DSN` (пример: `postgres://postgres:postgres@postgres:5432/gc_mem?sslmode=disable`)
- `SNAPSHOT_INTERVAL_SEC` (по умолчанию `15`)
- `SHUTDOWN_TIMEOUT_SEC` (по умолчанию `10`)

## Структура проекта

- `cmd/server` - entrypoint
- `internal/adapters/metrics` - runtime/provider + Prometheus collector
- `internal/adapters/http` - HTTP handlers + UI
- `internal/adapters/storage/postgres` - репозиторий Postgres
- `internal/usecase` - use-case слой
- `internal/domain` - доменные модели
- `migrations` - SQL-миграции
