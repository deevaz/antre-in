package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Booking struct {
	ID          int64  `json:"id"`
	BookingCode string `json:"booking_code"`
	ServiceID   int64  `json:"service_id"`
	ServiceCode string `json:"service_code"`
	ServiceName string `json:"service_name"`
	Price       int64  `json:"price"`
	BookingDate string `json:"booking_date"`
	SeqNo       int    `json:"seq_no"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

// CreateBooking: cek kuota, ambil nomor urut, lalu insert dalam satu transaksi.
// Koneksi pakai _txlock=immediate, jadi request yang barengan antri satu-satu.
func (s *Store) CreateBooking(memberID, serviceID int64, date string) (Booking, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback()

	id, err := insertBooking(tx, memberID, serviceID, date)
	if err != nil {
		return Booking{}, err
	}
	if err := tx.Commit(); err != nil {
		return Booking{}, err
	}
	return s.GetBooking(memberID, id)
}

// insertBooking: cek kuota, ambil nomor urut, lalu insert. Wajib dipanggil di dalam transaksi
// (dipakai CreateBooking dan RescheduleBooking), jadi aturannya cuma ditulis di satu tempat.
func insertBooking(tx *sql.Tx, memberID, serviceID int64, date string) (int64, error) {
	var code string
	var quota int
	err := tx.QueryRow(`SELECT code, daily_quota FROM services WHERE id = ?`, serviceID).Scan(&code, &quota)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	var used int
	err = tx.QueryRow(`SELECT COUNT(*) FROM bookings WHERE service_id = ? AND booking_date = ? AND status = 'CONFIRMED'`,
		serviceID, date).Scan(&used)
	if err != nil {
		return 0, err
	}
	if used >= quota {
		return 0, ErrQuotaFull
	}

	// MAX ikut ngitung yang CANCELLED, jadi nomor yang sudah dipakai nggak dipakai lagi
	var seq int
	err = tx.QueryRow(`SELECT COALESCE(MAX(seq_no), 0) + 1 FROM bookings WHERE service_id = ? AND booking_date = ?`,
		serviceID, date).Scan(&seq)
	if err != nil {
		return 0, err
	}

	res, err := tx.Exec(`INSERT INTO bookings (booking_code, member_id, service_id, booking_date, seq_no)
		VALUES (?, ?, ?, ?, ?)`, MakeBookingCode(code, date, seq), memberID, serviceID, date, seq)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// kuota otomatis balik karena sisa kuota cuma ngitung yang CONFIRMED
func (s *Store) CancelBooking(memberID, id int64, today string) (Booking, error) {
	b, err := s.GetBooking(memberID, id)
	if err != nil {
		return b, err
	}
	if b.Status == "CANCELLED" {
		return b, ErrAlreadyCancelled
	}
	if b.BookingDate < today {
		return b, ErrBookingInPast
	}

	if _, err := s.db.Exec(`UPDATE bookings SET status = 'CANCELLED' WHERE id = ?`, id); err != nil {
		return b, err
	}
	return s.GetBooking(memberID, id)
}

// contoh: EXP-20261210-01
func MakeBookingCode(serviceCode, date string, seq int) string {
	return fmt.Sprintf("%s-%s-%02d", serviceCode, strings.ReplaceAll(date, "-", ""), seq)
}

const selectBooking = `
	SELECT b.id, b.booking_code, b.service_id, s.code, s.name, s.price,
	       b.booking_date, b.seq_no, b.status, b.created_at
	FROM bookings b
	JOIN services s ON s.id = b.service_id`

func scanBooking(row interface{ Scan(...any) error }) (Booking, error) {
	var b Booking
	err := row.Scan(&b.ID, &b.BookingCode, &b.ServiceID, &b.ServiceCode, &b.ServiceName,
		&b.Price, &b.BookingDate, &b.SeqNo, &b.Status, &b.CreatedAt)
	return b, err
}

func (s *Store) GetBooking(memberID, id int64) (Booking, error) {
	b, err := scanBooking(s.db.QueryRow(selectBooking+` WHERE b.id = ? AND b.member_id = ?`, id, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

func (s *Store) ListBookings(memberID int64) ([]Booking, error) {
	rows, err := s.db.Query(selectBooking+` WHERE b.member_id = ? ORDER BY b.id DESC`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := []Booking{}
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}
