package helpers

import (
	"database/sql"

	_ "modernc.org/sqlite" // Pure-Go SQLite driver (no cgo needed)
	"github.com/sirupsen/logrus"
)

var DB *sql.DB

func OpenDB(databasePath string) error {
	var err error
	// _pragma=busy_timeout: if another program (e.g. a SQLite GUI) holds the file, wait up to 5s instead of failing immediately.
	DB, err = sql.Open("sqlite", "file:"+databasePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}

	// One connection at a time as SQLite accepts a single writer at a time
	DB.SetMaxOpenConns(1)

	return DB.Ping()
}

func CloseDB() {
	err := DB.Close()
	if err != nil {
		logrus.Errorf("error closing db : %s", err.Error())
	}
}
