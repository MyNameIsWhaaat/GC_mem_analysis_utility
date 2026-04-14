package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/domain"
)

type fakeListRepo struct {
	lastLimit int
	result    []domain.Snapshot
	err       error
}

func (f *fakeListRepo) SaveSnapshot(_ context.Context, _ domain.GCStats) error {
	return nil
}

func (f *fakeListRepo) ListSnapshots(_ context.Context, limit int) ([]domain.Snapshot, error) {
	f.lastLimit = limit
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestListSnapshotsUseCase_ExecuteReturnsSnapshots(t *testing.T) {
	repo := &fakeListRepo{
		result: []domain.Snapshot{{ID: 7, CreatedAt: time.Now().UTC()}},
	}
	uc := NewListSnapshotsUseCase(repo)

	got, err := uc.Execute(context.Background(), 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastLimit != 25 {
		t.Fatalf("expected limit 25, got %d", repo.lastLimit)
	}
	if len(got) != 1 || got[0].ID != 7 {
		t.Fatalf("unexpected snapshots: %+v", got)
	}
}

func TestListSnapshotsUseCase_ExecuteReturnsRepoError(t *testing.T) {
	repoErr := errors.New("query failed")
	repo := &fakeListRepo{err: repoErr}
	uc := NewListSnapshotsUseCase(repo)

	_, err := uc.Execute(context.Background(), 10)
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected repo error %v, got %v", repoErr, err)
	}
}
