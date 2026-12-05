package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

const SessionDuration = 7 * 24 * time.Hour

func (s *Store) CreateSession(memberID int64, now time.Time) (string, time.Time, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	token := hex.EncodeToString(b)
	expiresAt := now.UTC().Add(SessionDuration).Truncate(time.Second)

	_, err := s.db.Exec(`INSERT INTO sessions (token, member_id, expires_at) VALUES (?, ?, ?)`,
		token, memberID, expiresAt.Format(time.RFC3339))
	return token, expiresAt, err
}

// balikin 0 kalau token nggak ada atau sudah kedaluwarsa
func (s *Store) MemberIDByToken(token string, now time.Time) (int64, error) {
	var id int64
	err := s.db.QueryRow(`SELECT member_id FROM sessions WHERE token = ? AND expires_at > ?`,
		token, now.UTC().Format(time.RFC3339)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
