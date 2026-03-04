package repository

import (
	"calendar/internal/domain"
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultQueryLimit = 1000

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *Repository) CreateEvent(ctx context.Context, event domain.Event) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx,
		`INSERT INTO events (user_id, date, text, remind_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		event.UserID, event.Date, event.Text, event.RemindAt,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateEvent(ctx context.Context, event domain.Event) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE events SET date = $1, text = $2, remind_at = $3, 
                  reminded = CASE WHEN $3::timestamptz IS NOT NULL THEN FALSE ELSE reminded END
		 WHERE id = $4 AND user_id = $5`,
		event.Date, event.Text, event.RemindAt, event.ID, event.UserID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFoundEvent
	}
	return nil
}

func (r *Repository) GetEventByDay(ctx context.Context, userID, date string) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, date, text, remind_at, reminded, created_at
		 FROM events
		 WHERE user_id = $1 AND date = $2
		 ORDER BY id
		 LIMIT $3`,
		userID, date, defaultQueryLimit,
	)
	if err != nil {
		return nil, err
	}
	return collectEvents(rows)
}

func (r *Repository) GetEventByWeek(ctx context.Context, userID, dateStr string) ([]domain.Event, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}

	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := date.AddDate(0, 0, -weekday+1)
	sunday := monday.AddDate(0, 0, 6)

	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, date, text, remind_at, reminded, created_at
		 FROM events
		 WHERE user_id = $1 AND date >= $2 AND date <= $3
		 ORDER BY date, id
		 LIMIT $4`,
		userID, monday.Format("2006-01-02"), sunday.Format("2006-01-02"), defaultQueryLimit,
	)
	if err != nil {
		return nil, err
	}
	return collectEvents(rows)
}

func (r *Repository) GetEventByMonth(ctx context.Context, userID, dateStr string) ([]domain.Event, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}

	year, month, _ := date.Date()
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, date.Location())
	lastDay := firstDay.AddDate(0, 1, -1)

	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, date, text, remind_at, reminded, created_at
		 FROM events
		 WHERE user_id = $1 AND date >= $2 AND date <= $3
		 ORDER BY date, id
		 LIMIT $4`,
		userID, firstDay.Format("2006-01-02"), lastDay.Format("2006-01-02"), defaultQueryLimit,
	)
	if err != nil {
		return nil, err
	}
	return collectEvents(rows)
}

func (r *Repository) DeleteEvent(ctx context.Context, userID string, id int) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM events WHERE id = $1 AND user_id = $2`,
		id, userID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFoundEvent
	}
	return nil
}

func (r *Repository) ArchiveOldEvents(ctx context.Context, before time.Time, limit int) (int, error) {
	tag, err := r.pool.Exec(ctx,
		`WITH to_archive AS (
			SELECT id FROM events WHERE date < $1 ORDER BY id LIMIT $2
		),
		inserted AS (
			INSERT INTO events_archive (id, user_id, date, text, remind_at, reminded, created_at)
			SELECT e.id, e.user_id, e.date, e.text, e.remind_at, e.reminded, e.created_at
			FROM events e
			JOIN to_archive ta ON e.id = ta.id
			ON CONFLICT (id) DO NOTHING
			RETURNING id
		)
		DELETE FROM events WHERE id IN (SELECT id FROM to_archive)`,
		before.Format("2006-01-02"), limit,
	)
	if err != nil {
		return 0, err
	}

	return int(tag.RowsAffected()), nil
}

func (r *Repository) GetArchivedEvents(ctx context.Context, userID string) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, date, text, remind_at, reminded, created_at
		 FROM events_archive
		 WHERE user_id = $1
		 ORDER BY date, id
		 LIMIT $2`,
		userID, defaultQueryLimit,
	)
	if err != nil {
		return nil, err
	}
	return collectEvents(rows)
}

func (r *Repository) FetchPendingReminders(ctx context.Context, now time.Time) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, date, text, remind_at, reminded, created_at
		 FROM events
		 WHERE remind_at <= $1 AND reminded = FALSE`,
		now,
	)
	if err != nil {
		return nil, err
	}
	return collectEvents(rows)
}

func (r *Repository) MarkReminded(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE events SET reminded = TRUE WHERE id = $1`,
		id,
	)
	return err
}

func collectEvents(rows pgx.Rows) ([]domain.Event, error) {
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		var d time.Time
		err := rows.Scan(&e.ID, &e.UserID, &d, &e.Text, &e.RemindAt, &e.Reminded, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		e.Date = d.Format("2006-01-02")
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}
