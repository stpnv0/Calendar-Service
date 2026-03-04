package domain

import "time"

type Event struct {
	ID        int        `json:"id"`
	Date      string     `json:"date"`
	UserID    string     `json:"user_id"`
	Text      string     `json:"text"`
	RemindAt  *time.Time `json:"remind_at,omitempty"`
	Reminded  bool       `json:"reminded"`
	CreatedAt time.Time  `json:"created_at"`
}
