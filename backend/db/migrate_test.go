package db

import (
	"path/filepath"
	"testing"
)

func TestMigrateAndSeedCanRunTwice(t *testing.T) {
	conn, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	for i := 0; i < 2; i++ {
		if err := Migrate(conn); err != nil {
			t.Fatalf("migrate ke-%d: %v", i+1, err)
		}
		if err := Seed(conn); err != nil {
			t.Fatalf("seed ke-%d: %v", i+1, err)
		}
	}

	files, _ := filepath.Glob("migrations/*.sql")
	want := map[string]int{"schema_migrations": len(files), "members": 1, "services": 3}
	for table, n := range want {
		var got int
		if err := conn.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&got); err != nil {
			t.Fatalf("hitung %s: %v", table, err)
		}
		if got != n {
			t.Errorf("%s ada %d baris, harusnya %d", table, got, n)
		}
	}
}
