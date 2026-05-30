package jwtinfo

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const jwtKey = "234r9oip-u7edrfg908u34r8i9ju2rfesgi8juo9"
const jwtExistingTimeMinutes = 15

func ParseToken(tokenString string) *jwt.Token {
	parsedToken, _ := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return []byte(jwtKey), nil
	})

	return parsedToken
}

func GetCookieWithJwtByLogin(login string) (*http.Cookie, error) {
	signedToken, err := getSignedToken(login)
	if err != nil {
		return nil, err
	}

	cookie := &http.Cookie{
		Name:     "jwtToken",
		Value:    signedToken,
		Expires:  time.Now().Add(time.Minute * jwtExistingTimeMinutes),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	}

	return cookie, nil
}

func getSignedToken(login string) (string, error) {
	claims := jwt.MapClaims{
		"login": login,
		"exp":   time.Now().Add(time.Minute * jwtExistingTimeMinutes).Unix(),
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := jwtToken.SignedString([]byte(jwtKey))
	return signedToken, err
}

func GetDeletedCookie() *http.Cookie {
	cookie := &http.Cookie{
		Name:     "jwtToken",
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	}

	return cookie
}
