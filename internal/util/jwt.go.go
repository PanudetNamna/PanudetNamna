package util

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type IUtilJwt interface {
	GenerateJWT(userID string) (string, error)
	ParseJWT(tokenStr string) (*jwt.RegisteredClaims, error)
}

type utilJwt struct {
	jwtKey []byte
}

var _ IUtilJwt = utilJwt{}

func NewUtilJwt(jwtKey []byte) utilJwt {
	return utilJwt{
		jwtKey: jwtKey,
	}
}

func (u utilJwt) GenerateJWT(userID string) (string, error) {
	claims := &jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(u.jwtKey)
}

func (u utilJwt) ParseJWT(tokenStr string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		return u.jwtKey, nil
	})
	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}
