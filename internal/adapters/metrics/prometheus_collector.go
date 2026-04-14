package metrics

import (
	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/usecase"

	"github.com/prometheus/client_golang/prometheus"
)

type GCCollector struct {
	collectUC *usecase.CollectStatsUseCase

	allocDesc      *prometheus.Desc
	totalAllocDesc *prometheus.Desc
	sysDesc        *prometheus.Desc
	mallocsDesc    *prometheus.Desc
	freesDesc      *prometheus.Desc
	heapAllocDesc  *prometheus.Desc
	heapSysDesc    *prometheus.Desc
	heapObjects    *prometheus.Desc
	numGCDesc      *prometheus.Desc
	lastGCDesc     *prometheus.Desc
	pauseTotalDesc *prometheus.Desc
}

func NewGCCollector(collectUC *usecase.CollectStatsUseCase) *GCCollector {
	const ns = "gc_runtime"

	return &GCCollector{
		collectUC: collectUC,
		allocDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "alloc_bytes"),
			"Bytes of allocated heap objects.",
			nil, nil,
		),
		totalAllocDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "total_alloc_bytes"),
			"Cumulative bytes allocated for heap objects.",
			nil, nil,
		),
		sysDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "sys_bytes"),
			"Total bytes of memory obtained from the OS.",
			nil, nil,
		),
		mallocsDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "mallocs_total"),
			"Cumulative count of heap objects allocated.",
			nil, nil,
		),
		freesDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "frees_total"),
			"Cumulative count of heap objects freed.",
			nil, nil,
		),
		heapAllocDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "heap_alloc_bytes"),
			"Bytes of allocated heap memory.",
			nil, nil,
		),
		heapSysDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "heap_sys_bytes"),
			"Bytes of heap memory obtained from the OS.",
			nil, nil,
		),
		heapObjects: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "memory", "heap_objects"),
			"Number of allocated heap objects.",
			nil, nil,
		),
		numGCDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "gc", "cycles_total"),
			"Number of completed GC cycles.",
			nil, nil,
		),
		lastGCDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "gc", "last_run_unix_seconds"),
			"Unix timestamp of last GC cycle.",
			nil, nil,
		),
		pauseTotalDesc: prometheus.NewDesc(
			prometheus.BuildFQName(ns, "gc", "pause_total_ns"),
			"Cumulative GC pause time in nanoseconds.",
			nil, nil,
		),
	}
}

func (c *GCCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.allocDesc
	ch <- c.totalAllocDesc
	ch <- c.sysDesc
	ch <- c.mallocsDesc
	ch <- c.freesDesc
	ch <- c.heapAllocDesc
	ch <- c.heapSysDesc
	ch <- c.heapObjects
	ch <- c.numGCDesc
	ch <- c.lastGCDesc
	ch <- c.pauseTotalDesc
}

func (c *GCCollector) Collect(ch chan<- prometheus.Metric) {
	stats := c.collectUC.Execute()

	ch <- prometheus.MustNewConstMetric(c.allocDesc, prometheus.GaugeValue, float64(stats.AllocBytes))
	ch <- prometheus.MustNewConstMetric(c.totalAllocDesc, prometheus.CounterValue, float64(stats.TotalAllocBytes))
	ch <- prometheus.MustNewConstMetric(c.sysDesc, prometheus.GaugeValue, float64(stats.SysBytes))
	ch <- prometheus.MustNewConstMetric(c.mallocsDesc, prometheus.CounterValue, float64(stats.Mallocs))
	ch <- prometheus.MustNewConstMetric(c.freesDesc, prometheus.CounterValue, float64(stats.Frees))
	ch <- prometheus.MustNewConstMetric(c.heapAllocDesc, prometheus.GaugeValue, float64(stats.HeapAllocBytes))
	ch <- prometheus.MustNewConstMetric(c.heapSysDesc, prometheus.GaugeValue, float64(stats.HeapSysBytes))
	ch <- prometheus.MustNewConstMetric(c.heapObjects, prometheus.GaugeValue, float64(stats.HeapObjects))
	ch <- prometheus.MustNewConstMetric(c.numGCDesc, prometheus.CounterValue, float64(stats.NumGC))

	lastGC := 0.0
	if !stats.LastGCTime.IsZero() {
		lastGC = float64(stats.LastGCTime.Unix())
	}
	ch <- prometheus.MustNewConstMetric(c.lastGCDesc, prometheus.GaugeValue, lastGC)
	ch <- prometheus.MustNewConstMetric(c.pauseTotalDesc, prometheus.CounterValue, float64(stats.PauseTotalNs))
}
