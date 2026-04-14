package usecase

import "github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"



type CollectStatsUseCase struct {
	provider StatsProvider
}

func NewCollectStatsUseCase(provider StatsProvider) *CollectStatsUseCase {
	return &CollectStatsUseCase{provider: provider}
}

func (u *CollectStatsUseCase) Execute() domain.GCStats {
	return u.provider.Snapshot()
}
