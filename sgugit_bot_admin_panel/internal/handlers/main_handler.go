package handlers

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kasariks/sgugit_bot_admin_panel/internal/jwtinfo"
)

func MainPageHandler(w http.ResponseWriter, r *http.Request) {
	if isAuthorized(r.Cookies()) == "" {
		http.ServeFile(w, r, "./web/authorization.html")
	} else {
		http.ServeFile(w, r, "./web/admin_panel.html")
	}
}

func UpdateSpecialtyHandler(w http.ResponseWriter, r *http.Request) {
	if isAuthorized(r.Cookies()) == "" {
		http.ServeFile(w, r, "./web/authorization.html")
	} else {
		http.ServeFile(w, r, "./web/update.html")
	}
}

func isAuthorized(cookies []*http.Cookie) string {
	if len(cookies) == 0 {
		return ""
	}

	// Check token
	authCookie := cookies[len(cookies)-1]
	authTokenString := authCookie.Value
	authToken := jwtinfo.ParseToken(authTokenString)
	if authToken == nil {
		return ""
	}

	// Extract login
	claims, ok := authToken.Claims.(jwt.MapClaims)
	if !ok {
		return ""
	}

	authLogin, ok := claims["login"].(string)
	if !ok {
		return ""
	}

	return authLogin
}
