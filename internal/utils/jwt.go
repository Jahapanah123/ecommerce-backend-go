package utils

import (
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt"
)

func GetSecretKey() []byte {
	secret := os.Getenv("JWT_TOKEN")

	if secret == "" {
		log.Fatal("JWT_TOKEN not set in environment")
	}

	return []byte(secret)
}

func GenerateToken(userID int64, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	return token.SignedString(GetSecretKey())
}

func ValidateToken(tokenStr string) (*jwt.Token, error) {
	return jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return GetSecretKey(), nil
	})
}
