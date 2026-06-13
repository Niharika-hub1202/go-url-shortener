package database

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Connect() error {
	var err error

	DB, err = sql.Open("sqlite", "./urls.db")

	if err != nil {
		return err
	}

	query := `
	CREATE TABLE IF NOT EXISTS urls(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		original TEXT NOT NULL,
		shortcode TEXT UNIQUE
	);`

	_, err = DB.Exec(query)

	return err
}