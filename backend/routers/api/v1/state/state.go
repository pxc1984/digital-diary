// Package state holds the /api/v1/state handlers.
package state

import (
	"errors"
	"net/http"

	state_model "github.com/pxc1984/digital-diary/backend/models/state"
	"github.com/pxc1984/digital-diary/backend/modules/diary"
	"github.com/pxc1984/digital-diary/backend/services/context"
)

// Put validates and replaces the authenticated user's raw state document.
func Put(ctx *context.Context) {
	body, value, ok := ctx.BindRawJSON()
	if !ok {
		return
	}
	if err := diary.Validate(value); err != nil {
		ctx.Error(http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := state_model.Upsert(ctx.Req.Context(), context.UserID(ctx.Req), body); err != nil {
		ctx.ServerError("Put state", err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func Get(ctx *context.Context) {
	document, err := state_model.Get(ctx.Req.Context(), context.UserID(ctx.Req))
	if errors.Is(err, state_model.ErrNotFound) {
		ctx.Error(http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		ctx.ServerError("Get state", err)
		return
	}
	ctx.RawJSON(http.StatusOK, []byte(document))
}
