package store_test

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"

	"booking-backend/internal/store"
	"booking-backend/internal/testdb"
)

const (
	memberID         = 1
	expressServiceID = 1 // EXP, kuota 3 (dari seeder)
	regularServiceID = 2 // REG
	testDate         = "2026-12-10"
)

func TestMakeBookingCode(t *testing.T) {
	got := store.MakeBookingCode("EXP", "2026-12-03", 1)
	if got != "EXP-20261203-01" {
		t.Fatalf("dapat %q, harusnya EXP-20261203-01", got)
	}
}

// 10 booking Express barengan, kuota 3 -> harus tepat 3 sukses (01, 02, 03)
func TestCreateBooking_ConcurrentRespectsQuotaAndSequence(t *testing.T) {
	s := store.New(testdb.New(t))
	const attempts = 10

	var wg sync.WaitGroup
	var mu sync.Mutex
	var codes []string
	rejected := 0

	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, err := s.CreateBooking(memberID, expressServiceID, testDate)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				codes = append(codes, b.BookingCode)
			case errors.Is(err, store.ErrQuotaFull):
				rejected++
			default:
				t.Errorf("error tak terduga: %v", err)
			}
		}()
	}
	wg.Wait()

	sort.Strings(codes)
	want := []string{"EXP-20261210-01", "EXP-20261210-02", "EXP-20261210-03"}
	if strings.Join(codes, ",") != strings.Join(want, ",") {
		t.Fatalf("kode booking %v, harusnya %v", codes, want)
	}
	if rejected != attempts-3 {
		t.Fatalf("ditolak %d, harusnya %d", rejected, attempts-3)
	}
}

func TestCreateBooking_SequenceResetsPerDateAndService(t *testing.T) {
	s := store.New(testdb.New(t))

	cases := []struct {
		serviceID int64
		date      string
		wantCode  string
	}{
		{expressServiceID, "2026-12-10", "EXP-20261210-01"},
		{expressServiceID, "2026-12-10", "EXP-20261210-02"},
		{expressServiceID, "2026-12-11", "EXP-20261211-01"}, // tanggal beda -> mulai dari 01 lagi
		{regularServiceID, "2026-12-10", "REG-20261210-01"}, // layanan beda -> mulai dari 01 lagi
	}
	for _, c := range cases {
		b, err := s.CreateBooking(memberID, c.serviceID, c.date)
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		if b.BookingCode != c.wantCode {
			t.Fatalf("dapat %s, harusnya %s", b.BookingCode, c.wantCode)
		}
	}
}

func TestCreateBooking_UnknownService(t *testing.T) {
	s := store.New(testdb.New(t))
	_, err := s.CreateBooking(memberID, 999, testDate)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("error %v, harusnya ErrNotFound", err)
	}
}

func TestListServices_RemainingQuotaDecreases(t *testing.T) {
	s := store.New(testdb.New(t))

	if _, err := s.CreateBooking(memberID, expressServiceID, testDate); err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}

	services, err := s.ListServices(testDate)
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if services[0].RemainingQuota != 2 {
		t.Fatalf("sisa kuota Express %d, harusnya 2", services[0].RemainingQuota)
	}

	// tanggal lain kuotanya masih penuh
	other, err := s.ListServices("2026-12-11")
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if other[0].RemainingQuota != 3 {
		t.Fatalf("sisa kuota tanggal lain %d, harusnya 3", other[0].RemainingQuota)
	}
}

// Nomor yang sudah dibatalkan nggak dipakai lagi: batal 01 -> booking baru dapat 02.
func TestCancelBooking_SequenceNotReused(t *testing.T) {
	s := store.New(testdb.New(t))

	first, err := s.CreateBooking(memberID, expressServiceID, testDate)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if _, err := s.CancelBooking(memberID, first.ID, "2026-12-04"); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	next, err := s.CreateBooking(memberID, expressServiceID, testDate)
	if err != nil {
		t.Fatalf("CreateBooking setelah batal: %v", err)
	}
	if next.BookingCode != "EXP-20261210-02" {
		t.Fatalf("kode %s, harusnya EXP-20261210-02 (nomor 01 jangan dipakai ulang)", next.BookingCode)
	}
}

// Setelah batal, kuota yang tadinya penuh bisa dipakai lagi.
func TestCancelBooking_FreesQuotaWhenFull(t *testing.T) {
	s := store.New(testdb.New(t))

	var firstID int64
	for i := 0; i < 3; i++ {
		b, err := s.CreateBooking(memberID, expressServiceID, testDate)
		if err != nil {
			t.Fatalf("CreateBooking ke-%d: %v", i+1, err)
		}
		if i == 0 {
			firstID = b.ID
		}
	}
	if _, err := s.CreateBooking(memberID, expressServiceID, testDate); !errors.Is(err, store.ErrQuotaFull) {
		t.Fatalf("booking ke-4 error %v, harusnya ErrQuotaFull", err)
	}

	if _, err := s.CancelBooking(memberID, firstID, "2026-12-04"); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	b, err := s.CreateBooking(memberID, expressServiceID, testDate)
	if err != nil {
		t.Fatalf("booking setelah batal harusnya bisa: %v", err)
	}
	if b.BookingCode != "EXP-20261210-04" {
		t.Fatalf("kode %s, harusnya EXP-20261210-04", b.BookingCode)
	}
}

func TestGetBooking_OtherMemberCannotSee(t *testing.T) {
	s := store.New(testdb.New(t))

	b, err := s.CreateBooking(memberID, expressServiceID, testDate)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if _, err := s.GetBooking(2, b.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("member lain dapat error %v, harusnya ErrNotFound", err)
	}
}
