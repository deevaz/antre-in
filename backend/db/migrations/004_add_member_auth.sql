ALTER TABLE members ADD COLUMN password_hash TEXT;

CREATE TABLE IF NOT EXISTS sessions (
    token      TEXT    PRIMARY KEY,
    member_id  INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    expires_at TEXT    NOT NULL,
    created_at TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);
