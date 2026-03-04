package handler

import (
	"calendar/internal/domain"
	"calendar/internal/transport"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Service interface {
	Create(ctx context.Context, event domain.Event) (int, error)
	Update(ctx context.Context, event domain.Event) error
	GetByDay(ctx context.Context, userID, date string) ([]domain.Event, error)
	GetByWeek(ctx context.Context, userID, date string) ([]domain.Event, error)
	GetByMonth(ctx context.Context, userID, date string) ([]domain.Event, error)
	Delete(ctx context.Context, userID string, id int) error
	GetArchived(ctx context.Context, userID string) ([]domain.Event, error)
	Ping(ctx context.Context) error
}

type Handler struct {
	serv Service
	log  *slog.Logger
}

func NewHandler(serv Service, log *slog.Logger) *Handler {
	return &Handler{
		serv: serv,
		log:  log,
	}
}

func (h *Handler) HealthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.serv.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func (h *Handler) Create(c *gin.Context) {
	var req transport.CreateEventRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event := domain.Event{
		Date:   req.Date,
		UserID: req.UserID,
		Text:   req.Text,
	}

	if req.RemindAt != "" {
		t, err := time.Parse(time.RFC3339, req.RemindAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid remind_at format, expected RFC3339"})
			return
		}
		event.RemindAt = &t
	}

	id, err := h.serv.Create(c.Request.Context(), event)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": id})
}

func (h *Handler) Update(c *gin.Context) {
	var req transport.UpdateEventRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event := domain.Event{
		ID:     req.ID,
		UserID: req.UserID,
		Date:   req.Date,
		Text:   req.Text,
	}

	if req.RemindAt != "" {
		t, err := time.Parse(time.RFC3339, req.RemindAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid remind_at format, expected RFC3339"})
			return
		}
		event.RemindAt = &t
	}

	if err := h.serv.Update(c.Request.Context(), event); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": "updated"})
}

func (h *Handler) Delete(c *gin.Context) {
	var req transport.DeleteEventRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.serv.Delete(c.Request.Context(), req.UserID, req.ID); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": "deleted"})
}

func (h *Handler) GetByDay(c *gin.Context) {
	h.getEvents(c, h.serv.GetByDay)
}

func (h *Handler) GetByWeek(c *gin.Context) {
	h.getEvents(c, h.serv.GetByWeek)
}

func (h *Handler) GetByMonth(c *gin.Context) {
	h.getEvents(c, h.serv.GetByMonth)
}

func (h *Handler) GetArchived(c *gin.Context) {
	var req transport.GetArchivedRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	events, err := h.serv.GetArchived(c.Request.Context(), req.UserID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": toEventResponses(events),
	})
}

func (h *Handler) getEvents(c *gin.Context, fn func(context.Context, string, string) ([]domain.Event, error)) {
	var req transport.GetEventsRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	events, err := fn(c.Request.Context(), req.UserID, req.Date)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": toEventResponses(events),
	})
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrIncorrectDate), errors.Is(err, domain.ErrInvalidUserID):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrNotFoundEvent):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	default:
		h.log.Error("internal error", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func toEventResponses(events []domain.Event) []transport.EventResponse {
	res := make([]transport.EventResponse, 0, len(events))

	for i := range events {
		res = append(res, transport.EventResponse{
			ID:        events[i].ID,
			UserID:    events[i].UserID,
			Date:      events[i].Date,
			Text:      events[i].Text,
			RemindAt:  events[i].RemindAt,
			CreatedAt: events[i].CreatedAt,
		})
	}

	return res
}
