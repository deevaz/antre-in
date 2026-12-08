package api

import (
	"net/http"
	"time"

	"booking-backend/internal/store"
)

type Server struct {
	store *store.Store
	now   func() time.Time // bisa diganti di test
}

func NewServer(s *store.Store) *Server {
	return &Server{store: s, now: time.Now}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth/register", s.register)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.auth(s.logout))
	mux.HandleFunc("GET /api/members/me", s.auth(s.getMe))

	mux.HandleFunc("GET /api/services", s.listServices)
	mux.HandleFunc("POST /api/bookings", s.auth(s.createBooking))
	mux.HandleFunc("GET /api/bookings", s.auth(s.listBookings))
	mux.HandleFunc("GET /api/bookings/{id}", s.auth(s.getBooking))
	mux.HandleFunc("PATCH /api/bookings/{id}/cancel", s.auth(s.cancelBooking))
	mux.HandleFunc("PATCH /api/bookings/{id}/reschedule", s.auth(s.rescheduleBooking))

	mux.HandleFunc("GET /api/docs", docsPage)
	mux.HandleFunc("GET /api/openapi.yaml", openAPIFile)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Endpoint tidak ditemukan")
	})
	return cors(mux)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
