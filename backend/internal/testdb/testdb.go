// dipakai di test: database baru di folder sementara, sudah di-migrate dan di-seed
package testdb

import (
	"database/sql"
	"path/filepath"
	"testing"

	"booking-backend/db"
)

func New(t *testing.T) *sql.DB {
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	if err := db.Migrate(conn); err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(conn); err != nil {
		t.Fatal(err)
	}
	return conn
}
