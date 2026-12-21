package database

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if err := InitializeConfigSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := InitializeProjectSchema(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
