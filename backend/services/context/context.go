// Package context is the per-request API context.
package context

import (
	"bytes"
	std_context "context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	api "github.com/pxc1984/digital-diary/backend/modules/structs"
)

// MAX_BODY_BYTES is shared by credential and diary JSON endpoints.
const MAX_BODY_BYTES = 12 * 1024 * 1024

// Context wraps a request and its response writer.
type Context struct {
	Resp http.ResponseWriter
	Req  *http.Request
}

// Handler is a route handler taking the API context.
type Handler func(*Context)

// ServeHTTP lets a Handler be mounted on chi directly.
func (handler Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	handler(&Context{Resp: w, Req: r})
}

// JSON writes v as a JSON response.
func (ctx *Context) JSON(status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		ctx.ServerError("encode json", err)
		return
	}
	ctx.Resp.Header().Set("Content-Type", "application/json; charset=utf-8")
	ctx.Resp.WriteHeader(status)
	_, _ = ctx.Resp.Write(append(body, '\n'))
}

type userIDKey struct{}

// WithUserID returns a request carrying the authenticated account ID.
func WithUserID(req *http.Request, userID int64) *http.Request {
	return req.WithContext(std_context.WithValue(req.Context(), userIDKey{}, userID))
}

// UserID returns the authenticated account ID.
func UserID(req *http.Request) int64 {
	userID, _ := req.Context().Value(userIDKey{}).(int64)
	return userID
}

// RawJSON writes an already encoded JSON document without an envelope.
func (ctx *Context) RawJSON(status int, body []byte) {
	ctx.Resp.Header().Set("Content-Type", "application/json; charset=utf-8")
	ctx.Resp.WriteHeader(status)
	_, _ = ctx.Resp.Write(body)
}

// Error writes an APIError with the given status.
func (ctx *Context) Error(status int, message string) {
	ctx.JSON(status, api.APIError{Message: message})
}

// ServerError logs err and responds without leaking internal details.
func (ctx *Context) ServerError(action string, err error) {
	slog.Error(action, "err", err, "method", ctx.Req.Method, "path", ctx.Req.URL.Path)
	ctx.Error(http.StatusInternalServerError, "Internal Server Error")
}

// Status writes an empty response.
func (ctx *Context) Status(status int) {
	ctx.Resp.WriteHeader(status)
}

// BindRawJSON decodes one JSON value and retains its original representation.
func (ctx *Context) BindRawJSON() ([]byte, any, bool) {
	body, ok := ctx.readBody()
	if !ok {
		return nil, nil, false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		ctx.Error(http.StatusBadRequest, "invalid request body")
		return nil, nil, false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		ctx.Error(http.StatusBadRequest, "request body must contain one JSON value")
		return nil, nil, false
	}
	return body, value, true
}

// BindJSON decodes one JSON request body.
func (ctx *Context) BindJSON(value any) bool {
	body, ok := ctx.readBody()
	if !ok {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		ctx.Error(http.StatusBadRequest, "invalid request body")
		return false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		ctx.Error(http.StatusBadRequest, "request body must contain one JSON value")
		return false
	}
	return true
}

func (ctx *Context) readBody() ([]byte, bool) {
	reader := http.MaxBytesReader(ctx.Resp, ctx.Req.Body, MAX_BODY_BYTES)
	body, err := io.ReadAll(reader)
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		ctx.Error(http.StatusRequestEntityTooLarge, "request body is too large")
		return nil, false
	}
	if err != nil {
		ctx.Error(http.StatusBadRequest, "invalid request body")
		return nil, false
	}
	return body, true
}
