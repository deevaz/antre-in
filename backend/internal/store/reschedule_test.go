package store_test

import (
	"errors"
	"testing"

	"booking-backend/internal/store"
	"booking-backend/internal/testdb"
)

const rescheduleToday = "2026-12-04"

// Reschedule = booking lama dibatalkan, booking baru dibuat di tanggal baru dengan nomor urut tanggal itu.
func TestRescheduleBooking_MovesToNewDate(t *testing.T) {
	s := store.New(testdb.New(t))

	old, err := s.CreateBooking(memberID, expressServiceID, "2026-12-10")
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if _, err := s.CreateBooking(memberID, expressServiceID, "2026-12-11"); err != nil {
		t.Fatalf("CreateBooking tanggal tujuan: %v", err)
	}

	moved, err := s.RescheduleBooking(memberID, old.ID, "2026-12-11", rescheduleToday)
	if err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}
	if moved.ID == old.ID || moved.BookingCode != "EXP-20261211-02" || moved.Status != "CONFIRMED" {
		t.Fatalf("booking baru tidak sesuai: %+v", moved)
	}

	before, err := s.GetBooking(memberID, old.ID)
	if err != nil {
		t.Fatalf("GetBooking lama: %v", err)
	}
	if before.Status != "CANCELLED" {
		t.Fatalf("booking lama status %s, harusnya CANCELLED", before.Status)
	}

	// kuota tanggal lama kembali, kuota tanggal baru berkurang
	assertRemaining(t, s, "2026-12-10", 3)
	assertRemaining(t, s, "2026-12-11", 1)
}

// Kalau tanggal tujuan penuh, booking lama harus tetap aktif (semua di-rollback).
func TestRescheduleBooking_TargetFullKeepsOldBooking(t *testing.T) {
	s := store.New(testdb.New(t))

	old, err := s.CreateBooking(memberID, expressServiceID, "2026-12-10")
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	for i := 0; i < 3; i++ {
		if _, err := s.CreateBooking(memberID, expressServiceID, "2026-12-11"); err != nil {
			t.Fatalf("isi kuota tujuan ke-%d: %v", i+1, err)
		}
	}

	if _, err := s.RescheduleBooking(memberID, old.ID, "2026-12-11", rescheduleToday); !errors.Is(err, store.ErrQuotaFull) {
		t.Fatalf("error %v, harusnya ErrQuotaFull", err)
	}

	b, err := s.GetBooking(memberID, old.ID)
	if err != nil {
		t.Fatalf("GetBooking: %v", err)
	}
	if b.Status != "CONFIRMED" {
		t.Fatalf("booking lama jadi %s, harusnya tetap CONFIRMED", b.Status)
	}
}

func TestRescheduleBooking_Rejections(t *testing.T) {
	s := store.New(testdb.New(t))

	active, err := s.CreateBooking(memberID, expressServiceID, "2026-12-10")
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	cancelled, err := s.CreateBooking(memberID, expressServiceID, "2026-12-10")
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if _, err := s.CancelBooking(memberID, cancelled.ID, rescheduleToday); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	past, err := s.CreateBooking(memberID, expressServiceID, "2026-12-02")
	if err != nil {
		t.Fatalf("CreateBooking tanggal lampau: %v", err)
	}

	cases := []struct {
		name     string
		memberID int64
		id       int64
		newDate  string
		want     error
	}{
		{"bukan miliknya", 2, active.ID, "2026-12-11", store.ErrNotFound},
		{"booking tidak ada", memberID, 999, "2026-12-11", store.ErrNotFound},
		{"sudah dibatalkan", memberID, cancelled.ID, "2026-12-11", store.ErrAlreadyCancelled},
		{"tanggal booking sudah lewat", memberID, past.ID, "2026-12-11", store.ErrBookingInPast},
		{"tanggal sama", memberID, active.ID, "2026-12-10", store.ErrSameDate},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := s.RescheduleBooking(c.memberID, c.id, c.newDate, rescheduleToday); !errors.Is(err, c.want) {
				t.Fatalf("error %v, harusnya %v", err, c.want)
			}
		})
	}
}

func assertRemaining(t *testing.T, s *store.Store, date string, want int) {
	t.Helper()
	services, err := s.ListServices(date)
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if services[0].RemainingQuota != want {
		t.Fatalf("sisa kuota Express %s = %d, harusnya %d", date, services[0].RemainingQuota, want)
	}
}
