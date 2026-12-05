package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"booking-backend/internal/store"
	"booking-backend/internal/testdb"
)

// akun demo dari db/seeds/001_members.sql
const (
	demoEmail    = "budi@example.com"
	demoPassword = "password123"
)

// "hari ini" di test: 4 Des 2026
var fixedNow = time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	srv := NewServer(store.New(testdb.New(t)))
	srv.now = func() time.Time { return fixedNow }
	return srv
}

func doRequest(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func login(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()
	body := `{"email":"` + email + `","password":"` + password + `"}`
	rec := doRequest(h, "POST", "/api/auth/login", body, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s gagal: %d %s", email, rec.Code, rec.Body.String())
	}
	var res struct {
		Data authResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	return res.Data.Token
}

func decodeData(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	var res struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if err := json.Unmarshal(res.Data, dst); err != nil {
		t.Fatalf("decode data: %v", err)
	}
}

func TestStatusCodes(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)

	// urutan penting: booking sukses dibuat dulu, baru detail booking id 1 dicek
	cases := []struct {
		name, method, path, body string
		wantStatus               int
	}{
		{"profil member", "GET", "/api/members/me", "", 200},
		{"list layanan tanpa tanggal", "GET", "/api/services", "", 200},
		{"list layanan dengan tanggal", "GET", "/api/services?date=2026-12-10", "", 200},
		{"tanggal layanan ngawur", "GET", "/api/services?date=10-12-2026", "", 400},
		{"booking sukses", "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-10"}`, 201},
		{"booking hari ini boleh", "POST", "/api/bookings", `{"service_id":2,"booking_date":"2026-12-04"}`, 201},
		{"body bukan json", "POST", "/api/bookings", `halo`, 400},
		{"service_id kosong", "POST", "/api/bookings", `{"booking_date":"2026-12-10"}`, 400},
		{"booking_date kosong", "POST", "/api/bookings", `{"service_id":1}`, 400},
		{"format tanggal salah", "POST", "/api/bookings", `{"service_id":1,"booking_date":"10/12/2026"}`, 400},
		{"tanggal lewat", "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-01"}`, 400},
		{"layanan tidak ada", "POST", "/api/bookings", `{"service_id":999,"booking_date":"2026-12-10"}`, 404},
		{"riwayat booking", "GET", "/api/bookings", "", 200},
		{"detail booking", "GET", "/api/bookings/1", "", 200},
		{"id bukan angka", "GET", "/api/bookings/abc", "", 400},
		{"id nol", "GET", "/api/bookings/0", "", 400},
		{"booking tidak ada", "GET", "/api/bookings/999", "", 404},
		{"batal id bukan angka", "PATCH", "/api/bookings/abc/cancel", "", 400},
		{"batal booking tidak ada", "PATCH", "/api/bookings/999/cancel", "", 404},
		{"endpoint tidak ada", "GET", "/api/apaan", "", 404},
		{"halaman docs", "GET", "/api/docs", "", 200},
		{"file openapi", "GET", "/api/openapi.yaml", "", 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doRequest(h, c.method, c.path, c.body, token)
			if rec.Code != c.wantStatus {
				t.Fatalf("status %d, harusnya %d. body: %s", rec.Code, c.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestCreateBooking_FourthIsRejectedWith409(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)
	body := `{"service_id":1,"booking_date":"2026-12-10"}`

	for i := 1; i <= 3; i++ {
		if rec := doRequest(h, "POST", "/api/bookings", body, token); rec.Code != http.StatusCreated {
			t.Fatalf("booking ke-%d status %d, harusnya 201", i, rec.Code)
		}
	}
	if rec := doRequest(h, "POST", "/api/bookings", body, token); rec.Code != http.StatusConflict {
		t.Fatalf("booking ke-4 status %d, harusnya 409", rec.Code)
	}
}

// Pastikan bentuk JSON-nya konsisten: {success, data, error}
func TestResponseEnvelope(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)

	ok := doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-10"}`, token)
	var okBody struct {
		Success bool          `json:"success"`
		Data    store.Booking `json:"data"`
		Error   *string       `json:"error"`
	}
	if err := json.Unmarshal(ok.Body.Bytes(), &okBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !okBody.Success || okBody.Error != nil || okBody.Data.BookingCode != "EXP-20261210-01" {
		t.Fatalf("response sukses tidak sesuai: %s", ok.Body.String())
	}
	if ct := ok.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type %q, harusnya application/json", ct)
	}

	bad := doRequest(h, "GET", "/api/bookings/999", "", token)
	var badBody struct {
		Success bool    `json:"success"`
		Data    any     `json:"data"`
		Error   *string `json:"error"`
	}
	if err := json.Unmarshal(bad.Body.Bytes(), &badBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if badBody.Success || badBody.Data != nil || badBody.Error == nil {
		t.Fatalf("response error tidak sesuai: %s", bad.Body.String())
	}
}

func TestCORSPreflight(t *testing.T) {
	h := newTestServer(t).Routes()
	rec := doRequest(h, http.MethodOptions, "/api/bookings", "", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, harusnya 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("header CORS tidak ada")
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Fatal("header Authorization belum diizinkan CORS")
	}
}

func TestCancelBooking_ReturnsQuota(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)

	create := doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-10"}`, token)
	var created store.Booking
	decodeData(t, create, &created)

	cancel := doRequest(h, "PATCH", "/api/bookings/1/cancel", "", token)
	if cancel.Code != http.StatusOK {
		t.Fatalf("batal status %d, harusnya 200. body: %s", cancel.Code, cancel.Body.String())
	}
	var cancelled store.Booking
	decodeData(t, cancel, &cancelled)
	if cancelled.Status != "CANCELLED" {
		t.Fatalf("status %s, harusnya CANCELLED", cancelled.Status)
	}

	var services []store.Service
	decodeData(t, doRequest(h, "GET", "/api/services?date=2026-12-10", "", ""), &services)
	if services[0].RemainingQuota != 3 {
		t.Fatalf("sisa kuota setelah batal %d, harusnya kembali 3", services[0].RemainingQuota)
	}

	again := doRequest(h, "PATCH", "/api/bookings/1/cancel", "", token)
	if again.Code != http.StatusConflict {
		t.Fatalf("batal 2x status %d, harusnya 409", again.Code)
	}
}

func TestCancelBooking_PastDateRejected(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Routes()
	token := login(t, h, demoEmail, demoPassword)
	doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-05"}`, token)

	// majuin "hari ini" ke 6 Des -> booking tanggal 5 sudah lewat
	srv.now = func() time.Time { return fixedNow.Add(48 * time.Hour) }
	rec := doRequest(h, "PATCH", "/api/bookings/1/cancel", "", token)
	if rec.Code != http.StatusConflict {
		t.Fatalf("batal booking lewat status %d, harusnya 409", rec.Code)
	}
}
