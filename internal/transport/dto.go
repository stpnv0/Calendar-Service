package transport

import "time"

type CreateEventRequest struct {
	UserID   string `json:"user_id" form:"user_id" binding:"required"`
	Date     string `json:"date" form:"date" binding:"required"`
	Text     string `json:"event" form:"event" binding:"required"`
	RemindAt string `json:"remind_at" form:"remind_at"` // RFC3339
}

type UpdateEventRequest struct {
	ID       int    `json:"id" form:"id" binding:"required"`
	UserID   string `json:"user_id" form:"user_id" binding:"required"`
	Date     string `json:"date" form:"date" binding:"required"`
	Text     string `json:"event" form:"event" binding:"required"`
	RemindAt string `json:"remind_at" form:"remind_at"` // RFC3339
}

type DeleteEventRequest struct {
	ID     int    `json:"id" form:"id" binding:"required"`
	UserID string `json:"user_id" form:"user_id" binding:"required"`
}

type GetEventsRequest struct {
	UserID string `form:"user_id" binding:"required"`
	Date   string `form:"date" binding:"required"`
}

type GetArchivedRequest struct {
	UserID string `form:"user_id" binding:"required"`
}

type EventResponse struct {
	ID        int        `json:"id"`
	UserID    string     `json:"user_id"`
	Date      string     `json:"date"`
	Text      string     `json:"event"`
	RemindAt  *time.Time `json:"remind_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
