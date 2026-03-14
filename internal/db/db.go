package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func New(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &DB{db}, nil
}

func (d *DB) Init() error {
	_, err := d.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		login TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	)`)
	if err != nil {
		return err
	}

	_, err = d.Exec(`CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session TEXT UNIQUE NOT NULL,
		user_id INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		FOREIGN KEY(user_id) REFERENCES users(id)
	)`)
	if err != nil {
		return err
	}

	_, err = d.Exec(`CREATE TABLE IF NOT EXISTS object_users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		registration TEXT NOT NULL,
		name TEXT NOT NULL,
		password TEXT,
		salt TEXT,
		user_type_id INTEGER DEFAULT 0,
		begin_time INTEGER DEFAULT 0,
		end_time INTEGER DEFAULT 0,
		image_timestamp INTEGER DEFAULT 0,
		last_access INTEGER DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`)
	if err != nil {
		return err
	}

	var count int
	d.QueryRow("SELECT COUNT(*) FROM users WHERE login = 'admin'").Scan(&count)
	if count == 0 {
		_, err = d.Exec("INSERT INTO users (login, password) VALUES (?, ?)", "admin", "$2a$10$12345678901234567890123456789012345678901234567890123456")
		if err != nil {
			return err
		}
	}

	return nil
}
