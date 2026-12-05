-- booking_date disimpan TEXT format YYYY-MM-DD (bisa dibandingkan langsung sebagai string)
-- UNIQUE (service_id, booking_date, seq_no) = pengaman terakhir agar nomor urut tidak dobel
CREATE TABLE IF NOT EXISTS bookings (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    booking_code TEXT    NOT NULL UNIQUE,
    member_id    INTEGER NOT NULL REFERENCES members(id),
    service_id   INTEGER NOT NULL REFERENCES services(id),
    booking_date TEXT    NOT NULL,
    seq_no       INTEGER NOT NULL CHECK (seq_no > 0),
    status       TEXT    NOT NULL DEFAULT 'CONFIRMED' CHECK (status IN ('CONFIRMED', 'CANCELLED')),
    created_at   TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (service_id, booking_date, seq_no)
);

CREATE INDEX IF NOT EXISTS idx_bookings_member       ON bookings(member_id);
CREATE INDEX IF NOT EXISTS idx_bookings_service_date ON bookings(service_id, booking_date);
