package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStateRejectsInvalidVersion(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "invalid.state", "correct-horse")
	body := `{"version":2,"tasks":[],"ideas":[],"goals":[],"journal":{},"vocal":null}`
	req := newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	resp := makeRequest(t, req, http.StatusUnprocessableEntity)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])

	get := newRequest(t, http.MethodGet, "/api/v1/state", nil)
	get.Header.Set("Authorization", "Bearer "+token)
	makeRequest(t, get, http.StatusNotFound)
}

func TestStateIsIsolatedBetweenAccounts(t *testing.T) {
	prepareTestEnv(t)
	firstToken := registerAccount(t, "first.user", "correct-horse")
	secondToken := registerAccount(t, "second.user", "correct-horse")
	firstState := `{"version":1,"tasks":[],"ideas":[{"id":"private","title":"first only","tag":"tag","note":""}],"goals":[],"journal":{},"vocal":null}`
	secondState := `{"version":1,"tasks":[],"ideas":[],"goals":[],"journal":{},"vocal":null}`

	put := newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(firstState))
	put.Header.Set("Authorization", "Bearer "+firstToken)
	makeRequest(t, put, http.StatusNoContent)

	get := newRequest(t, http.MethodGet, "/api/v1/state", nil)
	get.Header.Set("Authorization", "Bearer "+secondToken)
	makeRequest(t, get, http.StatusNotFound)

	put = newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(secondState))
	put.Header.Set("Authorization", "Bearer "+secondToken)
	makeRequest(t, put, http.StatusNoContent)

	get = newRequest(t, http.MethodGet, "/api/v1/state", nil)
	get.Header.Set("Authorization", "Bearer "+firstToken)
	resp := makeRequest(t, get, http.StatusOK)
	assert.JSONEq(t, firstState, resp.Body.String())

	get = newRequest(t, http.MethodGet, "/api/v1/state", nil)
	get.Header.Set("Authorization", "Bearer "+secondToken)
	resp = makeRequest(t, get, http.StatusOK)
	assert.JSONEq(t, secondState, resp.Body.String())
}

func TestStateRoundtripAndUpsert(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "round.trip", "correct-horse")
	state := `{"version":1,"tasks":[],"ideas":[],"goals":[],"journal":{},"vocal":null,"custom":{"keep":true}}`

	put := newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(state))
	put.Header.Set("Authorization", "Bearer "+token)
	resp := makeRequest(t, put, http.StatusNoContent)
	assert.Empty(t, resp.Body.String())

	updated := `{"version":1,"tasks":[],"ideas":[],"goals":[],"journal":{"2026-12-04":{"energy":4,"mood":5,"focus":"deep","reflection":"ok"}},"vocal":null}`
	put = newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(updated))
	put.Header.Set("Authorization", "Bearer "+token)
	makeRequest(t, put, http.StatusNoContent)

	get := newRequest(t, http.MethodGet, "/api/v1/state", nil)
	get.Header.Set("Authorization", "Bearer "+token)
	resp = makeRequest(t, get, http.StatusOK)
	assert.JSONEq(t, updated, resp.Body.String())
	assert.NotContains(t, resp.Body.String(), "custom")
}

func TestStateRequiresJWT(t *testing.T) {
	prepareTestEnv(t)
	for _, authorization := range []string{"", "Bearer broken", "Basic broken", "Bearer"} {
		req := newRequest(t, http.MethodGet, "/api/v1/state", nil)
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		resp := makeRequest(t, req, http.StatusUnauthorized)
		assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
	}
}

func TestStateReturns404WhenMissing(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "empty.state", "correct-horse")
	req := newRequest(t, http.MethodGet, "/api/v1/state", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := makeRequest(t, req, http.StatusNotFound)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])
}

func TestStateRejectsNestedDiaryErrors(t *testing.T) {
	prepareTestEnv(t)
	token := registerAccount(t, "nested.invalid", "correct-horse")
	body := `{"version":1,"tasks":[{"id":"task","title":"Task","category":"study","date":"2026-02-29","time":"","end":"","kind":"flex","done":false,"note":""}],"ideas":[],"goals":[],"journal":{},"vocal":null}`
	req := newRequest(t, http.MethodPut, "/api/v1/state", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	resp := makeRequest(t, req, http.StatusUnprocessableEntity)
	assert.NotEmpty(t, decodeJSON[map[string]string](t, resp)["message"])

	get := newRequest(t, http.MethodGet, "/api/v1/state", nil)
	get.Header.Set("Authorization", "Bearer "+token)
	makeRequest(t, get, http.StatusNotFound)
}
