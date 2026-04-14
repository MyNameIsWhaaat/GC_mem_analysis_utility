package domain

import "time"

type GCStats struct {
	AllocBytes      uint64
	TotalAllocBytes uint64
	SysBytes        uint64
	Mallocs         uint64
	Frees           uint64
	HeapAllocBytes  uint64
	HeapSysBytes    uint64
	HeapObjects     uint64
	NumGC           uint32
	LastGCTime      time.Time
	PauseTotalNs    uint64
}
