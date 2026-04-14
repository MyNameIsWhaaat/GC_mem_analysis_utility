package usecase

import (
	"context"
	"log/slog"
	"time"
)

type SnapshotPersister struct {
	collectUC *CollectStatsUseCase
	repo      StatsRepository
	interval  time.Duration
	logger    *slog.Logger
}

func NewSnapshotPersister(
	collectUC *CollectStatsUseCase,
	repo StatsRepository,
	interval time.Duration,
	logger *slog.Logger,
) *SnapshotPersister {
	return &SnapshotPersister{
		collectUC: collectUC,
		repo:      repo,
		interval:  interval,
		logger:    logger,
	}
}

func (p *SnapshotPersister) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			stats := p.collectUC.Execute()
			if err := p.repo.SaveSnapshot(ctx, stats); err != nil {
				p.logger.Error("failed to persist runtime snapshot", "error", err)
			}
		}
	}
}
