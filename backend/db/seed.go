package db

import (
	"database/sql"
	"embed"
	"sort"
)

//go:embed seeds/*.sql
var seedFS embed.FS

// Seed isi data awal. File seed pakai ON CONFLICT DO UPDATE, jadi aman dijalanin ulang.
func Seed(conn *sql.DB) error {
	files, err := seedFS.ReadDir("seeds")
	if err != nil {
		return err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })

	for _, f := range files {
		content, err := seedFS.ReadFile("seeds/" + f.Name())
		if err != nil {
			return err
		}
		if _, err := conn.Exec(string(content)); err != nil {
			return err
		}
	}
	return nil
}
