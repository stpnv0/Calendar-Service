-- +goose Up

CREATE TABLE events (
    id         SERIAL PRIMARY KEY,
    user_id    TEXT NOT NULL,
    date       DATE NOT NULL,
    text       TEXT NOT NULL,
    remind_at  TIMESTAMPTZ,
    reminded   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_events_user_date ON events (user_id, date);
CREATE INDEX idx_events_remind ON events (remind_at) WHERE reminded = FALSE AND remind_at IS NOT NULL;

CREATE TABLE events_archive (
    id          INT NOT NULL PRIMARY KEY,
    user_id     TEXT NOT NULL,
    date        DATE NOT NULL,
    text        TEXT NOT NULL,
    remind_at   TIMESTAMPTZ,
    reminded    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    archived_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_archive_user ON events_archive (user_id);

-- +goose Down

DROP TABLE IF EXISTS events_archive;
DROP TABLE IF EXISTS events;
