package service

import (
	"calendar/internal/domain"
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"
)

type MockRepo struct {
	CreateFunc      func(ctx context.Context, event domain.Event) (int, error)
	UpdateFunc      func(ctx context.Context, event domain.Event) error
	GetByDayFunc    func(ctx context.Context, userID, date string) ([]domain.Event, error)
	GetByWeekFunc   func(ctx context.Context, userID, dateStr string) ([]domain.Event, error)
	GetByMonthFunc  func(ctx context.Context, userID, dateStr string) ([]domain.Event, error)
	DeleteFunc      func(ctx context.Context, userID string, id int) error
	GetArchivedFunc func(ctx context.Context, userID string) ([]domain.Event, error)
	PingFunc        func(ctx context.Context) error
}

func (m *MockRepo) CreateEvent(ctx context.Context, event domain.Event) (int, error) {
	return m.CreateFunc(ctx, event)
}
func (m *MockRepo) UpdateEvent(ctx context.Context, event domain.Event) error {
	return m.UpdateFunc(ctx, event)
}
func (m *MockRepo) GetEventByDay(ctx context.Context, userID, date string) ([]domain.Event, error) {
	return m.GetByDayFunc(ctx, userID, date)
}
func (m *MockRepo) GetEventByWeek(ctx context.Context, userID, dateStr string) ([]domain.Event, error) {
	return m.GetByWeekFunc(ctx, userID, dateStr)
}
func (m *MockRepo) GetEventByMonth(ctx context.Context, userID, dateStr string) ([]domain.Event, error) {
	return m.GetByMonthFunc(ctx, userID, dateStr)
}
func (m *MockRepo) DeleteEvent(ctx context.Context, userID string, id int) error {
	return m.DeleteFunc(ctx, userID, id)
}
func (m *MockRepo) GetArchivedEvents(ctx context.Context, userID string) ([]domain.Event, error) {
	return m.GetArchivedFunc(ctx, userID)
}
func (m *MockRepo) Ping(ctx context.Context) error {
	if m.PingFunc != nil {
		return m.PingFunc(ctx)
	}
	return nil
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

func TestService_Create(t *testing.T) {
	mockRepo := &MockRepo{
		CreateFunc: func(_ context.Context, event domain.Event) (int, error) {
			return 1, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	_, err := svc.Create(ctx, domain.Event{Date: "rubbish"})
	if !errors.Is(err, domain.ErrIncorrectDate) {
		t.Errorf("expected ErrIncorrectDate, got %v", err)
	}

	id, err := svc.Create(ctx, domain.Event{Date: "2023-10-27", UserID: "123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Errorf("expected 1, got %d", id)
	}
}

func TestService_CreateWithReminder(t *testing.T) {
	mockRepo := &MockRepo{
		CreateFunc: func(_ context.Context, event domain.Event) (int, error) {
			return 5, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	remindAt := time.Now().Add(time.Hour)
	id, err := svc.Create(ctx, domain.Event{
		Date:     "2023-10-27",
		UserID:   "123456",
		RemindAt: &remindAt,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 5 {
		t.Errorf("expected 5, got %d", id)
	}
}

func TestService_Update(t *testing.T) {
	var updatedEvent domain.Event
	mockRepo := &MockRepo{
		UpdateFunc: func(_ context.Context, event domain.Event) error {
			updatedEvent = event
			return nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	err := svc.Update(ctx, domain.Event{Date: "bad-date"})
	if !errors.Is(err, domain.ErrIncorrectDate) {
		t.Errorf("expected ErrIncorrectDate, got %v", err)
	}

	err = svc.Update(ctx, domain.Event{ID: 1, UserID: "111", Date: "2023-10-27", Text: "Updated"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updatedEvent.Text != "Updated" {
		t.Errorf("expected 'Updated', got '%s'", updatedEvent.Text)
	}
}

func TestService_UpdateWithReminder(t *testing.T) {
	mockRepo := &MockRepo{
		UpdateFunc: func(_ context.Context, event domain.Event) error {
			return nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	remindAt := time.Now().Add(2 * time.Hour)
	err := svc.Update(ctx, domain.Event{
		ID:       3,
		UserID:   "123456",
		Date:     "2023-10-27",
		Text:     "With reminder",
		RemindAt: &remindAt,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestService_UpdateNotFound(t *testing.T) {
	mockRepo := &MockRepo{
		UpdateFunc: func(_ context.Context, event domain.Event) error {
			return domain.ErrNotFoundEvent
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	err := svc.Update(ctx, domain.Event{ID: 999, UserID: "111", Date: "2023-10-27", Text: "X"})
	if !errors.Is(err, domain.ErrNotFoundEvent) {
		t.Errorf("expected ErrNotFoundEvent, got %v", err)
	}
}

func TestService_Delete(t *testing.T) {
	deleted := false
	mockRepo := &MockRepo{
		DeleteFunc: func(_ context.Context, userID string, id int) error {
			if userID == "u1" && id == 1 {
				deleted = true
				return nil
			}
			return domain.ErrNotFoundEvent
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	err := svc.Delete(ctx, "u1", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deleted {
		t.Error("expected delete to be called")
	}

	err = svc.Delete(ctx, "u1", 999)
	if !errors.Is(err, domain.ErrNotFoundEvent) {
		t.Errorf("expected ErrNotFoundEvent, got %v", err)
	}
}

func TestService_GetByDay(t *testing.T) {
	mockRepo := &MockRepo{
		GetByDayFunc: func(_ context.Context, userID, date string) ([]domain.Event, error) {
			return []domain.Event{{ID: 1, UserID: userID, Date: date, Text: "Day event"}}, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	_, err := svc.GetByDay(ctx, "1", "invalid")
	if !errors.Is(err, domain.ErrIncorrectDate) {
		t.Errorf("expected ErrIncorrectDate, got %v", err)
	}

	events, err := svc.GetByDay(ctx, "1", "2023-10-27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}
}

func TestService_GetByWeek(t *testing.T) {
	mockRepo := &MockRepo{
		GetByWeekFunc: func(_ context.Context, userID, dateStr string) ([]domain.Event, error) {
			return []domain.Event{
				{ID: 1, Text: "Mon"},
				{ID: 2, Text: "Wed"},
			}, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	_, err := svc.GetByWeek(ctx, "1", "not-a-date")
	if !errors.Is(err, domain.ErrIncorrectDate) {
		t.Errorf("expected ErrIncorrectDate, got %v", err)
	}

	events, err := svc.GetByWeek(ctx, "1", "2023-10-25")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
}

func TestService_GetByMonth(t *testing.T) {
	mockRepo := &MockRepo{
		GetByMonthFunc: func(_ context.Context, userID, dateStr string) ([]domain.Event, error) {
			return []domain.Event{
				{ID: 1, Text: "Start"},
				{ID: 2, Text: "Mid"},
				{ID: 3, Text: "End"},
			}, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	_, err := svc.GetByMonth(ctx, "1", "xyz")
	if !errors.Is(err, domain.ErrIncorrectDate) {
		t.Errorf("expected ErrIncorrectDate, got %v", err)
	}

	events, err := svc.GetByMonth(ctx, "1", "2023-10-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 3 {
		t.Errorf("expected 3 events, got %d", len(events))
	}
}

func TestService_GetArchived(t *testing.T) {
	mockRepo := &MockRepo{
		GetArchivedFunc: func(_ context.Context, userID string) ([]domain.Event, error) {
			return []domain.Event{{ID: 1, UserID: userID, Date: "2023-01-01", Text: "Old"}}, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	events, err := svc.GetArchived(ctx, "user1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}
}

func TestService_CreateInvalidUserIDWithReminder(t *testing.T) {
	mockRepo := &MockRepo{
		CreateFunc: func(_ context.Context, event domain.Event) (int, error) {
			return 1, nil
		},
	}
	svc := NewService(mockRepo, newTestLogger())
	ctx := context.Background()

	remindAt := time.Now().Add(time.Hour)

	_, err := svc.Create(ctx, domain.Event{
		Date:     "2023-10-27",
		UserID:   "not-a-number",
		RemindAt: &remindAt,
	})
	if !errors.Is(err, domain.ErrInvalidUserID) {
		t.Errorf("expected ErrInvalidUserID, got %v", err)
	}

	_, err = svc.Create(ctx, domain.Event{
		Date:     "2023-10-27",
		UserID:   "123456",
		RemindAt: &remindAt,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = svc.Create(ctx, domain.Event{
		Date:   "2023-10-27",
		UserID: "arbitrary-string",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
