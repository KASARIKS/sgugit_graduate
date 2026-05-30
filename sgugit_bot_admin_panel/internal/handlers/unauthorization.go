package handlers

import (
	"errors"
	"net/http"

	"github.com/kasariks/sgugit_bot_admin_panel/internal/jwtinfo"
)

func UnauthorizationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, errors.New("method not allowed").Error(), http.StatusMethodNotAllowed)
		return
	}

	http.SetCookie(w, jwtinfo.GetDeletedCookie())

	http.Redirect(w, r, "/", http.StatusPermanentRedirect)
}
