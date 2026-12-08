package api

import (
	"errors"
	"net/http"

	"booking-backend/internal/store"
)

// maxDaysAhead: booking (dan reschedule) paling jauh 30 hari dari hari ini
const maxDaysAhead = 30

// validateBookingDate dipakai buat booking baru dan reschedule. Balikin pesan error, kosong kalau valid.
func (s *Server) validateBookingDate(date string) string {
	switch {
	case date == "":
		return "Field booking_date wajib diisi"
	case !isValidDate(date):
		return "Format booking_date harus YYYY-MM-DD"
	case date < s.today():
		return "Tanggal booking tidak boleh yang sudah lewat"
	case date > s.now().AddDate(0, 0, maxDaysAhead).Format("2006-01-02"):
		return "Tanggal booking tidak boleh lebih dari 30 hari"
	}
	return ""
}

// PATCH /api/bookings/{id}/reschedule  body: {"booking_date": "YYYY-MM-DD"}
// Balikin booking BARU (kode baru); booking lama jadi CANCELLED.
func (s *Server) rescheduleBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	var req struct {
		BookingDate string `json:"booking_date"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if msg := s.validateBookingDate(req.BookingDate); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	b, err := s.store.RescheduleBooking(memberID(r), id, req.BookingDate, s.today())
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Booking tidak ditemukan")
	case errors.Is(err, store.ErrSameDate):
		writeError(w, http.StatusBadRequest, "Tanggal baru sama dengan tanggal booking sekarang")
	case errors.Is(err, store.ErrAlreadyCancelled):
		writeError(w, http.StatusConflict, "Booking ini sudah dibatalkan")
	case errors.Is(err, store.ErrBookingInPast):
		writeError(w, http.StatusConflict, "Booking yang tanggalnya sudah lewat tidak bisa dipindah")
	case errors.Is(err, store.ErrQuotaFull):
		writeError(w, http.StatusConflict, "Kuota layanan untuk tanggal "+req.BookingDate+" sudah penuh")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, b)
	}
}
