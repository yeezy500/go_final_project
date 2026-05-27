package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL,
    title VARCHAR(128) NOT NULL,
    comment TEXT,
	repeat VARCHAR(128)
);
CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// проверка существования бд и ее инициализация
func Init(dbfile string) error {
	info, err := os.Stat(dbfile)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	needSchema := !exists || info.Size() == 0

	database, err := sql.Open("sqlite", dbfile)
	if err != nil {
		return err
	}

	if needSchema {
		if _, err := database.Exec(schema); err != nil {
			database.Close()
			return err
		}
	}

	db = database
	return nil
}

func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
