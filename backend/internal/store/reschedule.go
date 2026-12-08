package store

import (
	"database/sql"
	"errors"
)

// RescheduleBooking memindahkan booking ke tanggal lain: booking lama dibatalkan, lalu booking baru
// dibuat di tanggal baru (kuota dicek, nomor urut tanggal itu). Semuanya satu transaksi, jadi kalau
// tanggal baru penuh, booking lama tetap aktif. Nomor lama tidak dipakai ulang, sama seperti pembatalan.
func (s *Store) RescheduleBooking(memberID, id int64, newDate, today string) (Booking, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback()

	var serviceID int64
	var date, status string
	err = tx.QueryRow(`SELECT service_id, booking_date, status FROM bookings WHERE id = ? AND member_id = ?`,
		id, memberID).Scan(&serviceID, &date, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	if err != nil {
		return Booking{}, err
	}

	switch {
	case status == "CANCELLED":
		return Booking{}, ErrAlreadyCancelled
	case date < today:
		return Booking{}, ErrBookingInPast
	case date == newDate:
		return Booking{}, ErrSameDate
	}

	if _, err := tx.Exec(`UPDATE bookings SET status = 'CANCELLED' WHERE id = ?`, id); err != nil {
		return Booking{}, err
	}
	newID, err := insertBooking(tx, memberID, serviceID, newDate)
	if err != nil {
		return Booking{}, err
	}
	if err := tx.Commit(); err != nil {
		return Booking{}, err
	}
	return s.GetBooking(memberID, newID)
}
