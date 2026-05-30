package handlers

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/kasariks/sgugit_bot_admin_panel/internal/db"
	"github.com/kasariks/sgugit_bot_admin_panel/internal/jwtinfo"
)

func AuthorizationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, errors.New("method not allowed").Error(), http.StatusMethodNotAllowed)
		return
	}

	switch r.Header.Get("Content-Type") {
	case "application/x-www-form-urlencoded":
		formAuthorization(w, r)
	default:
		http.Error(w, errors.New("unsupported Content-Type"+r.Header.Get("Content-Type")).Error(), http.StatusBadRequest)
		return
	}
}

func formAuthorization(w http.ResponseWriter, r *http.Request) {
	login := r.PostFormValue("login")
	password := r.PostFormValue("password")
	realAdmin, err := db.GetAdminByLogin(login)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, errors.New("there is no such admin").Error(), http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	encryptedPassword := getEncryptedPassword(password)

	if encryptedPassword != realAdmin.EncryptedPassword {
		http.Error(w, errors.New("wrong password").Error(), http.StatusBadRequest)
		return
	}

	cookie, err := jwtinfo.GetCookieWithJwtByLogin(login)
	if err != nil {
		http.Error(w, errors.New("error with authorization").Error(), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, cookie)

	http.Redirect(w, r, "/", http.StatusPermanentRedirect)
}

func getEncryptedPassword(password string) string {
	encryptedPasswordData := sha256.Sum256([]byte(password))
	encryptedPassword := hex.EncodeToString(encryptedPasswordData[:])

	return encryptedPassword
}
