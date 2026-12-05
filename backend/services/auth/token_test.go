package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssueTokenUsesHS256SubjectAndConfiguredTTL(t *testing.T) {
	setting.JWTSecret = "token-test-secret"
	setting.JWTTTL = 2 * time.Hour
	before := time.Now()
	value, err := IssueToken(42)
	require.NoError(t, err)

	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(value, claims, func(token *jwt.Token) (any, error) {
		return []byte(setting.JWTSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	require.NoError(t, err)
	assert.True(t, token.Valid)
	assert.Equal(t, jwt.SigningMethodHS256.Alg(), token.Method.Alg())
	assert.Equal(t, "42", claims.Subject)
	assert.WithinDuration(t, before.Add(2*time.Hour), claims.ExpiresAt.Time, 2*time.Second)

	userID, err := ParseToken(value)
	require.NoError(t, err)
	assert.Equal(t, int64(42), userID)
}

func TestIssueTokenRequiresSecret(t *testing.T) {
	setting.JWTSecret = ""
	_, err := IssueToken(1)
	assert.Error(t, err)
}

func TestParseTokenRejectsInvalidCredentials(t *testing.T) {
	setting.JWTSecret = "token-test-secret"
	setting.JWTTTL = time.Hour
	wrongSecret := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	signedWithWrongSecret, err := wrongSecret.SignedString([]byte("wrong-secret"))
	require.NoError(t, err)
	withoutExpiration := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "1"})
	signedWithoutExpiration, err := withoutExpiration.SignedString([]byte(setting.JWTSecret))
	require.NoError(t, err)
	invalidSubject := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: "not-a-number", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	signedInvalidSubject, err := invalidSubject.SignedString([]byte(setting.JWTSecret))
	require.NoError(t, err)
	noneToken := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	signedNone, err := noneToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	for _, value := range []string{"", "broken", signedWithWrongSecret, signedWithoutExpiration, signedInvalidSubject, signedNone} {
		_, err := ParseToken(value)
		assert.ErrorIs(t, err, ErrInvalidToken)
	}
}
