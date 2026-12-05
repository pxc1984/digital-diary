package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHealth(t *testing.T) {
	req := newRequest(t, http.MethodGet, "/api/health", nil)
	resp := makeRequest(t, req, http.StatusOK)
	assert.Equal(t, "application/json", resp.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"healthy"}`, resp.Body.String())
}

func TestRequestBodiesAreLimitedToTwelveMiB(t *testing.T) {
	prepareTestEnv(t)
	oversized := strings.Repeat(" ", 12*1024*1024) + "{}"
	req := newRequest(t, http.MethodPost, "/api/v1/auth/register", strings.NewReader(oversized))
	resp := makeRequest(t, req, http.StatusRequestEntityTooLarge)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])

	token := registerAccount(t, "body.limit", "correct-horse")
	req = newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(oversized))
	req.Header.Set("Authorization", "Bearer "+token)
	resp = makeRequest(t, req, http.StatusRequestEntityTooLarge)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
}

func TestLoginRejectsMalformedJSON(t *testing.T) {
	prepareTestEnv(t)
	for _, body := range []string{
		`{"login":`,
		`{"login":"user","password":"correct-horse"} {}`,
		`{"login":"user","password":"correct-horse","admin":true}`,
	} {
		req := newRequest(t, http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
		resp := makeRequest(t, req, http.StatusBadRequest)
		assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
	}
}
