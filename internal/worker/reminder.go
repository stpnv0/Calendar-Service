package worker

import (
	"calendar/internal/domain"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const maxSendRetries = 3

type ReminderRepo interface {
	FetchPendingReminders(ctx context.Context, now time.Time) ([]domain.Event, error)
	MarkReminded(ctx context.Context, id int) error
}

type Sender interface {
	Send(ctx context.Context, chatID, text string) error
}

type ReminderWorker struct {
	repo     ReminderRepo
	sender   Sender
	logger   *slog.Logger
	interval time.Duration
	done     chan struct{}
	wg       sync.WaitGroup

	mu      sync.Mutex
	retries map[int]int // event_id -> retry count
}

func NewReminderWorker(repo ReminderRepo, sender Sender, logger *slog.Logger, interval time.Duration) *ReminderWorker {
	return &ReminderWorker{
		repo:     repo,
		sender:   sender,
		logger:   logger,
		interval: interval,
		done:     make(chan struct{}),
		retries:  make(map[int]int),
	}
}

func (w *ReminderWorker) Start() {
	w.wg.Add(1)
	go w.run()
}

func (w *ReminderWorker) Stop() {
	close(w.done)
	w.wg.Wait()
}

func (w *ReminderWorker) run() {
	defer w.wg.Done()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-w.done:
			return
		case <-ticker.C:
			w.processReminders()
		}
	}
}

func (w *ReminderWorker) processReminders() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	events, err := w.repo.FetchPendingReminders(ctx, time.Now())
	if err != nil {
		w.logger.Error("failed to fetch pending reminders", slog.Any("error", err))
		return
	}

	for _, event := range events {
		w.sendReminder(ctx, event)
	}
}

func (w *ReminderWorker) sendReminder(ctx context.Context, event domain.Event) {
	w.mu.Lock()
	count := w.retries[event.ID]
	w.mu.Unlock()

	if count >= maxSendRetries {
		w.markExhausted(ctx, event.ID)
		return
	}

	text := fmt.Sprintf("Напоминание: %s\nДата: %s", event.Text, event.Date)

	if err := w.sender.Send(ctx, event.UserID, text); err != nil {
		w.mu.Lock()
		w.retries[event.ID]++
		newCount := w.retries[event.ID]
		w.mu.Unlock()

		w.logger.Error("failed to send reminder",
			slog.Int("event_id", event.ID),
			slog.Int("attempt", newCount),
			slog.Any("error", err),
		)

		if newCount >= maxSendRetries {
			w.markExhausted(ctx, event.ID)
		}
		return
	}

	if err := w.repo.MarkReminded(ctx, event.ID); err != nil {
		w.logger.Error("failed to mark event as reminded",
			slog.Int("event_id", event.ID),
			slog.Any("error", err),
		)
		return
	}

	w.mu.Lock()
	delete(w.retries, event.ID)
	w.mu.Unlock()

	w.logger.Info("reminder sent",
		slog.Int("event_id", event.ID),
		slog.String("user_id", event.UserID),
	)
}

func (w *ReminderWorker) markExhausted(ctx context.Context, eventID int) {
	w.logger.Warn("max retries reached, marking as reminded", slog.Int("event_id", eventID))

	if err := w.repo.MarkReminded(ctx, eventID); err != nil {
		w.logger.Error("failed to mark exhausted reminder",
			slog.Int("event_id", eventID),
			slog.Any("error", err),
		)
		return
	}

	w.mu.Lock()
	delete(w.retries, eventID)
	w.mu.Unlock()
}
