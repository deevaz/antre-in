-- code dipakai sebagai awalan kode booking (EXP-20261210-01)
CREATE TABLE IF NOT EXISTS services (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    code        TEXT    NOT NULL UNIQUE,
    name        TEXT    NOT NULL,
    price       INTEGER NOT NULL CHECK (price >= 0),
    daily_quota INTEGER NOT NULL CHECK (daily_quota > 0)
);
