package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"booking-backend/internal/store"
)

type ctxKey string

const memberKey ctxKey = "memberID"

// auth: endpoint wajib kirim header "Authorization: Bearer <token>"
func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" {
			writeError(w, http.StatusUnauthorized, "Silakan login terlebih dahulu")
			return
		}
		memberID, err := s.store.MemberIDByToken(token, s.now())
		if err != nil {
			serverError(w, err)
			return
		}
		if memberID == 0 {
			writeError(w, http.StatusUnauthorized, "Sesi sudah berakhir, silakan login lagi")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), memberKey, memberID)))
	}
}

func memberID(r *http.Request) int64 {
	return r.Context().Value(memberKey).(int64)
}

type authResponse struct {
	Token     string       `json:"token"`
	ExpiresAt string       `json:"expires_at"`
	Member    store.Member `json:"member"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)

	switch {
	case req.Name == "":
		writeError(w, http.StatusBadRequest, "Nama wajib diisi")
		return
	case !strings.Contains(req.Email, "@"):
		writeError(w, http.StatusBadRequest, "Format email tidak valid")
		return
	case len(req.Password) < 8:
		writeError(w, http.StatusBadRequest, "Password minimal 8 karakter")
		return
	}

	m, err := s.store.CreateMember(req.Name, req.Email, req.Phone, req.Password)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "Email sudah terdaftar, silakan login")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	s.sendToken(w, m, http.StatusCreated)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "Email dan password wajib diisi")
		return
	}

	m, err := s.store.Login(strings.ToLower(strings.TrimSpace(req.Email)), req.Password)
	if errors.Is(err, store.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "Email atau password salah")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	s.sendToken(w, m, http.StatusOK)
}

func (s *Server) sendToken(w http.ResponseWriter, m store.Member, status int) {
	token, expiresAt, err := s.store.CreateSession(m.ID, s.now())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, status, authResponse{Token: token, ExpiresAt: expiresAt.Format(time.RFC3339), Member: m})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err := s.store.DeleteSession(token); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nil)
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	m, err := s.store.GetMember(memberID(r))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}
