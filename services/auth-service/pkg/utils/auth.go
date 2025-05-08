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

func CreateToken(userId string, isAdmin bool) (*string, *string, error) {
	accessClaims := customClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			Subject:   userId,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 15)),
		},
		IsAdmin: isAdmin,
	}
	accessTokenJwt := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)

	accessToken, err := accessTokenJwt.SignedString(secretKey)
	if err != nil {
		return nil, nil, err
	}

	refreshClaims := jwt.RegisteredClaims{
		Issuer:    "auth-service-refresh",
		Subject:   userId,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 30)),
	}
	refreshTokenJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refreshTokenJWT.SignedString(secretKey)
	if err != nil {
		return nil, nil, err
	}

	return &accessToken, &refreshToken, nil
}

func ParseJwtToken(tokenString string) (string, bool, error) {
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

func ParseRefreshToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil {
		return "", err
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		return claims.Subject, nil
	}

	return "", errors.New("invalid refresh token")
}
