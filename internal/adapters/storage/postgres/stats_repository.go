package postgres

import (
	"context"
	"time"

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

func (r *StatsRepository) ListSnapshots(ctx context.Context, limit int) ([]domain.Snapshot, error) {
	const query = `
		SELECT
			id,
			created_at,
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
		FROM gc_runtime_snapshots
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	snapshots := make([]domain.Snapshot, 0, limit)
	for rows.Next() {
		var snapshot domain.Snapshot
		var lastGCAt *time.Time

		err = rows.Scan(
			&snapshot.ID,
			&snapshot.CreatedAt,
			&snapshot.AllocBytes,
			&snapshot.TotalAllocBytes,
			&snapshot.SysBytes,
			&snapshot.Mallocs,
			&snapshot.Frees,
			&snapshot.HeapAllocBytes,
			&snapshot.HeapSysBytes,
			&snapshot.HeapObjects,
			&snapshot.NumGC,
			&lastGCAt,
			&snapshot.PauseTotalNs,
		)
		if err != nil {
			return nil, err
		}
		if lastGCAt != nil {
			snapshot.LastGCTime = *lastGCAt
		}

		snapshots = append(snapshots, snapshot)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return snapshots, nil
}
