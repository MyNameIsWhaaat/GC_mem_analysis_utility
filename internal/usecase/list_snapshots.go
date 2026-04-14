package usecase

import (
	"context"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"
)

type ListSnapshotsUseCase struct {
	repo StatsRepository
}

func NewListSnapshotsUseCase(repo StatsRepository) *ListSnapshotsUseCase {
	return &ListSnapshotsUseCase{repo: repo}
}

func (u *ListSnapshotsUseCase) Execute(ctx context.Context, limit int) ([]domain.Snapshot, error) {
	return u.repo.ListSnapshots(ctx, limit)
}
