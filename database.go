package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func openDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "printer.db")

	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
