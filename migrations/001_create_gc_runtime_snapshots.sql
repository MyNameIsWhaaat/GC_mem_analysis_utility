CREATE TABLE IF NOT EXISTS gc_runtime_snapshots (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    alloc_bytes BIGINT NOT NULL,
    total_alloc_bytes BIGINT NOT NULL,
    sys_bytes BIGINT NOT NULL,
    mallocs BIGINT NOT NULL,
    frees BIGINT NOT NULL,
    heap_alloc_bytes BIGINT NOT NULL,
    heap_sys_bytes BIGINT NOT NULL,
    heap_objects BIGINT NOT NULL,
    num_gc BIGINT NOT NULL,
    last_gc_at TIMESTAMPTZ NULL,
    pause_total_ns BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_gc_runtime_snapshots_created_at
    ON gc_runtime_snapshots (created_at DESC);
