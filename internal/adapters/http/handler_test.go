package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"
	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/usecase"
)

type fakeStatsRepo struct {
	listLimit    int
	listResult   []domain.Snapshot
	listErr      error
	saveSnapshot domain.GCStats
	saveErr      error
}

func (f *fakeStatsRepo) SaveSnapshot(_ context.Context, stats domain.GCStats) error {
	f.saveSnapshot = stats
	return f.saveErr
}

func (f *fakeStatsRepo) ListSnapshots(_ context.Context, limit int) ([]domain.Snapshot, error) {
	f.listLimit = limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.listResult, nil
}

func TestSnapshotsHandler_ServiceUnavailableWhenUseCaseDisabled(t *testing.T) {
	h := snapshotsHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/snapshots", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rr.Code)
	}
}

func TestSnapshotsHandler_MethodNotAllowed(t *testing.T) {
	repo := &fakeStatsRepo{}
	uc := usecase.NewListSnapshotsUseCase(repo)
	h := snapshotsHandler(uc)
	req := httptest.NewRequest(http.MethodPost, "/api/snapshots", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestSnapshotsHandler_BadRequestOnInvalidLimit(t *testing.T) {
	repo := &fakeStatsRepo{}
	uc := usecase.NewListSnapshotsUseCase(repo)
	h := snapshotsHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/api/snapshots?limit=abc", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestSnapshotsHandler_DefaultLimit(t *testing.T) {
	repo := &fakeStatsRepo{listResult: []domain.Snapshot{}}
	uc := usecase.NewListSnapshotsUseCase(repo)
	h := snapshotsHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/api/snapshots", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if repo.listLimit != 50 {
		t.Fatalf("expected default limit 50, got %d", repo.listLimit)
	}
}

func TestSnapshotsHandler_LimitIsCapped(t *testing.T) {
	repo := &fakeStatsRepo{listResult: []domain.Snapshot{}}
	uc := usecase.NewListSnapshotsUseCase(repo)
	h := snapshotsHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/api/snapshots?limit=9999", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if repo.listLimit != 1000 {
		t.Fatalf("expected capped limit 1000, got %d", repo.listLimit)
	}
}

func TestSnapshotsHandler_ReturnsJSON(t *testing.T) {
	now := time.Date(2026, 4, 14, 17, 15, 18, 0, time.UTC)
	repo := &fakeStatsRepo{listResult: []domain.Snapshot{{ID: 1, CreatedAt: now, GCStats: domain.GCStats{AllocBytes: 42}}}}
	uc := usecase.NewListSnapshotsUseCase(repo)
	h := snapshotsHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/api/snapshots?limit=20", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if got := rr.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var payload []domain.Snapshot
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid json payload, got error: %v", err)
	}
	if len(payload) != 1 || payload[0].ID != 1 || payload[0].AllocBytes != 42 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestSnapshotsHandler_InternalErrorWhenRepoFails(t *testing.T) {
	repo := &fakeStatsRepo{listErr: errors.New("db down")}
	uc := usecase.NewListSnapshotsUseCase(repo)
	h := snapshotsHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/api/snapshots?limit=10", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}
