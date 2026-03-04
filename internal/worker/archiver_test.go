package worker

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"
)

type mockArchiverRepo struct {
	mu       sync.Mutex
	archived int
	calls    int
}

func (m *mockArchiverRepo) ArchiveOldEvents(_ context.Context, _ time.Time, _ int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	m.archived += 2
	return 2, nil
}

func (m *mockArchiverRepo) getCalls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

func TestArchiver_RunsOnInterval(t *testing.T) {
	repo := &mockArchiverRepo{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	a := NewArchiver(repo, logger, 50*time.Millisecond, 720*time.Hour)
	a.Start()

	time.Sleep(200 * time.Millisecond)
	a.Stop()

	if repo.getCalls() == 0 {
		t.Error("expected archiver to run at least once")
	}
}
