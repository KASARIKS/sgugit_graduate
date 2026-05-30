package handlers

import (
	"errors"
	"net/http"
	"strings"

	botdb "github.com/kasariks/sgugit_bot_admin_panel/internal/bot_db"
)

func AddSpecialtyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, errors.New("method not allowed").Error(), http.StatusMethodNotAllowed)
		return
	}

	switch r.Header.Get("Content-Type") {
	case "application/x-www-form-urlencoded":
		formAddSpecialty(w, r)
	default:
		http.Error(w, errors.New("unsupported Content-Type"+r.Header.Get("Content-Type")).Error(), http.StatusBadRequest)
		return
	}
}

func formAddSpecialty(w http.ResponseWriter, r *http.Request) {
	name := r.PostFormValue("name")
	if len(name) < 2 {
		http.Error(w, errors.New("too short name").Error(), http.StatusBadRequest)
	}

	subjects_string := r.PostFormValue("subjects") // subjects splited by common
	if len(subjects_string) < 2 {
		http.Error(w, errors.New("too short subject list").Error(), http.StatusBadRequest)
	}

	subjects := strings.Split(subjects_string, ",")

	if err := botdb.AddSpecialty(botdb.Specialty{
		Name: name,
		Subjects: botdb.Subjects{
			Subjects: subjects,
		},
	}); err != nil {
		http.Error(w, errors.New("error with adding specialty").Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusPermanentRedirect)
}
