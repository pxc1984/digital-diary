// Package auth holds the /api/v1/auth handlers.
package auth

import (
	"errors"
	"net/http"

	"github.com/pxc1984/digital-diary/backend/models/user"
	api "github.com/pxc1984/digital-diary/backend/modules/structs"
	auth_service "github.com/pxc1984/digital-diary/backend/services/auth"
	"github.com/pxc1984/digital-diary/backend/services/context"
)

// Login authenticates an account and returns its JWT.
func Login(ctx *context.Context) {
	var form api.Credentials
	if !ctx.BindJSON(&form) {
		return
	}
	account, err := user.Authenticate(ctx.Req.Context(), form.Login, form.Password)
	if errors.Is(err, user.ErrBadCredentials) {
		ctx.Error(http.StatusUnauthorized, err.Error())
		return
	}
	if errors.Is(err, user.ErrInvalidLogin) || errors.Is(err, user.ErrInvalidPassword) {
		ctx.Error(http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		ctx.ServerError("Login", err)
		return
	}
	token, err := auth_service.IssueToken(account.ID)
	if err != nil {
		ctx.ServerError("Login token", err)
		return
	}
	ctx.JSON(http.StatusOK, api.Token{Token: token})
}

func Register(ctx *context.Context) {
	var form api.Credentials
	if !ctx.BindJSON(&form) {
		return
	}
	account, err := user.Register(ctx.Req.Context(), form.Login, form.Password)
	if errors.Is(err, user.ErrLoginTaken) {
		ctx.Error(http.StatusConflict, err.Error())
		return
	}
	if errors.Is(err, user.ErrInvalidLogin) || errors.Is(err, user.ErrInvalidPassword) {
		ctx.Error(http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		ctx.ServerError("Register", err)
		return
	}
	token, err := auth_service.IssueToken(account.ID)
	if err != nil {
		ctx.ServerError("Register token", err)
		return
	}
	ctx.JSON(http.StatusCreated, api.Token{Token: token})
}
