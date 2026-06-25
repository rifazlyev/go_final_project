package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const SCHEMA = `CREATE TABLE IF NOT EXISTS scheduler (
				    id      INTEGER PRIMARY KEY AUTOINCREMENT,
					date    CHAR(8) NOT NULL DEFAULT '',
					title   VARCHAR NOT NULL,
					comment   TEXT DEFAULT '',	
					repeat VARCHAR(128));

CREATE INDEX IF NOT EXISTS idx_date ON scheduler (date);`

var DB *sql.DB

func Init(dbFile string) error {
	var err error
	exist := isFileExist(dbFile)

	if DB, err = sql.Open("sqlite", dbFile); err != nil {
		return err
	}

	if !exist {
		_, err = DB.Exec(SCHEMA)
		if err != nil {
			_ = DB.Close()
			return err
		}
	}

	return nil
}

func isFileExist(dbFile string) bool {
	if _, err := os.Stat(dbFile); err != nil {
		return false
	}
	return true
}

func Close() error {
	return DB.Close()
}
