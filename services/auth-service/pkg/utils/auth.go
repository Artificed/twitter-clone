package utils

import (
	"errors"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte(config.GetInstance().JwtSecretKey)

type customClaims struct {
	jwt.RegisteredClaims
	IsAdmin bool `json:"isadmin"`
}

func CreateToken(userId string, isAdmin bool) (*string, error) {
	claims := customClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			Subject:   userId,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
		},
		IsAdmin: isAdmin,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return nil, err
	}

	return &tokenString, nil
}

func ParseToken(tokenString string) (string, bool, error) {
	token, err := jwt.ParseWithClaims(tokenString, &customClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil {
		return "", false, err
	}

	if claims, ok := token.Claims.(*customClaims); ok && token.Valid {
		return claims.Subject, claims.IsAdmin, nil
	}

	return "", false, errors.New("invalid token")
}
