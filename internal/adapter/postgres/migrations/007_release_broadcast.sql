ALTER TABLE users DROP COLUMN release_note;

CREATE TABLE release_broadcast (
    body_sha TEXT PRIMARY KEY,
    sent_at TIMESTAMPTZ NOT NULL
);
