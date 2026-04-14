package postgres

import (
	"context"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StatsRepository struct {
	pool *pgxpool.Pool
}

func NewStatsRepository(pool *pgxpool.Pool) *StatsRepository {
	return &StatsRepository{pool: pool}
}

func (r *StatsRepository) SaveSnapshot(ctx context.Context, stats domain.GCStats) error {
	const query = `
		INSERT INTO gc_runtime_snapshots (
			alloc_bytes,
			total_alloc_bytes,
			sys_bytes,
			mallocs,
			frees,
			heap_alloc_bytes,
			heap_sys_bytes,
			heap_objects,
			num_gc,
			last_gc_at,
			pause_total_ns
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF(to_timestamp($10), to_timestamp(0)), $11
		)
	`

	lastGCUnix := int64(0)
	if !stats.LastGCTime.IsZero() {
		lastGCUnix = stats.LastGCTime.Unix()
	}

	_, err := r.pool.Exec(
		ctx,
		query,
		stats.AllocBytes,
		stats.TotalAllocBytes,
		stats.SysBytes,
		stats.Mallocs,
		stats.Frees,
		stats.HeapAllocBytes,
		stats.HeapSysBytes,
		stats.HeapObjects,
		stats.NumGC,
		lastGCUnix,
		stats.PauseTotalNs,
	)
	return err
}
