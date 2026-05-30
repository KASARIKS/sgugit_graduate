package handlers

import (
	"net/http"
)

func GetStats(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "stats.json")
}

func Init() {
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("css"))))
	http.HandleFunc("/stats", GetStats)

	// Server handlers
	http.HandleFunc("/", MainPageHandler)
	http.HandleFunc("/authorization", AuthorizationHandler)
	http.HandleFunc("/unauthorization", UnauthorizationHandler)
	http.HandleFunc("/getspecialties", GetSpecialtiesHandler)
	http.HandleFunc("/addspecialty", AddSpecialtyHandler)
	http.HandleFunc("/deletespecialty", DeleteSpecialtyHandler)
	http.HandleFunc("/addcontestlist", AddContestListHandler)
	http.HandleFunc("/updatespecialty", UpdateSpecialtyHandler)
}
