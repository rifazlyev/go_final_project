package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	SessionId string
	jwt.RegisteredClaims
}

func checkSumString(sign []byte) string {
	checkSum := sha256.Sum256(sign)
	return hex.EncodeToString(checkSum[:])
}

func GenerateToken(sign []byte) (string, error) {
	sessionId := checkSumString(sign)
	claims := Claims{
		SessionId: sessionId,
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return jwtToken.SignedString(sign)
}

func TokenIsValid(token string, sign []byte) bool {
	sessionId := checkSumString(sign)
	claims := Claims{}

	jwtToken, err := jwt.ParseWithClaims(token, &claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("incorrect sign method")
		}
		return sign, nil
	})

	if err != nil || !jwtToken.Valid || sessionId != claims.SessionId {
		return false
	}

	return true
}
