package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func AddContestListHandler(w http.ResponseWriter, r *http.Request) {
	// Allow only POST
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form. 10 MB max memory for parsing.
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "cannot parse form", http.StatusBadRequest)
		fmt.Println(err.Error())
		return
	}

	// Retrieve file from "file" field
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file not provided", http.StatusBadRequest)
		fmt.Println(err.Error())
		return
	}
	defer file.Close()

	// Optional specialty name
	specialty := r.FormValue("specialty")
	if specialty == "" {
		specialty = "UnknownSpecialty"
	}

	// Just save directory path for specialty
	dir := filepath.Join("../sgugit_bot/specialties_contests", specialty)

	// Create or truncate the file
	dstPath := filepath.Join(dir, fileHeader.Filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "cannot save file", http.StatusInternalServerError)
		fmt.Println(err.Error())
		return
	}
	defer dst.Close()

	// Copy uploaded file to created(or truncated) file
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "cannot write file", http.StatusInternalServerError)
		fmt.Println(err.Error())
		return
	}

	// Success response
	fmt.Fprintf(w, "File uploaded successfully to: %s", dstPath)
}
