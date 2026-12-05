package store

import (
	"database/sql"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Member struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (s *Store) GetMember(id int64) (Member, error) {
	var m Member
	err := s.db.QueryRow(`SELECT id, name, email, COALESCE(phone, '') FROM members WHERE id = ?`, id).
		Scan(&m.ID, &m.Name, &m.Email, &m.Phone)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrNotFound
	}
	return m, err
}

func (s *Store) CreateMember(name, email, phone, password string) (Member, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Member{}, err
	}

	res, err := s.db.Exec(`INSERT INTO members (name, email, phone, password_hash) VALUES (?, ?, ?, ?)`,
		name, email, phone, string(hash))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return Member{}, ErrEmailTaken
		}
		return Member{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Member{}, err
	}
	return s.GetMember(id)
}

func (s *Store) Login(email, password string) (Member, error) {
	var m Member
	var hash string
	err := s.db.QueryRow(`SELECT id, name, email, COALESCE(phone, ''), COALESCE(password_hash, '')
		FROM members WHERE email = ?`, email).
		Scan(&m.ID, &m.Name, &m.Email, &m.Phone, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrInvalidCredentials
	}
	if err != nil {
		return m, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return m, ErrInvalidCredentials
	}
	return m, nil
}
