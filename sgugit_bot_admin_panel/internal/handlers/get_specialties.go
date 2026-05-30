package handlers

import (
	"errors"
	"fmt"
	"net/http"

	botdb "github.com/kasariks/sgugit_bot_admin_panel/internal/bot_db"
)

func GetSpecialtiesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, errors.New("method not allowed").Error(), http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Query().Get("name") == "" {
		specialties, err := botdb.GetAllSpecialtiesJson(1, 35)
		if err != nil {
			http.Error(w, errors.New("error with getting specialties").Error(), http.StatusInternalServerError)
			fmt.Print(err.Error())
			return
		}

		w.Write(specialties)
	}
}
