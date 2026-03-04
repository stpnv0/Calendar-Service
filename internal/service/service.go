package service

import (
	"calendar/internal/domain"
	"context"
	"log/slog"
	"strconv"
	"time"
)

type Repository interface {
	CreateEvent(ctx context.Context, event domain.Event) (int, error)
	UpdateEvent(ctx context.Context, event domain.Event) error
	GetEventByDay(ctx context.Context, userID, date string) ([]domain.Event, error)
	GetEventByWeek(ctx context.Context, userID, dateStr string) ([]domain.Event, error)
	GetEventByMonth(ctx context.Context, userID, dateStr string) ([]domain.Event, error)
	DeleteEvent(ctx context.Context, userID string, id int) error
	GetArchivedEvents(ctx context.Context, userID string) ([]domain.Event, error)
	Ping(ctx context.Context) error
}

type Service struct {
	repo   Repository
	logger *slog.Logger
}

func NewService(repo Repository, logger *slog.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

func (s *Service) Create(ctx context.Context, event domain.Event) (int, error) {
	if err := validateDate(event.Date); err != nil {
		return 0, err
	}
	if event.RemindAt != nil {
		if err := validateUserID(event.UserID); err != nil {
			return 0, err
		}
	}

	return s.repo.CreateEvent(ctx, event)
}

func (s *Service) Update(ctx context.Context, event domain.Event) error {
	if err := validateDate(event.Date); err != nil {
		return err
	}
	if event.RemindAt != nil {
		if err := validateUserID(event.UserID); err != nil {
			return err
		}
	}

	return s.repo.UpdateEvent(ctx, event)
}

func (s *Service) GetByDay(ctx context.Context, userID, date string) ([]domain.Event, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}
	return s.repo.GetEventByDay(ctx, userID, date)
}

func (s *Service) GetByWeek(ctx context.Context, userID, date string) ([]domain.Event, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}
	return s.repo.GetEventByWeek(ctx, userID, date)
}

func (s *Service) GetByMonth(ctx context.Context, userID, date string) ([]domain.Event, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}
	return s.repo.GetEventByMonth(ctx, userID, date)
}

func (s *Service) Delete(ctx context.Context, userID string, id int) error {
	return s.repo.DeleteEvent(ctx, userID, id)
}

func (s *Service) GetArchived(ctx context.Context, userID string) ([]domain.Event, error) {
	return s.repo.GetArchivedEvents(ctx, userID)
}

func (s *Service) Ping(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

func validateDate(date string) error {
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return domain.ErrIncorrectDate
	}
	return nil
}

func validateUserID(userID string) error {
	if _, err := strconv.ParseInt(userID, 10, 64); err != nil {
		return domain.ErrInvalidUserID
	}
	return nil
}
