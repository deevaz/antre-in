package store

import (
	"database/sql"
	"errors"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrQuotaFull          = errors.New("quota full")
	ErrAlreadyCancelled   = errors.New("already cancelled")
	ErrBookingInPast      = errors.New("booking date has passed")
	ErrSameDate           = errors.New("new date is the same as current date")
	ErrEmailTaken         = errors.New("email taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}
