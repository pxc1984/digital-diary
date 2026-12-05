// Package auth issues and verifies diary JWTs.
package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
)

// ErrInvalidToken covers malformed, expired, or incorrectly signed JWTs.
var ErrInvalidToken = errors.New("invalid token")

// ParseToken verifies an HS256 JWT and returns its numeric subject.
func ParseToken(value string) (int64, error) {
	if setting.JWTSecret == "" {
		return 0, ErrInvalidToken
	}
	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(
		value,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}
			return []byte(setting.JWTSecret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, ErrInvalidToken
	}
	return userID, nil
}

func IssueToken(userID int64) (string, error) {
	if setting.JWTSecret == "" {
		return "", errors.New("JWT_SECRET is required")
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(setting.JWTTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(setting.JWTSecret))
}
