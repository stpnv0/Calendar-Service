package logger

import (
	"context"
	"log/slog"
	"sync"
	"testing"
)

type collectHandler struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *collectHandler) Enabled(_ context.Context, _ slog.Level) bool { return true }

func (h *collectHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append(h.records, r)
	return nil
}

func (h *collectHandler) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *collectHandler) WithGroup(_ string) slog.Handler      { return h }

func (h *collectHandler) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.records)
}

func TestAsyncHandler_LogsDelivered(t *testing.T) {
	inner := &collectHandler{}
	async, shutdown := NewAsyncHandler(inner, 64)

	logger := slog.New(async)

	for i := 0; i < 10; i++ {
		logger.Info("test message")
	}

	shutdown()

	if inner.count() != 10 {
		t.Errorf("expected 10 records, got %d", inner.count())
	}
}

func TestAsyncHandler_BufferOverflow(t *testing.T) {
	inner := &collectHandler{}
	async, shutdown := NewAsyncHandler(inner, 1)

	logger := slog.New(async)

	for i := 0; i < 100; i++ {
		logger.Info("message")
	}

	shutdown()

	if inner.count() != 100 {
		t.Errorf("expected 100 records (some direct), got %d", inner.count())
	}
}
