package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwt.RegisteredClaims
	Role string `json:"role"`
}

func CreateToken(jwtSecret string, userId string, role string) (string, error) {

	now := time.Now().UTC()
	exp := now.Add(30 * time.Minute)
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userId,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
		Role: role,
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokS, err := tok.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("sign token failed :%w", err)
	}
	return tokS, nil
}
