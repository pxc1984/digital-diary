package mcprouter

import (
	"errors"
	"testing"

	"github.com/pxc1984/digital-diary/backend/models/user"
	"github.com/stretchr/testify/assert"
)

func TestCredentialErrorCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "bad credentials", err: user.ErrBadCredentials, want: "invalid_credentials"},
		{name: "invalid login", err: user.ErrInvalidLogin, want: "invalid_credentials"},
		{name: "invalid password", err: user.ErrInvalidPassword, want: "invalid_credentials"},
		{name: "database failure", err: errors.New("database unavailable"), want: "internal"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, credentialErrorCode(test.err))
		})
	}
}
