package http

import (
	"encoding/json"
	"net/http"
	"net/http/pprof"
	"strconv"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/usecase"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewHandler(metricsHandler http.Handler, listSnapshotsUC *usecase.ListSnapshotsUseCase) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", dashboardHandler())
	mux.Handle("/metrics", metricsHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/snapshots", snapshotsHandler(listSnapshotsUC))

	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine"))
	mux.Handle("/debug/pprof/heap", pprof.Handler("heap"))
	mux.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate"))
	mux.Handle("/debug/pprof/block", pprof.Handler("block"))

	return mux
}

func NewMetricsHandler() http.Handler {
	return promhttp.Handler()
}

func snapshotsHandler(listSnapshotsUC *usecase.ListSnapshotsUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if listSnapshotsUC == nil {
			http.Error(w, "snapshot storage is disabled", http.StatusServiceUnavailable)
			return
		}

		limit := 50
		rawLimit := r.URL.Query().Get("limit")
		if rawLimit != "" {
			parsedLimit, err := strconv.Atoi(rawLimit)
			if err != nil || parsedLimit <= 0 {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
			if parsedLimit > 1000 {
				parsedLimit = 1000
			}
			limit = parsedLimit
		}

		snapshots, err := listSnapshotsUC.Execute(r.Context(), limit)
		if err != nil {
			http.Error(w, "failed to fetch snapshots", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err = json.NewEncoder(w).Encode(snapshots); err != nil {
			http.Error(w, "failed to encode snapshots", http.StatusInternalServerError)
			return
		}
	}
}
