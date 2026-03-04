package repository

import (
	"calendar/internal/domain"
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *Repository {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping repository integration test")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	_, _ = pool.Exec(ctx, "DELETE FROM events_archive")
	_, _ = pool.Exec(ctx, "DELETE FROM events")

	t.Cleanup(func() {
		pool.Close()
	})

	return NewRepo(pool)
}

func TestRepository_CreateAndGetByDay(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	id, err := repo.CreateEvent(ctx, domain.Event{
		UserID: "user1",
		Date:   "2023-10-27",
		Text:   "Test Event",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == 0 {
		t.Error("expected non-zero ID")
	}

	events, err := repo.GetEventByDay(ctx, "user1", "2023-10-27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Text != "Test Event" {
		t.Errorf("expected 'Test Event', got '%s'", events[0].Text)
	}
}

func TestRepository_Update(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	id, _ := repo.CreateEvent(ctx, domain.Event{
		UserID: "user1",
		Date:   "2023-10-27",
		Text:   "Original",
	})

	err := repo.UpdateEvent(ctx, domain.Event{
		ID:     id,
		UserID: "user1",
		Date:   "2023-10-27",
		Text:   "Updated",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events, _ := repo.GetEventByDay(ctx, "user1", "2023-10-27")
	if events[0].Text != "Updated" {
		t.Errorf("expected 'Updated', got '%s'", events[0].Text)
	}

	err = repo.UpdateEvent(ctx, domain.Event{ID: 999, UserID: "user1", Date: "2023-10-27", Text: "X"})
	if err != domain.ErrNotFoundEvent {
		t.Errorf("expected NotFoundEventErr, got %v", err)
	}
}

func TestRepository_Delete(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	id, _ := repo.CreateEvent(ctx, domain.Event{
		UserID: "user1",
		Date:   "2023-10-27",
		Text:   "Delete Me",
	})

	err := repo.DeleteEvent(ctx, "user1", id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events, _ := repo.GetEventByDay(ctx, "user1", "2023-10-27")
	if len(events) != 0 {
		t.Errorf("expected 0 events, got %d", len(events))
	}

	err = repo.DeleteEvent(ctx, "user1", 999)
	if err != domain.ErrNotFoundEvent {
		t.Errorf("expected NotFoundEventErr, got %v", err)
	}
}

func TestRepository_GetByWeek(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-10-23", Text: "Monday"})
	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-10-25", Text: "Wednesday"})
	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-10-29", Text: "Sunday"})
	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-10-30", Text: "Next Monday"})

	events, err := repo.GetEventByWeek(ctx, "user1", "2023-10-25")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 3 {
		t.Errorf("expected 3 events, got %d", len(events))
	}
}

func TestRepository_GetByMonth(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-10-01", Text: "Start"})
	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-10-31", Text: "End"})
	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2023-11-01", Text: "Next Month"})

	events, err := repo.GetEventByMonth(ctx, "user1", "2023-10-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
}

func TestRepository_ArchiveOldEvents(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2020-01-01", Text: "Old"})
	repo.CreateEvent(ctx, domain.Event{UserID: "user1", Date: "2025-12-01", Text: "Recent"})

	count, err := repo.ArchiveOldEvents(ctx, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 archived, got %d", count)
	}

	archived, err := repo.GetArchivedEvents(ctx, "user1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(archived) != 1 {
		t.Errorf("expected 1 archived event, got %d", len(archived))
	}
}

func TestRepository_Reminders(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	past := time.Now().Add(-time.Hour)
	repo.CreateEvent(ctx, domain.Event{
		UserID:   "user1",
		Date:     "2025-01-01",
		Text:     "Remind me",
		RemindAt: &past,
	})

	events, err := repo.FetchPendingReminders(ctx, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 pending reminder, got %d", len(events))
	}

	err = repo.MarkReminded(ctx, events[0].ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	events, _ = repo.FetchPendingReminders(ctx, time.Now())
	if len(events) != 0 {
		t.Errorf("expected 0 pending reminders after marking, got %d", len(events))
	}
}
