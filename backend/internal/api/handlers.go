package api

import (
	"errors"
	"net/http"

	"booking-backend/internal/store"
)

// GET /api/services?date=YYYY-MM-DD (kosong = hari ini)
func (s *Server) listServices(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = s.today()
	}
	if !isValidDate(date) {
		writeError(w, http.StatusBadRequest, "Format date harus YYYY-MM-DD")
		return
	}

	services, err := s.store.ListServices(date)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, services)
}

func (s *Server) createBooking(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServiceID   int64  `json:"service_id"`
		BookingDate string `json:"booking_date"`
	}
	if !readJSON(w, r, &req) {
		return
	}

	switch {
	case req.ServiceID <= 0:
		writeError(w, http.StatusBadRequest, "Field service_id wajib diisi")
		return
	case req.BookingDate == "":
		writeError(w, http.StatusBadRequest, "Field booking_date wajib diisi")
		return
	case !isValidDate(req.BookingDate):
		writeError(w, http.StatusBadRequest, "Format booking_date harus YYYY-MM-DD")
		return
	case req.BookingDate < s.today():
		writeError(w, http.StatusBadRequest, "Tanggal booking tidak boleh yang sudah lewat")
		return
	case req.BookingDate > s.now().AddDate(0, 0, 30).Format("2006-01-02"):
		writeError(w, http.StatusBadRequest, "Tanggal booking tidak boleh lebih dari 30 hari")
		return
	}
	

	b, err := s.store.CreateBooking(memberID(r), req.ServiceID, req.BookingDate)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Layanan tidak ditemukan")
	case errors.Is(err, store.ErrQuotaFull):
		writeError(w, http.StatusConflict, "Kuota layanan untuk tanggal "+req.BookingDate+" sudah penuh")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusCreated, b)
	}
}

func (s *Server) listBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := s.store.ListBookings(memberID(r))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bookings)
}

func (s *Server) getBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	b, err := s.store.GetBooking(memberID(r), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Booking tidak ditemukan")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) cancelBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	b, err := s.store.CancelBooking(memberID(r), id, s.today())
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Booking tidak ditemukan")
	case errors.Is(err, store.ErrAlreadyCancelled):
		writeError(w, http.StatusConflict, "Booking ini sudah dibatalkan")
	case errors.Is(err, store.ErrBookingInPast):
		writeError(w, http.StatusConflict, "Booking yang tanggalnya sudah lewat tidak bisa dibatalkan")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, b)
	}
}
