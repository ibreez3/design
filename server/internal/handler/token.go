package handler

import (
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
)

func generateToken(userID int64, role, secret string) (string, error) {
	claims := jwtv5.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":  time.Now().Unix(),
	}
	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
