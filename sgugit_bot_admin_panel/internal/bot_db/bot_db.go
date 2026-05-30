package botdb

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const schema = "CREATE TABLE specialties (" +
	"name TEXT PRIMARY KEY NOT NULL," +
	"subjects_json TEXT NOT NULL" +
	");"

var db *sql.DB

func Init() error {
	dbFileName := "../sgugit_bot/bot_database.db"

	exists := fileExists(dbFileName)

	var err error
	db, err = sql.Open("sqlite", dbFileName)
	if err != nil {
		return err
	}

	if !exists {
		if _, err := db.Exec(schema); err != nil {
			return err
		}
	}

	return nil
}

func fileExists(dbFileName string) bool {
	// Checking for existing
	_, err := os.Stat(dbFileName)
	var exists = true
	if err != nil {
		exists = false
	}

	return exists
}
