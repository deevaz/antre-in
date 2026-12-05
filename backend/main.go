package main

import (
	"log"
	"net/http"
	"os"

	"booking-backend/db"
	"booking-backend/internal/api"
	"booking-backend/internal/store"
)

// go run .          -> migrate + seed + jalankan server
// go run . migrate  -> migration saja
// go run . seed     -> seeder saja
// go run . reset    -> hapus database lalu migrate + seed dari awal
func main() {
	dbPath := getEnv("DB_PATH", "booking.db")
	port := getEnv("PORT", "8080")

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	if cmd == "reset" {
		os.Remove(dbPath)
		os.Remove(dbPath + "-wal")
		os.Remove(dbPath + "-shm")
	}

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	switch cmd {
	case "migrate":
		must(db.Migrate(conn))
	case "seed":
		must(db.Seed(conn))
	case "reset", "serve":
		must(db.Migrate(conn))
		must(db.Seed(conn))
	default:
		log.Fatal("perintah tidak dikenal: ", cmd)
	}
	log.Println("database siap")

	if cmd != "serve" {
		return
	}

	srv := api.NewServer(store.New(conn))
	log.Println("server jalan di http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, srv.Routes()))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
