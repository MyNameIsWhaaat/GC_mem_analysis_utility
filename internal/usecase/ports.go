package usecase

import "github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"

type StatsProvider interface {
	Snapshot() domain.GCStats
}
