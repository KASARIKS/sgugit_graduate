package handlers

import (
	"errors"
	"fmt"
	"net/http"

	botdb "github.com/kasariks/sgugit_bot_admin_panel/internal/bot_db"
)

func DeleteSpecialtyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, errors.New("method not allowed").Error(), http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Query().Get("name") == "" {
		http.Error(w, errors.New("empty name").Error(), http.StatusBadRequest)
		return
	}

	if err := botdb.DeleteSpecialtyByName(r.URL.Query().Get("name")); err != nil {
		http.Error(w, errors.New("error with deleting specialty").Error(), http.StatusBadRequest)
		fmt.Println(err.Error())
		return
	}
}
