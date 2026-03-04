package domain

import "errors"

var ErrNotFoundEvent = errors.New("event not found")
var ErrIncorrectDate = errors.New("date incorrect format, expected YYYY-MM-DD")
var ErrInvalidUserID = errors.New("user_id must be a numeric Telegram chat ID when remind_at is set")
