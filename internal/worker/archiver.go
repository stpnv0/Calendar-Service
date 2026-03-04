package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const archiveBatchSize = 1000

type ArchiverRepo interface {
	ArchiveOldEvents(ctx context.Context, before time.Time, limit int) (int, error)
}

type Archiver struct {
	repo      ArchiverRepo
	interval  time.Duration
	retainAge time.Duration
	logger    *slog.Logger
	done      chan struct{}
	wg        sync.WaitGroup
}

func NewArchiver(repo ArchiverRepo, logger *slog.Logger, interval, retainAge time.Duration) *Archiver {
	return &Archiver{
		repo:      repo,
		interval:  interval,
		retainAge: retainAge,
		logger:    logger,
		done:      make(chan struct{}),
	}
}

// Start - запускает воркер в отдельной горутине
func (a *Archiver) Start() {
	a.wg.Add(1)
	go a.run()
}

func (a *Archiver) run() {
	defer a.wg.Done()
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	for {
		select {
		case <-a.done:
			return
		case <-ticker.C:
			a.archive()
		}
	}
}

func (a *Archiver) archive() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	before := time.Now().Add(-a.retainAge)

	total := 0
	for {
		count, err := a.repo.ArchiveOldEvents(ctx, before, archiveBatchSize)
		if err != nil {
			a.logger.Error("archiver failed", slog.Any("error", err))
			return
		}
		total += count
		if count < archiveBatchSize {
			break
		}
	}

	if total > 0 {
		a.logger.Info("events archived", slog.Int("count", total))
	}
}

func (a *Archiver) Stop() {
	close(a.done)
	a.wg.Wait()
}
