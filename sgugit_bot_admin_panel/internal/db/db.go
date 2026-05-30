package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const dbName = "admins.db"

const schema = "CREATE TABLE admins (" +
	"login TEXT PRIMARY KEY NOT NULL," +
	"password TEXT NOT NULL" +
	");"

var db *sql.DB

func Init() error {
	_, err := os.Stat(dbName)
	var install bool
	if err != nil {
		install = true
	}

	db, err = sql.Open("sqlite", dbName)
	if err != nil {
		return err
	}

	if install {
		if _, err := db.Exec(schema); err != nil {
			return err
		}
	}

	return nil
}

func Close() error {
	return db.Close()
}

type Admin struct {
	Login             string
	EncryptedPassword string
}

func GetAdminByLogin(login string) (*Admin, error) {
	row := db.QueryRow("SELECT * FROM admins WHERE login=:login",
		sql.Named("login", login))

	gottenAdmin := &Admin{}
	err := row.Scan(&gottenAdmin.Login, &gottenAdmin.EncryptedPassword)

	return gottenAdmin, err
}
