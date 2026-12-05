package mcprouter

import (
	"context"
	"errors"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pxc1984/digital-diary/backend/models/user"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/pxc1984/digital-diary/backend/services/auth"
)

func login(ctx context.Context, _ *sdk.CallToolRequest, input loginInput) (*sdk.CallToolResult, any, error) {
	account, err := user.Authenticate(ctx, input.Login, input.Password)
	if err != nil {
		if credentialErrorCode(err) == "internal" {
			return errorResult("internal", "authentication is unavailable"), nil, nil
		}
		return errorResult("invalid_credentials", "invalid login or password"), nil, nil
	}
	token, err := auth.IssueToken(account.ID)
	if err != nil {
		return errorResult("internal", "could not issue access token"), nil, nil
	}
	return nil, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int64(setting.JWTTTL.Seconds()),
	}, nil
}

func credentialErrorCode(err error) string {
	if errors.Is(err, user.ErrBadCredentials) || errors.Is(err, user.ErrInvalidLogin) || errors.Is(err, user.ErrInvalidPassword) {
		return "invalid_credentials"
	}
	return "internal"
}
