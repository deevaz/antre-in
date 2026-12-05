package api

import (
	"net/http"
	"testing"
	"time"

	"booking-backend/internal/store"
)

func TestProtectedEndpointsNeedLogin(t *testing.T) {
	h := newTestServer(t).Routes()

	cases := []struct{ method, path string }{
		{"GET", "/api/members/me"},
		{"GET", "/api/bookings"},
		{"POST", "/api/bookings"},
		{"GET", "/api/bookings/1"},
		{"PATCH", "/api/bookings/1/cancel"},
		{"POST", "/api/auth/logout"},
	}
	for _, c := range cases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			if rec := doRequest(h, c.method, c.path, "", ""); rec.Code != http.StatusUnauthorized {
				t.Fatalf("tanpa token status %d, harusnya 401", rec.Code)
			}
			if rec := doRequest(h, c.method, c.path, "", "token-ngawur"); rec.Code != http.StatusUnauthorized {
				t.Fatalf("token ngawur status %d, harusnya 401", rec.Code)
			}
		})
	}

	// daftar layanan tetap publik
	if rec := doRequest(h, "GET", "/api/services", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("layanan tanpa login status %d, harusnya 200", rec.Code)
	}
}

func TestRegister_ThenCanUseToken(t *testing.T) {
	h := newTestServer(t).Routes()

	body := `{"name":"Sari Dewi","email":" Sari@Example.com ","phone":"081298765432","password":"rahasia123"}`
	rec := doRequest(h, "POST", "/api/auth/register", body, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status %d, harusnya 201. body: %s", rec.Code, rec.Body.String())
	}
	var res authResponse
	decodeData(t, rec, &res)
	if res.Token == "" || res.Member.Email != "sari@example.com" {
		t.Fatalf("response register tidak sesuai: %+v", res)
	}

	var me store.Member
	decodeData(t, doRequest(h, "GET", "/api/members/me", "", res.Token), &me)
	if me.Name != "Sari Dewi" {
		t.Fatalf("profil %+v, harusnya Sari Dewi", me)
	}

	// login ulang pakai email huruf besar tetap bisa (email dinormalisasi)
	login(t, h, "SARI@example.com", "rahasia123")
}

func TestRegister_Validation(t *testing.T) {
	h := newTestServer(t).Routes()

	cases := []struct {
		name, body string
		wantStatus int
	}{
		{"bukan json", `halo`, 400},
		{"nama kosong", `{"name":"","email":"a@b.co","password":"rahasia123"}`, 400},
		{"email ngawur", `{"name":"A","email":"bukan-email","password":"rahasia123"}`, 400},
		{"password pendek", `{"name":"A","email":"a@b.co","password":"123"}`, 400},
		{"email sudah dipakai", `{"name":"A","email":"budi@example.com","password":"rahasia123"}`, 409},
		{"tanpa no hp boleh", `{"name":"A","email":"a@b.co","password":"rahasia123"}`, 201},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doRequest(h, "POST", "/api/auth/register", c.body, "")
			if rec.Code != c.wantStatus {
				t.Fatalf("status %d, harusnya %d. body: %s", rec.Code, c.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestLogin_WrongCredentials(t *testing.T) {
	h := newTestServer(t).Routes()

	cases := []struct {
		name, body string
		wantStatus int
	}{
		{"field kosong", `{"email":"","password":""}`, 400},
		{"password salah", `{"email":"budi@example.com","password":"salah12345"}`, 401},
		{"email tidak terdaftar", `{"email":"siapa@example.com","password":"password123"}`, 401},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := doRequest(h, "POST", "/api/auth/login", c.body, ""); rec.Code != c.wantStatus {
				t.Fatalf("status %d, harusnya %d", rec.Code, c.wantStatus)
			}
		})
	}
}

func TestLogout_InvalidatesToken(t *testing.T) {
	h := newTestServer(t).Routes()
	token := login(t, h, demoEmail, demoPassword)

	if rec := doRequest(h, "POST", "/api/auth/logout", "", token); rec.Code != http.StatusOK {
		t.Fatalf("logout status %d, harusnya 200", rec.Code)
	}
	if rec := doRequest(h, "GET", "/api/members/me", "", token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("pakai token setelah logout status %d, harusnya 401", rec.Code)
	}
}

func TestSessionExpires(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Routes()
	token := login(t, h, demoEmail, demoPassword)

	srv.now = func() time.Time { return fixedNow.Add(store.SessionDuration + time.Minute) }
	if rec := doRequest(h, "GET", "/api/members/me", "", token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token kedaluwarsa status %d, harusnya 401", rec.Code)
	}
}

// Member A nggak boleh lihat / batalin booking member B.
func TestMemberCannotAccessOthersBooking(t *testing.T) {
	h := newTestServer(t).Routes()
	budi := login(t, h, demoEmail, demoPassword)
	doRequest(h, "POST", "/api/bookings", `{"service_id":1,"booking_date":"2026-12-10"}`, budi)

	reg := doRequest(h, "POST", "/api/auth/register",
		`{"name":"Sari","email":"sari@example.com","password":"rahasia123"}`, "")
	var sari authResponse
	decodeData(t, reg, &sari)

	if rec := doRequest(h, "GET", "/api/bookings/1", "", sari.Token); rec.Code != http.StatusNotFound {
		t.Fatalf("lihat booking orang lain status %d, harusnya 404", rec.Code)
	}
	if rec := doRequest(h, "PATCH", "/api/bookings/1/cancel", "", sari.Token); rec.Code != http.StatusNotFound {
		t.Fatalf("batalin booking orang lain status %d, harusnya 404", rec.Code)
	}

	var list []store.Booking
	decodeData(t, doRequest(h, "GET", "/api/bookings", "", sari.Token), &list)
	if len(list) != 0 {
		t.Fatalf("riwayat Sari berisi %d booking, harusnya kosong", len(list))
	}
}
