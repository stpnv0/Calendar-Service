package main

import (
	"calendar/internal/config"
	"calendar/internal/logger"
	"calendar/internal/repository"
	"calendar/internal/sender"
	"calendar/internal/service"
	"calendar/internal/transport/handler"
	"calendar/internal/transport/middleware"
	"calendar/internal/transport/router"
	"calendar/internal/worker"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg := config.MustLoad()

	// logger
	asyncHandler, shutdownLogger := logger.NewAsyncHandler(
		newBaseHandler(cfg.Logger),
		cfg.Logger.BufferSize,
	)
	log := slog.New(asyncHandler)
	slog.SetDefault(log)

	log.Info("starting application")

	pool, err := initDB(cfg.Database)
	if err != nil {
		log.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	// goose migrations
	if err = runMigrations(cfg.Database.DSN()); err != nil {
		log.Error("failed to run migrations", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("database connected and migrations applied")

	// Repository
	repo := repository.NewRepo(pool)

	// Reminder worker
	var reminderWorker *worker.ReminderWorker
	if cfg.Telegram.BotToken != "" {
		tgSender := sender.NewTelegramSender(cfg.Telegram.BotToken)
		reminderWorker = worker.NewReminderWorker(
			repo, tgSender, log,
			cfg.Reminder.Interval,
		)
		reminderWorker.Start()
		log.Info("reminder worker started")
	} else {
		log.Warn("TELEGRAM_BOT_TOKEN not set, reminder worker disabled")
	}

	// Service
	serv := service.NewService(repo, log)

	// Handler
	hand := handler.NewHandler(serv, log)
	r := router.InitRouter(
		hand,
		middleware.RequestID(),
		middleware.LoggingMiddleware(log),
	)

	// Archiver worker
	archiver := worker.NewArchiver(repo, log, cfg.Archiver.Interval, cfg.Archiver.RetainAge)
	archiver.Start()
	log.Info("archiver worker started")

	// HTTP
	httpServer := &http.Server{
		Addr:         cfg.HTTP.Addr(),
		Handler:      r,
		ReadTimeout:  cfg.HTTP.Timeout.Read,
		WriteTimeout: cfg.HTTP.Timeout.Write,
		IdleTimeout:  cfg.HTTP.Timeout.Idle,
	}

	go func() {
		log.Info("http server started", slog.String("addr", cfg.HTTP.Addr()))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = httpServer.Shutdown(ctx); err != nil {
		log.Error("http server shutdown failed", slog.Any("error", err))
	}
	log.Info("http server stopped")

	if reminderWorker != nil {
		reminderWorker.Stop()
		log.Info("reminder worker stopped")
	}

	archiver.Stop()
	log.Info("archiver stopped")

	shutdownLogger()
}

func initDB(cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}
	poolCfg.MaxConns = int32(cfg.MaxOpenConns)
	poolCfg.MinConns = int32(cfg.MaxIdleConns)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return pool, nil
}

func runMigrations(dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer db.Close()

	if err = goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	if err = goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

func newBaseHandler(cfg config.LoggerConfig) slog.Handler {
	opts := &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
	}

	switch cfg.Format {
	case "text":
		return slog.NewTextHandler(os.Stdout, opts)
	default:
		return slog.NewJSONHandler(os.Stdout, opts)
	}
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
