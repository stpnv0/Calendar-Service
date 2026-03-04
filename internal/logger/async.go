package logger

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
)

// asyncQueue — очередь записей
type asyncQueue struct {
	ch     chan asyncEntry
	done   chan struct{}
	wg     sync.WaitGroup
	closed atomic.Bool
}

type asyncEntry struct {
	handler slog.Handler
	record  slog.Record
}

func (q *asyncQueue) run() {
	defer q.wg.Done()
	for {
		select {
		case e := <-q.ch:
			_ = e.handler.Handle(context.Background(), e.record)
		case <-q.done:
			for {
				select {
				case e := <-q.ch:
					_ = e.handler.Handle(context.Background(), e.record)
				default:
					return
				}
			}
		}
	}
}

// AsyncHandler реализует slog.Handler с асинхронной записью через канал
type AsyncHandler struct {
	inner slog.Handler
	q     *asyncQueue
}

// NewAsyncHandler создаёт асинхронный хендлер и возвращает функцию shutdown
// shutdown доступен только вызывающему
func NewAsyncHandler(inner slog.Handler, bufferSize int) (*AsyncHandler, func()) {
	q := &asyncQueue{
		ch:   make(chan asyncEntry, bufferSize),
		done: make(chan struct{}),
	}
	q.wg.Add(1)
	go q.run()

	h := &AsyncHandler{inner: inner, q: q}

	shutdown := func() {
		q.closed.Store(true)
		close(q.done)
		q.wg.Wait()
	}

	return h, shutdown
}

func (h *AsyncHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *AsyncHandler) Handle(_ context.Context, rec slog.Record) error {
	r := rec.Clone()
	if h.q.closed.Load() {
		_ = h.inner.Handle(context.Background(), r)
		return nil
	}
	select {
	case h.q.ch <- asyncEntry{handler: h.inner, record: r}:
	default:
		_ = h.inner.Handle(context.Background(), r)
	}
	return nil
}

func (h *AsyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &AsyncHandler{inner: h.inner.WithAttrs(attrs), q: h.q}
}

func (h *AsyncHandler) WithGroup(name string) slog.Handler {
	return &AsyncHandler{inner: h.inner.WithGroup(name), q: h.q}
}
