package setting

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadRequiresJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	assert.Error(t, Load())
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "DEBUG")
	t.Setenv("DB_TYPE", "postgres")
	t.Setenv("DB_DSN", "postgres://localhost/diary")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_TTL", "1h30m")

	require.NoError(t, Load())
	assert.Equal(t, "127.0.0.1:9090", HTTPAddr())
	assert.Equal(t, "postgres", DBType)
	assert.Equal(t, "postgres://localhost/diary", DBDSN)
	assert.Equal(t, "test-secret", JWTSecret)
	assert.Equal(t, 90*time.Minute, JWTTTL)
}

func TestLoadDefaultsJWTTTL(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_TTL", "")
	require.NoError(t, Load())
	assert.Equal(t, 720*time.Hour, JWTTTL)
}

func TestLoadRejectsInvalidJWTTTL(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	for _, ttl := range []string{"tomorrow", "0s", "-1h"} {
		t.Setenv("JWT_TTL", ttl)
		assert.Error(t, Load())
	}
}
