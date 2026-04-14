package metrics

import (
	"runtime"
	"time"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"
)

type RuntimeStatsProvider struct{}

func NewRuntimeStatsProvider() *RuntimeStatsProvider {
	return &RuntimeStatsProvider{}
}

func (p *RuntimeStatsProvider) Snapshot() domain.GCStats {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	lastGC := time.Unix(0, int64(ms.LastGC))
	if ms.LastGC == 0 {
		lastGC = time.Time{}
	}

	return domain.GCStats{
		AllocBytes:      ms.Alloc,
		TotalAllocBytes: ms.TotalAlloc,
		SysBytes:        ms.Sys,
		Mallocs:         ms.Mallocs,
		Frees:           ms.Frees,
		HeapAllocBytes:  ms.HeapAlloc,
		HeapSysBytes:    ms.HeapSys,
		HeapObjects:     ms.HeapObjects,
		NumGC:           ms.NumGC,
		LastGCTime:      lastGC,
		PauseTotalNs:    ms.PauseTotalNs,
	}
}
