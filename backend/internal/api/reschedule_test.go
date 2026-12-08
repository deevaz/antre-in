package api

import (
	"net/http"
	"testing"

	"booking-backend/internal/store"
)

func TestRescheduleBooking_Success(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)
	doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-10"}`, token)

	rec := doRequest(h, "PATCH", "/api/bookings/1/reschedule", `{"booking_date":"2026-12-11"}`, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, harusnya 200. body: %s", rec.Code, rec.Body.String())
	}
	var moved store.Booking
	decodeData(t, rec, &moved)
	if moved.BookingCode != "EXP-20261211-01" || moved.Status != "CONFIRMED" {
		t.Fatalf("booking baru tidak sesuai: %+v", moved)
	}

	var old store.Booking
	decodeData(t, doRequest(h, "GET", "/api/bookings/1", "", token), &old)
	if old.Status != "CANCELLED" {
		t.Fatalf("booking lama status %s, harusnya CANCELLED", old.Status)
	}

	// booking lama sudah dibatalkan, jadi tidak bisa di-reschedule lagi
	if again := doRequest(h, "PATCH", "/api/bookings/1/reschedule", `{"booking_date":"2026-12-12"}`, token); again.Code != http.StatusConflict {
		t.Fatalf("reschedule booking yang sudah dibatalkan status %d, harusnya 409", again.Code)
	}
}

func TestRescheduleBooking_StatusCodes(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)
	doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-10"}`, token)
	for i := 0; i < 3; i++ {
		doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-12"}`, token)
	}

	cases := []struct {
		name, path, body, token string
		wantStatus              int
	}{
		{"tanpa login", "/api/bookings/1/reschedule", `{"booking_date":"2026-12-11"}`, "", 401},
		{"body bukan json", "/api/bookings/1/reschedule", `halo`, token, 400},
		{"tanggal kosong", "/api/bookings/1/reschedule", `{}`, token, 400},
		{"format tanggal salah", "/api/bookings/1/reschedule", `{"booking_date":"11/12/2026"}`, token, 400},
		{"tanggal lewat", "/api/bookings/1/reschedule", `{"booking_date":"2026-12-01"}`, token, 400},
		{"tanggal sama", "/api/bookings/1/reschedule", `{"booking_date":"2026-12-10"}`, token, 400},
		{"id bukan angka", "/api/bookings/abc/reschedule", `{"booking_date":"2026-12-11"}`, token, 400},
		{"booking tidak ada", "/api/bookings/999/reschedule", `{"booking_date":"2026-12-11"}`, token, 404},
		{"tanggal tujuan penuh", "/api/bookings/1/reschedule", `{"booking_date":"2026-12-12"}`, token, 409},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doRequest(h, "PATCH", c.path, c.body, c.token)
			if rec.Code != c.wantStatus {
				t.Fatalf("status %d, harusnya %d. body: %s", rec.Code, c.wantStatus, rec.Body.String())
			}
		})
	}
}
