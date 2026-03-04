package worker

import (
	"calendar/internal/domain"
	"context"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"
)

type mockReminderRepo struct {
	mu       sync.Mutex
	events   []domain.Event
	reminded map[int]bool
}

func newMockReminderRepo(events []domain.Event) *mockReminderRepo {
	return &mockReminderRepo{
		events:   events,
		reminded: make(map[int]bool),
	}
}

func (m *mockReminderRepo) FetchPendingReminders(_ context.Context, now time.Time) ([]domain.Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var result []domain.Event
	for _, e := range m.events {
		if e.RemindAt != nil && !e.RemindAt.After(now) && !m.reminded[e.ID] {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockReminderRepo) MarkReminded(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reminded[id] = true
	return nil
}

func (m *mockReminderRepo) isReminded(id int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reminded[id]
}

type mockSender struct {
	mu   sync.Mutex
	sent []string
}

func (s *mockSender) Send(_ context.Context, chatID, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, chatID+": "+text)
	return nil
}

func (s *mockSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sent)
}

func TestReminderWorker_SchedulerPicksUp(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	repo := newMockReminderRepo([]domain.Event{
		{ID: 1, UserID: "user1", Date: "2025-01-01", Text: "Test", RemindAt: &past},
	})
	sender := &mockSender{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	w := NewReminderWorker(repo, sender, logger, 50*time.Millisecond)
	w.Start()

	time.Sleep(200 * time.Millisecond)
	w.Stop()

	if sender.count() == 0 {
		t.Error("expected at least 1 reminder sent")
	}
	if !repo.isReminded(1) {
		t.Error("expected event 1 to be marked as reminded")
	}
}
