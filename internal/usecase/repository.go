package usecase

import (
	"context"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"
)

type StatsRepository interface {
	SaveSnapshot(ctx context.Context, stats domain.GCStats) error
	ListSnapshots(ctx context.Context, limit int) ([]domain.Snapshot, error)
}
